package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAutostartSwitch(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	if autostartOn() {
		t.Fatal("on before it was switched on")
	}
	if err := setAutostart(true); err != nil || !autostartOn() {
		t.Fatalf("switching on: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(cfg, "autostart", "nestnas.desktop"))
	if err != nil || !strings.Contains(string(b), backgroundFlag) {
		t.Fatalf("%s %v", b, err)
	}
	for range 2 { // switching off twice is fine
		if err := setAutostart(false); err != nil || autostartOn() {
			t.Fatalf("switching off: %v", err)
		}
	}
}

func TestAutostartEntryQuotesTheProgram(t *testing.T) {
	for exe, want := range map[string]string{
		"/usr/bin/nestnas-desktop": `Exec="/usr/bin/nestnas-desktop" --background`,
		"/home/a b/nas 100%":       `Exec="/home/a b/nas 100%%" --background`,
		`/opt/$x"y`:                `Exec="/opt/\\$x\\"y" --background`,
	} {
		if got := autostartEntry(exe); !strings.Contains(got, want+"\n") {
			t.Errorf("%s: want %s in\n%s", exe, want, got)
		}
	}
}
