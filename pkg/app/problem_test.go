package app

import (
	"errors"
	"net"
	"strings"
	"testing"
)

func TestStartProblemIsPlainEnglish(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	_, taken := net.Listen("tcp", ln.Addr().String())
	if got := StartProblem(taken); !strings.Contains(got, "Another program") || !strings.Contains(got, port) {
		t.Errorf("port in use: %q", got)
	}
	if got := StartProblem(errors.New("disk on fire")); got != "disk on fire" {
		t.Errorf("other errors stay as they are: %q", got)
	}
}
