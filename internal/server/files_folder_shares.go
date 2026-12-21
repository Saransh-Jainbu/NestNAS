package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
	"github.com/Saransh-Jainbu/nestnas/internal/fsx"
)

type sharedKey struct{}

func sharedRequest(r *http.Request) bool {
	return r.Context().Value(sharedKey{}) != nil || r.Context().Value(davShareContextKey{}) != nil
}

func quotaMessage(r *http.Request) string {
	if sharedRequest(r) {
		return "Not enough space left in the folder owner's NAS allowance"
	}
	return "Not enough space left in your NAS allowance"
}

func (s *Server) shareMutation(h userHandler) userHandler {
	return func(w http.ResponseWriter, r *http.Request, u config.User) {
		s.shareMu.Lock()
		defer s.shareMu.Unlock()
		h(w, r, u)
	}
}

// Reject names that Windows normalizes, even on a non-Windows server.
func validSharedName(part string) bool {
	return fsx.ValidName(part) && filepath.IsLocal(part) && !internalName(part) &&
		strings.TrimRight(part, ". ") == part && !strings.Contains(part, ":") &&
		!(strings.HasPrefix(part, ".") && strings.HasSuffix(part, ".part"))
}

// sharePath rejects ambiguous paths and symlinks, including links that would
// resolve inside the owner's files but outside the folder named by the grant.
func sharePath(root, rel string) (string, error) {
	rel = strings.Trim(rel, "/")
	for _, part := range strings.Split(rel, "/") {
		if rel == "" {
			break
		}
		if !validSharedName(part) {
			return "", fsx.ErrEscape
		}
	}
	abs, err := fsx.Resolve(root, rel)
	if err != nil {
		return "", err
	}
	for p := abs; p != root; p = filepath.Dir(p) {
		fi, err := os.Lstat(p)
		if err == nil && fi.Mode()&os.ModeSymlink != 0 {
			return "", fsx.ErrEscape
		}
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	return abs, nil
}

func (s *Server) folderShares(w http.ResponseWriter, r *http.Request, u config.User) {
	switch r.Method {
	case http.MethodGet:
		users := []string{}
		for _, other := range s.st.Users() {
			if other.Name != u.Name {
				users = append(users, other.Name)
			}
		}
		jsonOut(w, 200, map[string]any{"shares": s.st.FolderShares(u.Name), "users": users})
	case http.MethodPost:
		var input struct {
			Recipient string
			Path      string
			Write     bool
		}
		if !readJSON(w, r, &input) {
			return
		}
		root, err := s.userRoot(u.Name)
		if err != nil {
			jerr(w, 503, "Storage unavailable")
			return
		}
		rel := strings.Trim(input.Path, "/")
		abs, err := sharePath(root, rel)
		if err != nil || rel == "" {
			jerr(w, 400, "Choose a file or folder inside your Files tab")
			return
		}
		fi, err := os.Stat(abs)
		if err != nil || !(fi.IsDir() || fi.Mode().IsRegular()) {
			jerr(w, 400, "Choose an existing file or folder")
			return
		}
		recipient := strings.ToLower(strings.TrimSpace(input.Recipient))
		var share config.FolderShare
		if fi.IsDir() {
			share, err = s.st.AddFolderShare(u.Name, recipient, rel, input.Write)
		} else {
			share, err = s.st.AddFileShare(u.Name, recipient, rel)
		}
		switch err {
		case nil:
			jsonOut(w, 201, share)
		case config.ErrExists:
			jerr(w, 409, "This is already shared with that user")
		case config.ErrInvalid:
			jerr(w, 400, "Choose another NestNAS user")
		default:
			jerr(w, 500, "Could not save the folder share")
		}
	default:
		jerr(w, 405, "Method not allowed")
	}
}

func (s *Server) revokeFolderShare(w http.ResponseWriter, r *http.Request, u config.User) {
	if r.Method != http.MethodPost {
		jerr(w, 405, "POST only")
		return
	}
	var input struct{ ID string }
	if !readJSON(w, r, &input) {
		return
	}
	switch s.st.DeleteFolderShare(u.Name, input.ID) {
	case nil:
		jsonOut(w, 200, map[string]bool{"ok": true})
	case config.ErrNotFound:
		jerr(w, 404, "Folder share not found")
	default:
		jerr(w, 500, "Could not remove the folder share")
	}
}

func (s *Server) respondFolderShare(w http.ResponseWriter, r *http.Request, u config.User) {
	if r.Method != http.MethodPost {
		jerr(w, 405, "POST only")
		return
	}
	var input struct {
		ID     string
		Accept bool
	}
	if !readJSON(w, r, &input) {
		return
	}
	switch s.st.RespondFolderShare(u.Name, input.ID, input.Accept) {
	case nil:
		jsonOut(w, 200, map[string]bool{"ok": true})
	case config.ErrNotFound:
		jerr(w, 404, "Folder share not found")
	default:
		jerr(w, 500, "Could not save your answer")
	}
}

func (s *Server) incomingFolderShare(recipient, id string) (config.FolderShare, config.User, string, bool) {
	for _, share := range s.st.FolderShares(recipient) {
		if share.Recipient != recipient || share.ID != id || !share.Accepted {
			continue
		}
		owner, ok := s.st.User(share.Owner)
		if !ok {
			break
		}
		root, err := s.userRoot(owner.Name)
		if err != nil {
			break
		}
		abs, err := sharePath(root, share.Path)
		if err != nil {
			break
		}
		if fi, err := os.Stat(abs); err == nil && (share.File && fi.Mode().IsRegular() || !share.File && fi.IsDir()) {
			return share, owner, root, true
		}
	}
	return config.FolderShare{}, config.User{}, "", false
}

func shareTarget(root string, share config.FolderShare, rel string) (string, bool) {
	if share.File {
		// A shared file has nothing below it.
		if strings.Trim(rel, "/") != "" {
			return "", false
		}
		return "/" + share.Path, true
	}
	folder, err := sharePath(root, share.Path)
	if err != nil {
		return "", false
	}
	if _, err := sharePath(folder, rel); err != nil {
		return "", false
	}
	return "/" + path.Join(share.Path, rel), true
}

func (s *Server) sharedFiles(w http.ResponseWriter, r *http.Request, u config.User) {
	// Hold the share lock while the grant is resolved and the target opened, and let go when a
	// download or upload starts moving bytes (see share_lock.go).
	var lock *releaseOnce
	if r.Method == http.MethodPost {
		s.shareMu.Lock()
		lock = &releaseOnce{fn: s.shareMu.Unlock}
	} else {
		s.shareMu.RLock()
		lock = &releaseOnce{fn: s.shareMu.RUnlock}
	}
	defer lock.release()
	q := r.URL.Query()
	share, owner, root, ok := s.incomingFolderShare(u.Name, q.Get("id"))
	if !ok {
		jerr(w, 404, "Folder share not found")
		return
	}
	rel, ok := shareTarget(root, share, q.Get("path"))
	if !ok {
		jerr(w, 400, "Invalid shared folder path")
		return
	}
	q.Set("path", rel)
	r = r.Clone(context.WithValue(r.Context(), sharedKey{}, true))
	if r.Method == http.MethodGet || r.Method == http.MethodPut {
		w, r = streaming(w, r, lock)
	}
	q.Del("backup")
	r.URL.RawQuery = q.Encode()
	action := q.Get("action")
	if share.File && (r.Method != http.MethodGet || action == "list") {
		jerr(w, 403, "A shared file can only be opened or downloaded")
		return
	}
	if r.Method == http.MethodGet {
		switch action {
		case "list":
			s.list(w, r, owner)
		case "download":
			s.download(w, r, owner)
		case "thumb":
			s.thumb(w, r, owner)
		case "view":
			s.view(w, r, owner)
		default:
			jerr(w, 405, "Method not allowed")
		}
		return
	}
	if !share.Write {
		jerr(w, 403, "This folder is read-only")
		return
	}
	name := q.Get("name")
	if r.Method == http.MethodPut && action == "upload" {
		if !validSharedName(name) {
			jerr(w, 400, "Invalid file name")
			return
		}
		if _, ok := shareTarget(root, share, path.Join(strings.TrimPrefix(rel, "/"+share.Path), name)); !ok {
			jerr(w, 400, "Invalid upload target")
			return
		}
		s.upload(w, r, owner)
		return
	}
	if r.Method != http.MethodPost || rel == "/"+share.Path {
		jerr(w, 403, "Cannot change the shared root")
		return
	}
	// Rebuild the request from the validated path. Never forward a caller's JSON as the owner.
	body, err := json.Marshal(struct{ Path, Name string }{rel, name})
	if err != nil {
		jerr(w, 400, "Invalid request")
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	switch action {
	case "mkdir":
		s.mkdir(w, r, owner)
	case "delete":
		s.remove(w, r, owner)
	case "rename":
		if !validSharedName(name) {
			jerr(w, 400, "Invalid name")
			return
		}
		s.rename(w, r, owner)
	default:
		jerr(w, 405, "Method not allowed")
	}
}

func sharedDAVCollection(root string) string {
	for i := 1; ; i++ {
		name := "Shared with me"
		if i > 1 {
			name = fmt.Sprintf("Shared with me (%d)", i)
		}
		if _, err := os.Lstat(filepath.Join(root, name)); errors.Is(err, os.ErrNotExist) {
			return "/" + name
		} else if err != nil {
			return ""
		}
	}
}
