package config

import (
	"testing"

	"github.com/Saransh-Jainbu/nestnas/internal/auth"
)

// A hash from an older version still signs in, and is raised to the current cost without
// changing the salt (which would sign the user out everywhere).
func TestOldPasswordHashIsUpgraded(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Setup("admin", "password123", "/x", GB); err != nil {
		t.Fatal(err)
	}
	salt := s.c.Users[0].Salt
	old := auth.Hash("password123", salt, auth.LegacyIterations)
	s.c.Users[0].Hash = old
	if _, ok := s.Authenticate("admin", "wrong"); ok || s.c.Users[0].Hash != old {
		t.Fatal("a wrong password must neither sign in nor change the stored hash")
	}
	if _, ok := s.Authenticate("admin", "password123"); !ok {
		t.Fatal("old hash refused")
	}
	again, err := Open(dir) // it was saved
	if err != nil {
		t.Fatal(err)
	}
	u, _ := again.User("admin")
	if iter, _ := splitHash(u.Hash); iter != auth.Iterations || u.Salt != salt {
		t.Fatalf("hash=%q, salt changed=%v", u.Hash, u.Salt != salt)
	}
	if _, ok := again.Authenticate("admin", "password123"); !ok {
		t.Fatal("upgraded hash refused")
	}
}
