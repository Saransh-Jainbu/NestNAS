package server

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestUploadSessionID(t *testing.T) {
	for _, id := range []string{"", "../escape", "ABCDEF", "xyz", "111111111111111111111111111111111111111111111111/"} {
		if validUploadID(id) {
			t.Fatalf("accepted bad session ID %q", id)
		}
	}
	if !validUploadID("0123456789abcdef0123456789abcdef0123456789abcdef") {
		t.Fatal("rejected valid session ID")
	}
}

func TestUploadMetaAndQuotaReservation(t *testing.T) {
	root := t.TempDir()
	base, err := ensureUploadsDir(root)
	if err != nil {
		t.Fatal(err)
	}
	id := "0123456789abcdef0123456789abcdef0123456789abcdef"
	dir := filepath.Join(base, id)
	if err = os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	m := uploadSession{ID: id, Path: "/", Name: "large.mov", Size: 1024, Offset: 4, Updated: time.Now().Unix()}
	if err = writeUploadMeta(dir, m); err != nil {
		t.Fatal(err)
	}
	got, err := readUploadMeta(dir)
	if err != nil || got.Size != 1024 || got.Offset != 4 {
		t.Fatalf("metadata not restored: %+v %v", got, err)
	}
	if err = os.WriteFile(uploadPart(dir, 0), []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(root, "existing"), []byte("12345"), 0600); err != nil {
		t.Fatal(err)
	}
	s := &Server{}
	if n := s.storedBytes(&userQuota{}, root); n != 1029 {
		t.Fatalf("counted %d, want existing 5 + reserved 1024", n)
	}
	if err = writeUploadMeta(dir, uploadSession{ID: id, Name: "large.mov", Size: 1024, Offset: 4, Updated: time.Now().Add(-25 * time.Hour).Unix()}); err != nil {
		t.Fatal(err)
	}
	cleanUploadSessions(root)
	if _, err = os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("expired session was not cleaned: %v", err)
	}
	if n := s.storedBytes(&userQuota{}, root); n != 5 {
		t.Fatalf("reservation still counted after cleanup: %d", n)
	}
}

func TestUploadSessionRejectsInvalidMetadata(t *testing.T) {
	root := t.TempDir()
	dir, err := ensureUploadsDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(filepath.Join(dir, "0123456789abcdef0123456789abcdef0123456789abcdef"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err = readUploadMeta(filepath.Join(dir, "0123456789abcdef0123456789abcdef0123456789abcdef")); err == nil {
		t.Fatal("accepted missing metadata")
	}
	if !internalName(".UPLOADS") || !inTrash("/.uploads/example") {
		t.Fatal("staged files are accessible by ordinary file paths")
	}
}
