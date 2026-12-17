package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func saveDuplicateFixture(t *testing.T, root, name, content string) string {
	t.Helper()
	dest := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dest
}

func TestScanDuplicatesGroupsByContent(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	root := filepath.Join(s.st.StoragePath(), "users", "admin")
	copyPath := saveDuplicateFixture(t, root, "a.txt", "same")
	saveDuplicateFixture(t, root, "photos/b.txt", "same")
	saveDuplicateFixture(t, root, "different.txt", "else")
	saveDuplicateFixture(t, root, "zero1", "")
	saveDuplicateFixture(t, root, "zero2", "")
	for _, name := range []string{".TrAsH/item", ".versions/item", ".snapshots/item", ".search/item", "photos/.upload-123.part"} {
		saveDuplicateFixture(t, root, name, "same")
	}
	if err := os.Symlink(copyPath, filepath.Join(root, "linked.txt")); err != nil {
		t.Log("symlink fixture unavailable:", err)
	}
	groups, err := s.scanDuplicates(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 || groups[0].Size != 4 {
		t.Fatalf("expected one group of four-byte files, got %+v", groups)
	}
	var got []string
	for _, f := range groups[0].Files {
		got = append(got, f.Path)
	}
	if want := []string{"/a.txt", "/photos/b.txt"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("paths = %v; want %v", got, want)
	}
}

func TestScanDuplicatesAcrossEncryptionConversion(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	root := filepath.Join(s.st.StoragePath(), "users", "admin")
	saveDuplicateFixture(t, root, "plain", "same")
	if _, err := s.vault.Init(s.st.StoragePath(), "correct horse battery staple"); err != nil {
		t.Fatal(err)
	}
	if err := s.st.SetEncryption(true, false); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(root, "encrypted"))
	if err != nil {
		t.Fatal(err)
	}
	w, err := s.newContentWriter(f)
	if err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	_, writeErr := w.Write([]byte("same"))
	if err := errors.Join(writeErr, w.Close(), f.Close()); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(f.Name())
	if err != nil || fi.Size() <= 4 {
		t.Fatalf("fixture was not encrypted: %v, %v", fi, err)
	}
	groups, err := s.scanDuplicates(context.Background(), root)
	if err != nil || len(groups) != 1 || groups[0].Size != 4 || len(groups[0].Files) != 2 {
		t.Fatalf("encrypted and plaintext copies did not group: %+v: %v", groups, err)
	}
}

func TestScanDuplicatesCancellation(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if groups, err := s.scanDuplicates(ctx, t.TempDir()); groups != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("got %+v, %v; want cancellation without results", groups, err)
	}
}

func TestHashDuplicateRejectsReplacedFile(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	root := filepath.Join(s.st.StoragePath(), "users", "admin")
	name := saveDuplicateFixture(t, root, "a", "same")
	fi, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(name, filepath.Join(root, "original")); err != nil {
		t.Fatal(err)
	}
	saveDuplicateFixture(t, root, "a", "same")
	_, err = s.hashDuplicate(context.Background(), root, duplicateCandidate{"/a", fi}, 4, make([]byte, 64))
	if !errors.Is(err, errDuplicateFileChanged) {
		t.Fatalf("got %v; want changed-file error", err)
	}
}

func duplicateRequest(s *Server, method, endpoint, body string, cookie *http.Cookie, origin string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://127.0.0.1"+endpoint, strings.NewReader(body))
	if cookie != nil {
		r.AddCookie(cookie)
	}
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w
}

func duplicateLogin(t *testing.T, s *Server, name string) *http.Cookie {
	t.Helper()
	u, ok := s.st.User(name)
	if !ok {
		t.Fatal("missing test account:", name)
	}
	w := httptest.NewRecorder()
	s.startSession(w, httptest.NewRequest("GET", "http://127.0.0.1/", nil), u, nil)
	return w.Result().Cookies()[0]
}

