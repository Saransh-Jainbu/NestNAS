package config

import "testing"

func TestFolderSharesPersistAndRevokeOnAccountRemoval(t *testing.T) {
	dir := t.TempDir()
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Setup("owner", "password123", t.TempDir(), GB); err != nil {
		t.Fatal(err)
	}
	if err := store.AddUser("recipient", "password123", GB, false); err != nil {
		t.Fatal(err)
	}
	grant, err := store.AddFolderShare("owner", "recipient", "photos", true)
	if err != nil {
		t.Fatal(err)
	}
	store, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if shares := store.FolderShares("recipient"); len(shares) != 1 || shares[0] != grant {
		t.Fatalf("stored shares = %+v, want %+v", shares, grant)
	}
	if err := store.DeleteFolderShare("unrelated", grant.ID); err != ErrNotFound {
		t.Fatalf("unrelated user revocation = %v, want ErrNotFound", err)
	}
	if err := store.DeleteUser("recipient"); err != nil {
		t.Fatal(err)
	}
	store, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if shares := store.FolderShares("owner"); len(shares) != 0 {
		t.Fatalf("account removal left grants: %+v", shares)
	}
}

func TestFolderGrantLifecycle(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Setup("owner", "password123", t.TempDir(), GB); err != nil {
		t.Fatal(err)
	}
	if err = s.AddUser("recipient", "password123", GB, false); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"photos", "photos/sub", "photos2"} {
		if _, err = s.AddFolderShare("owner", "recipient", p, true); err != nil {
			t.Fatal(err)
		}
	}
	for _, step := range []struct{ from, to string }{{"photos", "family"}, {"family", "archive/family"}} {
		if err = s.MoveSharePaths("owner", "/"+step.from, "/"+step.to); err != nil {
			t.Fatal(err)
		}
		s, err = Open(dir)
		if err != nil {
			t.Fatal(err)
		}
		got := s.FolderShares("recipient")
		if len(got) != 3 || got[0].Path != step.to || got[1].Path != step.to+"/sub" || got[2].Path != "photos2" {
			t.Fatalf("after %s: %+v", step.from, got)
		}
	}
	if err = s.RemoveShares("owner", func(p string) bool { return p == "/archive/family" || p == "/archive/family/sub" }); err != nil {
		t.Fatal(err)
	}
	s, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := s.FolderShares("recipient"); len(got) != 1 || got[0].Path != "photos2" {
		t.Fatalf("after deletion: %+v", got)
	}
}

func TestFolderShareNeedsAnswer(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Setup("owner", "password123", t.TempDir(), GB); err != nil {
		t.Fatal(err)
	}
	if err = s.AddUser("recipient", "password123", GB, false); err != nil {
		t.Fatal(err)
	}
	g, err := s.AddFolderShare("owner", "recipient", "photos", false)
	if err != nil || g.Accepted {
		t.Fatalf("a new share must wait for an answer: %+v %v", g, err)
	}
	if err = s.RespondFolderShare("owner", g.ID, true); err != ErrNotFound {
		t.Fatalf("only the recipient can answer, got %v", err)
	}
	if err = s.RespondFolderShare("recipient", g.ID, true); err != nil {
		t.Fatal(err)
	}
	if s, err = Open(dir); err != nil {
		t.Fatal(err)
	}
	if got := s.FolderShares("recipient"); len(got) != 1 || !got[0].Accepted {
		t.Fatalf("acceptance was not saved: %+v", got)
	}
	if err = s.RespondFolderShare("recipient", g.ID, false); err != nil {
		t.Fatal(err)
	}
	if got := s.FolderShares("recipient"); len(got) != 0 {
		t.Fatalf("rejecting must remove the share: %+v", got)
	}
	if err = s.RespondFolderShare("recipient", g.ID, true); err != ErrNotFound {
		t.Fatalf("answering a removed share = %v, want ErrNotFound", err)
	}
}
