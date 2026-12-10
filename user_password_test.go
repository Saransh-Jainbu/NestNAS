package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

func TestSetUserPassword(t *testing.T) {
	st, err := config.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Setup("admin", "oldpassword", filepath.Join(t.TempDir(), "storage"), 1); err != nil {
		t.Fatal(err)
	}

	if err := setUserPassword(st, "admin", "newpassword", "newpassword"); err != nil {
		t.Fatal(err)
	}
	if _, ok := st.Authenticate("admin", "newpassword"); !ok {
		t.Fatal("new password did not authenticate")
	}
	if _, ok := st.Authenticate("admin", "oldpassword"); ok {
		t.Fatal("old password still authenticates")
	}
	if err := setUserPassword(st, "admin", "anotherpassword", "not-the-same"); err != errPasswordMismatch {
		t.Fatalf("mismatch error = %v, want %v", err, errPasswordMismatch)
	}
	if err := setUserPassword(st, "admin", "short", "short"); err != errPasswordTooShort {
		t.Fatalf("short password error = %v, want %v", err, errPasswordTooShort)
	}
	if err := setUserPassword(st, "missing", "newpassword", "newpassword"); err != errUserNotFound {
		t.Fatalf("missing user error = %v, want %v", err, errUserNotFound)
	}
	if _, ok := st.Authenticate("admin", "newpassword"); !ok {
		t.Fatal("invalid reset attempt changed the password")
	}
}

func TestNestNASRunning(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/status" {
			_, _ = w.Write([]byte(`{"version":"test"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	_, portText, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	if !nestNASRunning(port) {
		t.Fatal("NestNAS status endpoint was not detected")
	}
}
