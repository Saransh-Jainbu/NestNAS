package server

import (
	"time"
)

// Password checks are limited per address: maxFails wrong ones in failWindow.

const (
	maxFails   = 8
	failWindow = 10 * time.Minute
)

// recentFails counts the address's recent wrong passwords and drops the old ones. s.mu is held.
func (s *Server) recentFails(ip string) int {
	recent := s.fails[ip][:0]
	for _, t := range s.fails[ip] {
		if time.Since(t) < failWindow {
			recent = append(recent, t)
		}
	}
	if len(recent) == 0 {
		delete(s.fails, ip)
		return 0
	}
	s.fails[ip] = recent
	return len(recent)
}

func (s *Server) tooManyFails(ip string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.recentFails(ip) >= maxFails
}

// beginAttempt claims one password check for the address, or reports that it has none left.
// Checks still running count against the limit, so sending many at once gains nothing; a request
// that would go over waits for them instead of being refused. done must be called with the result.
func (s *Server) beginAttempt(ip string) (done func(failed bool), ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		n := s.recentFails(ip)
		if n >= maxFails {
			return nil, false
		}
		if n+s.checking[ip] < maxFails {
			break
		}
		s.checked.Wait()
	}
	s.checking[ip]++
	return func(failed bool) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.checking[ip]--; s.checking[ip] == 0 {
			delete(s.checking, ip)
		}
		if failed {
			s.fails[ip] = append(s.fails[ip], time.Now())
		}
		s.checked.Broadcast()
	}, true
}
