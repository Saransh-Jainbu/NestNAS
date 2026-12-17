package server

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

func TestShareTarget(t *testing.T) {
	root := t.TempDir()
	folder := filepath.Join(root, "photos")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	grant := config.FolderShare{Path: "photos"}
	for _, tc := range []struct {
		input string
		want  string
	}{
		{"", "/photos"},
		{"holiday/pic.jpg", "/photos/holiday/pic.jpg"},
		{"../private", ""},
		{"nested/../pic.jpg", ""},
		{".trash", ""},
		{"...", ""}, {"nested/... ", ""}, {"nested/.search", ""}, {"folder\\file", ""},
		{"nested/.upload-test.part", ""},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, ok := shareTarget(root, grant, tc.input)
			if ok != (tc.want != "") || got != tc.want {
				t.Fatalf("shareTarget(%q) = %q, %t, want %q", tc.input, got, ok, tc.want)
			}
		})
	}
}

func TestShareTargetRejectsLinks(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"photos", "private"} {
		if err := os.Mkdir(filepath.Join(root, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "private"), filepath.Join(root, "photos", "link")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, ok := shareTarget(root, config.FolderShare{Path: "photos"}, "link/file"); ok {
		t.Fatal("accepted a symlink into the owner's unshared folder")
	}
}

func TestIncomingAliases(t *testing.T) {
	aliases := incomingAliases([]config.FolderShare{
		{ID: "one", Owner: "alice", Recipient: "bob", Path: "family/photos", Accepted: true},
		{ID: "two", Owner: "alice", Recipient: "bob", Path: "trip/photos", Accepted: true},
		{ID: "three", Owner: "bob", Recipient: "alice", Path: "private", Accepted: true},
		{ID: "four", Owner: "alice", Recipient: "bob", Path: "waiting", Accepted: false},
	}, "bob")
	if len(aliases) != 2 || aliases["photos (alice)"] != "one" || aliases["photos (alice) (2)"] != "two" {
		t.Fatalf("unexpected aliases: %v", aliases)
	}
	files := incomingAliases([]config.FolderShare{
		{ID: "a", Owner: "alice", Recipient: "bob", Path: "docs/report.final.pdf", File: true, Accepted: true},
		{ID: "b", Owner: "alice", Recipient: "bob", Path: "other/report.final.pdf", File: true, Accepted: true},
		{ID: "c", Owner: "alice", Recipient: "bob", Path: "README", File: true, Accepted: true},
	}, "bob")
	if len(files) != 3 || files["report.final (alice).pdf"] != "a" || files["report.final (alice) (2).pdf"] != "b" || files["README (alice)"] != "c" {
		t.Fatalf("unexpected file aliases: %v", files)
	}
}

func TestPersonalCollectionWins(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "Shared with me"), 0700); err != nil {
		t.Fatal(err)
	}
	if got := sharedDAVCollection(root); got != "/Shared with me (2)" {
		t.Fatal(got)
	}
}
