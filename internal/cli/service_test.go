package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestStableExe(t *testing.T) {
	if runtime.GOOS == "windows" {
		if got := stableExe("nestnas", `C:\nestnas.exe`); got != `C:\nestnas.exe` {
			t.Fatalf("got %q", got)
		}
		return
	}
	dir := t.TempDir()
	program := func(rel string) string {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	old := program("Cellar/1.0/nestnas")
	other := program("elsewhere/nestnas")
	link := filepath.Join(dir, "bin", "nestnas")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(old, link); err != nil {
		t.Fatal(err)
	}

	for name, c := range map[string]struct{ invoked, real, want string }{
		"through a link":            {link, old, link},
		"plain file":                {old, old, old},
		"link to another program":   {link, other, other},
		"invoked name not findable": {"no-such-nestnas", old, old},
	} {
		if got := stableExe(c.invoked, c.real); got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
	t.Setenv("PATH", filepath.Dir(link))
	if got := stableExe("nestnas", old); got != link {
		t.Errorf("found on PATH: got %q, want %q", got, link)
	}
}
