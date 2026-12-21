package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// A writer that is waiting for the lock must get it as soon as a transfer starts, not when it ends.
func lockFreeSoon(t *testing.T, mu *sync.RWMutex) bool {
	t.Helper()
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if mu.TryLock() {
			mu.Unlock()
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return false
}

func TestShareLockReleasedWhenDownloadStarts(t *testing.T) {
	var mu sync.RWMutex
	mu.RLock()
	lock := &releaseOnce{fn: mu.RUnlock}
	defer lock.release()
	rec := httptest.NewRecorder()
	w, _ := streaming(rec, httptest.NewRequest("GET", "/", nil), lock)
	if lockFreeSoon(t, &mu) {
		t.Fatal("the lock must be held until the transfer starts")
	}
	w.WriteHeader(http.StatusOK)
	if !lockFreeSoon(t, &mu) {
		t.Fatal("the lock was still held after the response started")
	}
}

func TestShareLockReleasedWhenUploadStarts(t *testing.T) {
	var mu sync.RWMutex
	mu.RLock()
	lock := &releaseOnce{fn: mu.RUnlock}
	defer lock.release()
	_, r := streaming(httptest.NewRecorder(), httptest.NewRequest("PUT", "/", strings.NewReader("data")), lock)
	if lockFreeSoon(t, &mu) {
		t.Fatal("the lock must be held until the transfer starts")
	}
	if _, err := r.Body.Read(make([]byte, 2)); err != nil {
		t.Fatal(err)
	}
	if !lockFreeSoon(t, &mu) {
		t.Fatal("the lock was still held after the upload body was read")
	}
}

func TestShareLockReleasedOnce(t *testing.T) {
	var mu sync.RWMutex
	mu.RLock()
	lock := &releaseOnce{fn: mu.RUnlock}
	w, _ := streaming(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil), lock)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("x"))
	lock.release() // a second release must not unlock someone else's hold
	if !mu.TryLock() {
		t.Fatal("the lock should be free after the first release")
	}
	mu.Unlock()
}
