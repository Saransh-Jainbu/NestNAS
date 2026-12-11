package app

import (
	"errors"
	"net"
	"testing"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

func TestInstanceHoldsSettingsLock(t *testing.T) {
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	if err := probe.Close(); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	instance, err := Start(Options{
		Home:      home,
		Port:      port,
		TLSPort:   -1,
		SetupPort: -1,
		Listen:    "127.0.0.1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := config.AcquireLock(home); !errors.Is(err, config.ErrLocked) {
		t.Fatalf("settings lock error = %v, want %v", err, config.ErrLocked)
	}
	if err := instance.Close(); err != nil {
		t.Fatal(err)
	}
	lock, err := config.AcquireLock(home)
	if err != nil {
		t.Fatal(err)
	}
	if err := lock.Close(); err != nil {
		t.Fatal(err)
	}
}
