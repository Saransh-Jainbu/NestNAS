package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

type slowShare struct {
	srv        *httptest.Server
	grant      config.FolderShare
	admin, bob string
}

// slowShareSetup shares /docs (with a huge file and a small one) with bob, who has accepted it.
func slowShareSetup(t *testing.T) slowShare {
	t.Helper()
	s := newTestServer(t, t.TempDir())
	if err := s.st.AddUser("bob", "bobpass123", config.GB, false); err != nil {
		t.Fatal(err)
	}
	root, err := s.userRoot("admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	big, err := os.Create(filepath.Join(root, "docs", "big.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if err := big.Truncate(256 << 20); err != nil { // sparse: far larger than the socket buffers
		t.Fatal(err)
	}
	big.Close()
	if err := os.WriteFile(filepath.Join(root, "docs", "note.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	grant, err := s.st.AddFolderShare("admin", "bob", "docs", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.st.RespondFolderShare("bob", grant.ID, true); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	login := func(user, pass string) string {
		resp, err := http.Post(srv.URL+"/api/login", "application/json", strings.NewReader(`{"username":"`+user+`","password":"`+pass+`"}`))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		cookie, _, _ := strings.Cut(resp.Header.Get("Set-Cookie"), ";")
		if cookie == "" {
			t.Fatalf("login %s: %d", user, resp.StatusCode)
		}
		return cookie
	}
	return slowShare{srv: srv, grant: grant, admin: login("admin", "password123"), bob: login("bob", "bobpass123")}
}

// stall starts a download, reads a little, and leaves the rest unread.
func stall(t *testing.T, req *http.Request) {
	t.Helper()
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	if resp.StatusCode != 200 {
		t.Fatalf("download: %d", resp.StatusCode)
	}
	if _, err := io.ReadFull(resp.Body, make([]byte, 1024)); err != nil {
		t.Fatal(err)
	}
}

func mustFinish(t *testing.T, req *http.Request, want int) {
	t.Helper()
	out, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("the owner's request hung behind a recipient's download: %v", err)
	}
	out.Body.Close()
	if out.StatusCode != want {
		t.Fatalf("status %d, want %d", out.StatusCode, want)
	}
}

// A recipient who is part-way through a huge shared download must not stop the owner from
// renaming, deleting or moving their own files.
func TestSlowSharedDownloadDoesNotBlockOwner(t *testing.T) {
	f := slowShareSetup(t)
	dl, _ := http.NewRequest("GET", f.srv.URL+"/api/shared-files?id="+f.grant.ID+"&action=download&path=big.bin", nil)
	dl.Header.Set("Cookie", f.bob)
	stall(t, dl)
	rename, _ := http.NewRequest("POST", f.srv.URL+"/api/rename", strings.NewReader(`{"path":"/docs/note.txt","name":"note2.txt"}`))
	rename.Header.Set("Cookie", f.admin)
	mustFinish(t, rename, 200)
}

// The same over WebDAV: a stalled shared read, then the owner deletes a file.
func TestSlowSharedDAVDownloadDoesNotBlockOwner(t *testing.T) {
	f := slowShareSetup(t)
	dl, _ := http.NewRequest("GET", f.srv.URL+"/dav/Shared%20with%20me/docs%20%28admin%29/big.bin", nil)
	dl.SetBasicAuth("bob", "bobpass123")
	stall(t, dl)
	del, _ := http.NewRequest("DELETE", f.srv.URL+"/dav/docs/note.txt", nil)
	del.SetBasicAuth("admin", "password123")
	mustFinish(t, del, 204)
}
