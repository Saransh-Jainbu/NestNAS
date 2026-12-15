package cli

import (
	"bytes"
	"errors"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
	"github.com/Saransh-Jainbu/nestnas/pkg/app"
)

// script answers the questions in order, so a test reads like the terminal session.
func script(out *bytes.Buffer, lines, secrets []string) prompter {
	next := func(from *[]string) (string, error) {
		if len(*from) == 0 {
			return "", errors.New("asked for more than the test provided")
		}
		v := (*from)[0]
		*from = (*from)[1:]
		return v, nil
	}
	return prompter{
		line:   func(string) (string, error) { return next(&lines) },
		secret: func(string) (string, error) { return next(&secrets) },
		out:    out,
	}
}

func startForSetup(t *testing.T) (string, string) {
	t.Helper()
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	probe.Close()
	home := t.TempDir()
	in, err := app.Start(app.Options{Home: home, Port: port, TLSPort: -1, SetupPort: -1, Listen: "127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = in.Close() })
	return home, "http://127.0.0.1:" + strconv.Itoa(port)
}

func TestSetupFromTheTerminal(t *testing.T) {
	home, base := startForSetup(t)
	storage := filepath.Join(t.TempDir(), "files")
	var out bytes.Buffer
	// answers: name, folder, size, encrypt?  and the password twice
	p := script(&out, []string{"Ada", storage, "5", "n"}, []string{"correct horse", "correct horse"})
	client := &http.Client{Timeout: 10 * time.Second}
	if err := runSetup(client, base, p, setupOptions{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "NestNAS is set up") {
		t.Errorf("no success message: %q", out.String())
	}
	// the running server wrote the settings; the same name and password now sign in
	st, err := config.Open(home)
	if err != nil {
		t.Fatal(err)
	}
	u, ok := st.Authenticate("ada", "correct horse")
	if !ok || !u.Admin {
		t.Fatalf("the admin cannot sign in (ok=%v admin=%v)", ok, u.Admin)
	}
	if u.QuotaBytes != 5*config.GB {
		t.Errorf("quota = %d, want 5 GB", u.QuotaBytes)
	}
	if st.StoragePath() != storage {
		t.Errorf("storage = %q, want %q", st.StoragePath(), storage)
	}

	// a second run says so and changes nothing
	err = runSetup(client, base, script(&out, nil, nil), setupOptions{})
	if err == nil || !strings.Contains(err.Error(), "already set up") {
		t.Errorf("second run error = %v, want 'already set up'", err)
	}
}

func TestSetupWithEncryptionShowsTheRecoveryKey(t *testing.T) {
	_, base := startForSetup(t)
	var out bytes.Buffer
	p := script(&out, []string{"", filepath.Join(t.TempDir(), "files"), "", "y", "n"},
		[]string{"a-long-password", "a-long-password", "three random words here", "three random words here"})
	if err := runSetup(&http.Client{Timeout: 10 * time.Second}, base, p, setupOptions{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "RECOVERY KEY") {
		t.Errorf("the recovery key was not shown: %q", out.String())
	}
	if !strings.Contains(out.String(), `"admin"`) {
		t.Errorf("an empty name should default to admin: %q", out.String())
	}
}

func TestSetupRefusesBadInput(t *testing.T) {
	_, base := startForSetup(t)
	client := &http.Client{Timeout: 10 * time.Second}
	var out bytes.Buffer
	cases := []struct {
		name    string
		lines   []string
		secrets []string
		want    string
	}{
		{"bad name", []string{"no spaces allowed"}, nil, "admin name"},
		{"mismatch", []string{"ada"}, []string{"password-one", "password-two"}, "did not match"},
		{"short", []string{"ada"}, []string{"short", "short"}, "at least 8"},
		{"no terminal", []string{"ada"}, nil, "needs a terminal"},
		{"passphrase = password", []string{"ada", "", "", "y"}, []string{"same-secret-123", "same-secret-123", "same-secret-123", "same-secret-123"}, "different passphrase"},
	}
	for _, c := range cases {
		err := runSetup(client, base, script(&out, c.lines, c.secrets), setupOptions{})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error = %v, want it to mention %q", c.name, err, c.want)
		}
	}
}

func TestSetupWhenNothingIsRunning(t *testing.T) {
	probe, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := probe.Addr().String()
	probe.Close()
	err := runSetup(&http.Client{Timeout: 2 * time.Second}, "http://"+addr, script(&bytes.Buffer{}, nil, nil), setupOptions{})
	if err == nil || !strings.Contains(err.Error(), "nestnas serve") {
		t.Errorf("error = %v, want a hint to start NestNAS", err)
	}
}
