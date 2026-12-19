package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMkdirChainStaysInsideAndNeverRecreatesRoot(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "users", "a")
	os.MkdirAll(root, 0o755)
	if err := mkdirChain(root, filepath.Join(root, "Phone Backup", "iPhone", "2024", "05")); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(root, "Phone Backup", "iPhone", "2024", "05")); err != nil || !fi.IsDir() {
		t.Fatal("folders not created")
	}
	if err := mkdirChain(root, filepath.Join(root, "Phone Backup")); err != nil { // already there: fine
		t.Fatal(err)
	}
	if mkdirChain(root, filepath.Join(base, "elsewhere")) == nil {
		t.Error("a folder outside the user's root must be refused")
	}
	os.WriteFile(filepath.Join(root, "afile"), []byte("x"), 0o644)
	if mkdirChain(root, filepath.Join(root, "afile", "sub")) == nil {
		t.Error("must not create a folder inside a file")
	}
	// drive "unplugged": the root is gone. It must fail, not re-create users/a on the internal disk.
	gone := filepath.Join(base, "unplugged", "users", "a")
	if mkdirChain(gone, filepath.Join(gone, "Phone Backup")) == nil {
		t.Error("must fail when the user's root does not exist")
	}
	if _, err := os.Stat(filepath.Join(base, "unplugged")); err == nil {
		t.Error("the missing drive's folders were re-created on the internal disk")
	}
}

func TestUniqueNameKeepsBothFiles(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "IMG_0001.JPG")
	os.WriteFile(p, []byte("a"), 0o644)
	if got := uniqueName(p); got != filepath.Join(d, "IMG_0001 (2).JPG") {
		t.Errorf("got %s", got)
	}
	os.WriteFile(filepath.Join(d, "IMG_0001 (2).JPG"), []byte("b"), 0o644)
	if got := uniqueName(p); got != filepath.Join(d, "IMG_0001 (3).JPG") {
		t.Errorf("got %s", got)
	}
}

func TestAlreadyBackedUpNeedsSameSizeAndMtime(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "notes.txt")
	if err := os.WriteFile(p, []byte("balance: 1000 EUR"), 0o644); err != nil {
		t.Fatal(err)
	}
	stored := time.Unix(1700000000, 0)
	if err := os.Chtimes(p, stored, stored); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	if !alreadyBackedUp(fi, fi.Size(), 17, 1700000000) {
		t.Error("same path, size and mtime: already backed up")
	}
	// Edited without changing size ("balance: 9999 EUR" is also 17 bytes):
	// the newer mtime must stop the file being skipped.
	if alreadyBackedUp(fi, fi.Size(), 17, 1700003600) {
		t.Error("same size but newer mtime must be backed up again")
	}
	if alreadyBackedUp(fi, fi.Size(), 18, 1700000000) {
		t.Error("different size must be backed up again")
	}
	// Older clients send no mtime: keep the size-only behaviour for them.
	if !alreadyBackedUp(fi, fi.Size(), 17, 0) {
		t.Error("no mtime sent: fall back to size only")
	}
}

// A file edited without changing size is saved as "notes (2).txt"; the next
// backup run must see that copy and not save "(3)", "(4)"... forever. A file
// whose date is far in the future (setPhotoDate refuses it) must likewise be
// recognised by size alone instead of re-uploading on every run.
func TestBackupCheckUploadCheckEditedFile(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	do := signedIn(t, s)
	root, err := s.userRoot("admin")
	if err != nil {
		t.Fatal(err)
	}
	upload := func(name, body string, mtime int64) map[string]interface{} {
		t.Helper()
		url := fmt.Sprintf("/api/upload?path=/backup&name=%s&backup=1&mtime=%d", name, mtime)
		w := do("PUT", url, body)
		if w.Code != http.StatusOK {
			t.Fatalf("upload %s: %d %s", name, w.Code, w.Body)
		}
		var out map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	check := func(name string, size, mtime int64) []int {
		t.Helper()
		body := fmt.Sprintf(`{"files":[{"path":"/backup/%s","size":%d,"mtime":%d}]}`, name, size, mtime)
		w := do("POST", "/api/backup/check", body)
		if w.Code != http.StatusOK {
			t.Fatalf("check %s: %d %s", name, w.Code, w.Body)
		}
		var out struct {
			Missing []int `json:"missing"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out.Missing
	}

	upload("notes.txt", "balance: 1000 EUR", 1700000000)
	if got := check("notes.txt", 17, 1700003600); len(got) != 1 {
		t.Fatalf("edited file should be missing, got %v", got)
	}
	if out := upload("notes.txt", "balance: 9999 EUR", 1700003600); out["saved"] != "notes (2).txt" {
		t.Fatalf("edited file saved as %v, want notes (2).txt", out["saved"])
	}
	if got := check("notes.txt", 17, 1700003600); len(got) != 0 {
		t.Fatalf("second check should report the edited file present, missing=%v", got)
	}
	if out := upload("notes.txt", "balance: 9999 EUR", 1700003600); out["skipped"] != true {
		t.Fatalf("re-upload should be skipped, got %v", out)
	}
	if _, err := os.Lstat(filepath.Join(root, "backup", "notes (3).txt")); !os.IsNotExist(err) {
		t.Error("a third copy was saved; the (2) copy was not recognised")
	}

	future := time.Now().Add(48 * time.Hour).Unix() // camera with a wrong clock
	upload("future.txt", "from the future", future)
	if got := check("future.txt", 15, future); len(got) != 0 {
		t.Fatalf("far-future file should be present by size, missing=%v", got)
	}
	if out := upload("future.txt", "from the future", future); out["skipped"] != true {
		t.Fatalf("far-future re-upload should be skipped, got %v", out)
	}
}

// FAT32 keeps times in steps of two seconds. A photo taken at an odd second must still count as
// backed up there, or every backup run would save another copy of it.
func TestBackupOnDriveWithCoarseTimes(t *testing.T) {
	s := newTestServer(t, t.TempDir())
	do := signedIn(t, s)
	root, err := s.userRoot("admin")
	if err != nil {
		t.Fatal(err)
	}
	const taken = 1700000001 // odd
	url := fmt.Sprintf("/api/upload?path=/backup&name=photo.jpg&backup=1&mtime=%d", taken)
	for run := 1; run <= 3; run++ {
		if w := do("PUT", url, "a photo"); w.Code != http.StatusOK {
			t.Fatalf("run %d: %d %s", run, w.Code, w.Body)
		}
		des, err := os.ReadDir(filepath.Join(root, "backup"))
		if err != nil {
			t.Fatal(err)
		}
		if len(des) != 1 {
			t.Fatalf("run %d: %d copies of one unchanged photo", run, len(des))
		}
		stored := time.Unix(taken-1, 0) // what the drive keeps
		if err := os.Chtimes(filepath.Join(root, "backup", "photo.jpg"), stored, stored); err != nil {
			t.Fatal(err)
		}
	}
}
