package server

import (
	"net/http"
	"time"

	"github.com/Saransh-Jainbu/nestnas/internal/auth"
	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

const (
	totpPendingTTL   = 15 * time.Minute
	totpChallengeTTL = 5 * time.Minute
)

type totpPendingEntry struct {
	secret  string
	created time.Time
}

type totpChallengeEntry struct {
	username string
	salt     string
	expires  time.Time
	fails    int
}

func (s *Server) newTOTPChallenge(username, salt string) string {
	tok := auth.Token(32)
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for k, c := range s.totpChallenges {
		if now.After(c.expires) {
			delete(s.totpChallenges, k)
		}
	}
	s.totpChallenges[tok] = totpChallengeEntry{
		username: username,
		salt:     salt,
		expires:  now.Add(totpChallengeTTL),
	}
	return tok
}

func (s *Server) loginTOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jerr(w, 405, "POST only")
		return
	}
	var d struct {
		Challenge string `json:"challenge"`
		Code      string `json:"code"`
	}
	if !readJSON(w, r, &d) {
		return
	}
	done, allowed := s.beginAttempt(clientIP(r))
	if !allowed {
		jerr(w, 429, tooManyMsg)
		return
	}

	s.mu.Lock()
	entry, found := s.totpChallenges[d.Challenge]
	if !found || time.Now().After(entry.expires) || entry.fails >= maxFails {
		delete(s.totpChallenges, d.Challenge)
		s.mu.Unlock()
		done(true)
		jerr(w, 401, "Sign-in challenge expired. Enter your username and password again.")
		return
	}
	s.mu.Unlock()

	u, exists := s.st.User(entry.username)
	if !exists || u.Salt != entry.salt {
		s.mu.Lock()
		delete(s.totpChallenges, d.Challenge)
		s.mu.Unlock()
		done(true)
		jerr(w, 401, "Sign-in challenge expired. Enter your username and password again.")
		return
	}

	ok, err := s.st.VerifyAndConsumeTOTP(entry.username, d.Code, time.Now())
	done(!ok)
	if err != nil {
		jerr(w, 500, "Could not verify authentication code")
		return
	}
	if !ok {
		s.mu.Lock()
		if cur, still := s.totpChallenges[d.Challenge]; still {
			cur.fails++
			if cur.fails >= maxFails {
				delete(s.totpChallenges, d.Challenge)
			} else {
				s.totpChallenges[d.Challenge] = cur
			}
		}
		s.mu.Unlock()
		jerr(w, 401, "Wrong authentication code")
		return
	}

	s.mu.Lock()
	delete(s.totpChallenges, d.Challenge)
	s.mu.Unlock()

	u, exists = s.st.User(entry.username)
	if !exists || u.Salt != entry.salt {
		jerr(w, 401, "Account not found")
		return
	}
	s.startSession(w, r, u, nil)
}

func (s *Server) totpSetup(w http.ResponseWriter, r *http.Request, u config.User) {
	if r.Method != http.MethodPost {
		jerr(w, 405, "POST only")
		return
	}
	if u.TOTPEnabled {
		jerr(w, 400, "Two-factor authentication is already on")
		return
	}
	var d struct {
		Password string `json:"password"`
	}
	if !readJSON(w, r, &d) {
		return
	}
	done, allowed := s.beginAttempt(clientIP(r))
	if !allowed {
		jerr(w, 429, tooManyMsg)
		return
	}
	_, passOK := s.st.Authenticate(u.Name, d.Password)
	done(!passOK)
	if !passOK {
		jerr(w, 401, "Wrong password")
		return
	}
	secret, err := auth.NewTOTPSecret()
	if err != nil {
		jerr(w, 500, "Could not generate secret")
		return
	}
	s.mu.Lock()
	s.totpPending[u.Name] = totpPendingEntry{secret: secret, created: time.Now()}
	s.mu.Unlock()

	uri := auth.TOTPURI("NestNAS", u.Name, secret)
	jsonOut(w, 200, map[string]interface{}{"secret": secret, "uri": uri})
}

func (s *Server) totpConfirm(w http.ResponseWriter, r *http.Request, u config.User) {
	if r.Method != http.MethodPost {
		jerr(w, 405, "POST only")
		return
	}
	var d struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if !readJSON(w, r, &d) {
		return
	}
	if u.TOTPEnabled {
		jerr(w, 400, "Two-factor authentication is already on")
		return
	}
	done, allowed := s.beginAttempt(clientIP(r))
	if !allowed {
		jerr(w, 429, tooManyMsg)
		return
	}
	_, passOK := s.st.Authenticate(u.Name, d.Password)
	if !passOK {
		done(true)
		jerr(w, 401, "Wrong password")
		return
	}

	s.mu.Lock()
	pending, ok := s.totpPending[u.Name]
	s.mu.Unlock()
	if !ok || time.Since(pending.created) > totpPendingTTL {
		done(false)
		jerr(w, 400, "Start two-factor setup again")
		return
	}

	step, valid := auth.VerifyTOTP(pending.secret, d.Code, time.Now(), nil)
	done(!valid)
	if !valid {
		jerr(w, 401, "Wrong verification code")
		return
	}

	codes, err := auth.NewRecoveryCodes(auth.RecoveryCodeCount)
	if err != nil {
		jerr(w, 500, "Could not generate recovery codes")
		return
	}
	hashes := make([]string, len(codes))
	for i, c := range codes {
		hashes[i] = auth.HashRecoveryCode(c)
	}
	if err := s.st.EnableTOTP(u.Name, pending.secret, step, hashes); err != nil {
		jerr(w, 500, "Could not save two-factor settings")
		return
	}

	s.mu.Lock()
	delete(s.totpPending, u.Name)
	s.mu.Unlock()
	s.keepOnlySession(r, u)

	jsonOut(w, 200, map[string]interface{}{"ok": true, "recovery_codes": codes})
}

func (s *Server) totpDisable(w http.ResponseWriter, r *http.Request, u config.User) {
	if r.Method != http.MethodPost {
		jerr(w, 405, "POST only")
		return
	}
	if !u.TOTPEnabled {
		jerr(w, 400, "Two-factor authentication is not on")
		return
	}
	var d struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if !readJSON(w, r, &d) {
		return
	}
	done, allowed := s.beginAttempt(clientIP(r))
	if !allowed {
		jerr(w, 429, tooManyMsg)
		return
	}

	_, passOK := s.st.Authenticate(u.Name, d.Password)
	if !passOK {
		done(true)
		jerr(w, 401, "Wrong password")
		return
	}
	codeOK, err := s.st.VerifyAndConsumeTOTP(u.Name, d.Code, time.Now())
	done(!codeOK)
	if err != nil {
		jerr(w, 500, "Could not verify authentication code")
		return
	}
	if !codeOK {
		jerr(w, 401, "Wrong authentication code")
		return
	}

	if err := s.st.DisableTOTP(u.Name); err != nil {
		jerr(w, 500, "Could not update two-factor settings")
		return
	}
	jsonOut(w, 200, map[string]bool{"ok": true})
}
