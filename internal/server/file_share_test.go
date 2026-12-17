package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

// A single file can be shared with another user, read-only, once they accept.
func TestFileShareWithUser(t *testing.T) {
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
	if err := os.WriteFile(filepath.Join(root, "docs", "note.txt"), []byte("secret note"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "docs", "other.txt"), []byte("not shared"), 0o644); err != nil {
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
	admin, bob := login("admin", "password123"), login("bob", "bobpass123")
	do := func(cookie, method, target, body string) (int, string) {
		req, _ := http.NewRequest(method, srv.URL+target, strings.NewReader(body))
		req.Header.Set("Cookie", cookie)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}

	if code, _ := do(admin, "POST", "/api/folder-shares", `{"recipient":"bob","path":"docs/note.txt","write":true}`); code != 201 {
		t.Fatalf("share a file: %d", code)
	}
	var grant config.FolderShare
	for _, sh := range s.st.FolderShares("admin") {
		grant = sh
	}
	if !grant.File || grant.Write || grant.Accepted {
		t.Fatalf("a file share must be read-only, pending and marked as a file: %+v", grant)
	}
	get := func(action, rel string) (int, string) {
		q := url.Values{"id": {grant.ID}, "action": {action}, "path": {rel}}
		return do(bob, "GET", "/api/shared-files?"+q.Encode(), "")
	}
	if code, _ := get("download", ""); code != 404 {
		t.Fatalf("a pending share gave access: %d", code)
	}
	if code, _ := do(bob, "POST", "/api/folder-shares/respond", `{"id":"`+grant.ID+`","accept":true}`); code != 200 {
		t.Fatalf("accept: %d", code)
	}
	if code, body := get("download", ""); code != 200 || body != "secret note" {
		t.Fatalf("download: %d %q", code, body)
	}
	if code, _ := get("view", ""); code != 200 {
		t.Fatalf("view: %d", code)
	}
	for _, tc := range []struct{ action, rel string }{
		{"list", ""}, {"download", "../other.txt"}, {"download", "x"}, {"list", "/"},
	} {
		if code, _ := get(tc.action, tc.rel); code == 200 {
			t.Fatalf("%s %q should be refused", tc.action, tc.rel)
		}
	}
	for _, action := range []string{"delete", "rename", "mkdir"} {
		q := url.Values{"id": {grant.ID}, "action": {action}, "path": {""}, "name": {"x"}}
		if code, _ := do(bob, "POST", "/api/shared-files?"+q.Encode(), ""); code != 403 {
			t.Fatalf("%s on a shared file: %d", action, code)
		}
	}
	q := url.Values{"id": {grant.ID}, "action": {"upload"}, "path": {""}, "name": {"y.txt"}}
	if code, _ := do(bob, "PUT", "/api/shared-files?"+q.Encode(), "data"); code != 403 {
		t.Fatalf("upload to a shared file: %d", code)
	}
	if _, err := os.Stat(filepath.Join(root, "docs", "note.txt")); err != nil {
		t.Fatal("owner's file changed")
	}
	// In the network drive it is a plain read-only file inside "Shared with me", named so the extension survives.
	if got := incomingAliases(s.st.FolderShares("bob"), "bob"); len(got) != 1 || got["note (admin).txt"] != grant.ID {
		t.Fatalf("unexpected WebDAV alias: %v", got)
	}
	dav := func(method, target string, hdr map[string]string) (int, string) {
		req, _ := http.NewRequest(method, srv.URL+"/dav"+target, strings.NewReader("overwrite"))
		req.SetBasicAuth("bob", "bobpass123")
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	if code, body := dav("PROPFIND", "/Shared%20with%20me/", map[string]string{"Depth": "1"}); code != 207 ||
		!strings.Contains(body, "note (admin).txt") || !strings.Contains(body, "<D:getcontentlength>11</D:getcontentlength>") || strings.Contains(body, "other.txt") || strings.Contains(body, "%x") {
		t.Fatalf("collection listing: %d %s", code, body)
	}
	if code, body := dav("PROPFIND", "/Shared%20with%20me/note%20%28admin%29.txt", map[string]string{"Depth": "0"}); code != 207 || !strings.Contains(body, "<D:resourcetype/>") {
		t.Fatalf("file props: %d %s", code, body)
	}
	if code, body := dav("GET", "/Shared%20with%20me/note%20%28admin%29.txt", nil); code != 200 || body != "secret note" {
		t.Fatalf("webdav download: %d %q", code, body)
	}
	for _, method := range []string{"PUT", "DELETE", "MKCOL", "PROPPATCH", "LOCK"} {
		if code, _ := dav(method, "/Shared%20with%20me/note%20%28admin%29.txt", nil); code != 403 {
			t.Fatalf("%s on a shared file over WebDAV: %d", method, code)
		}
	}
	for _, method := range []string{"MOVE", "COPY"} {
		if code, _ := dav(method, "/Shared%20with%20me/note%20%28admin%29.txt", map[string]string{"Destination": srv.URL + "/dav/Shared%20with%20me/x.txt"}); code != 403 {
			t.Fatalf("%s a shared file over WebDAV: %d", method, code)
		}
	}
	if code, _ := dav("GET", "/Shared%20with%20me/note%20%28admin%29.txt/x", nil); code != 404 && code != 403 {
		t.Fatalf("path below a shared file: %d", code)
	}
	if code, _ := dav("MOVE", "/mine.txt", map[string]string{"Destination": srv.URL + "/dav/Shared%20with%20me/x.txt"}); code == 201 || code == 204 {
		t.Fatalf("moved something into the share collection: %d", code)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "docs", "note.txt")); string(b) != "secret note" {
		t.Fatal("the owner's file changed through WebDAV")
	}
	// The same file cannot be offered to the same user twice.
	if code, _ := do(admin, "POST", "/api/folder-shares", `{"recipient":"bob","path":"docs/note.txt"}`); code != 409 {
		t.Fatalf("duplicate: %d", code)
	}
	// Replacing the file with a folder of the same name must not turn into a folder share.
	if err := os.Remove(filepath.Join(root, "docs", "note.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "docs", "note.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _ := get("download", ""); code != 404 {
		t.Fatalf("share followed a swapped-in folder: %d", code)
	}
}