func waitDuplicateScan(t *testing.T, s *Server, cookie *http.Cookie) string {
	t.Helper()
	if w := duplicateRequest(s, "POST", "/api/duplicates", "{}", cookie, ""); w.Code != 200 {
		t.Fatalf("start: %d %s", w.Code, w.Body)
	}
	until := time.Now().Add(5 * time.Second)
	for time.Now().Before(until) {
		w := duplicateRequest(s, "GET", "/api/duplicates", "", cookie, "")
		var status struct {
			ID, Phase string
			Groups    []duplicateGroup
		}
		if err := json.Unmarshal(w.Body.Bytes(), &status); w.Code != 200 || err != nil {
			t.Fatalf("status: %d %s", w.Code, w.Body)
		}
		if status.Phase == "ready" {
			if len(status.Groups) != 1 || len(status.Groups[0].Files) != 2 {
				t.Fatalf("unexpected groups: %+v", status.Groups)
			}
			return status.ID
		}
		if status.Phase != "scanning" {
			t.Fatalf("scan failed: %s", w.Body)
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("scan did not finish")
	return ""
}

func TestDuplicateTrashKeepsOneAndRestores(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	root := filepath.Join(s.st.StoragePath(), "users", "admin")
	saveDuplicateFixture(t, root, "a.txt", "same")
	saveDuplicateFixture(t, root, "b.txt", "same")
	admin := duplicateLogin(t, s, "admin")
	if err := s.st.AddUser("other", "otherpass123", 1<<30, false); err != nil {
		t.Fatal(err)
	}
	other := duplicateLogin(t, s, "other")
	id := waitDuplicateScan(t, s, admin)
	body := func(path string) string {
		b, _ := json.Marshal(map[string]string{"id": id, "path": path})
		return string(b)
	}
	for _, tc := range []struct {
		cookie *http.Cookie
		origin string
		want   int
	}{
		{nil, "", 401}, {other, "", 409}, {admin, "http://foreign.example", 403},
	} {
		if w := duplicateRequest(s, "POST", "/api/duplicates/trash", body("/a.txt"), tc.cookie, tc.origin); w.Code != tc.want {
			t.Fatalf("expected %d, got %d: %s", tc.want, w.Code, w.Body)
		}
	}
	// Simultaneous requests targeting opposite copies must leave one.
	out := make(chan int, 2)
	for _, path := range []string{"/a.txt", "/b.txt"} {
		go func(path string) {
			out <- duplicateRequest(s, "POST", "/api/duplicates/trash", body(path), admin, "").Code
		}(path)
	}
	a, b := <-out, <-out
	if (a != 200 || b != 409) && (b != 200 || a != 409) {
		t.Fatalf("move codes %d, %d", a, b)
	}
	count := 0
	for _, name := range []string{"a.txt", "b.txt"} {
		if b, err := os.ReadFile(filepath.Join(root, name)); err == nil && string(b) == "same" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("active copies: %d", count)
	}
	w := duplicateRequest(s, "GET", "/api/trash", "", admin, "")
	var trash struct{ Items []trashItem }
	if err := json.Unmarshal(w.Body.Bytes(), &trash); err != nil || len(trash.Items) != 1 {
		t.Fatalf("trash: %s", w.Body)
	}
	w = duplicateRequest(s, "POST", "/api/trash/restore", `{"id":"`+trash.Items[0].ID+`"}`, admin, "")
	if w.Code != 200 {
		t.Fatalf("restore: %s", w.Body)
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		if b, err := os.ReadFile(filepath.Join(root, name)); err != nil || string(b) != "same" {
			t.Fatalf("not restored: %s %s %v", name, b, err)
		}
	}
}

func TestDuplicateTrashRejectsStaleKeeper(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	root := filepath.Join(s.st.StoragePath(), "users", "admin")
	a := saveDuplicateFixture(t, root, "a.txt", "same")
	b := saveDuplicateFixture(t, root, "b.txt", "same")
	cookie := duplicateLogin(t, s, "admin")
	id := waitDuplicateScan(t, s, cookie)
	fi, err := os.Stat(b)
	if err != nil {
		t.Fatal(err)
	}
	saveDuplicateFixture(t, root, "b.txt", "else")
	if err := os.Chtimes(b, fi.ModTime(), fi.ModTime()); err != nil {
		t.Fatal(err)
	}
	w := duplicateRequest(s, "POST", "/api/duplicates/trash", `{"id":"`+id+`","path":"/a.txt"}`, cookie, "")
	if w.Code != 409 {
		t.Fatalf("stale file move: %d %s", w.Code, w.Body)
	}
	if got, err := os.ReadFile(a); err != nil || string(got) != "same" {
		t.Fatalf("moved the last copy: %q %v", got, err)
	}
}
