package server

// Phone/computer backup support: the dashboard's Backup tab uploads photos, videos and folders
// to <user>/Phone Backup/<device>/<year>/<month>/ and must be safe to run again and again.
//   - POST /api/backup/check  tells the client which files the NAS does not have yet.
//   - /api/upload?backup=1    creates the folders, keeps the photo's own date, and NEVER
//     overwrites a different file that happens to have the same name (it saves "name (2).ext").

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
	"github.com/Saransh-Jainbu/nestnas/internal/fsx"
)

const maxCheck = 4000

type backupFile struct {
	Path  string `json:"path"`
	Size  int64  `json:"size"`
	MTime int64  `json:"mtime"` // unix seconds, 0 when the client does not send one
}

// saneMtime reports whether an mtime is one setPhotoDate would store: sent by
// the client and not more than 24 hours in the future.
func saneMtime(mtime int64) bool {
	return mtime > 0 && mtime <= time.Now().Add(24*time.Hour).Unix()
}

// alreadyBackedUp reports whether the stored file is the same file the client
// is offering: same size and, when the client sends a sane one, the same
// modified time. Size alone skipped a file edited without changing its size,
// leaving the old content on the NAS. The upload stores the client's mtime
// (see setPhotoDate), so an unchanged file still matches. A client that sends
// no mtime — or one setPhotoDate would refuse, like a camera with a wrong
// clock set far in the future — keeps the old size-only behaviour, since the
// stored file can never carry that date.
func alreadyBackedUp(fi os.FileInfo, plainSize, size, mtime int64) bool {
	if !fi.Mode().IsRegular() || plainSize != size {
		return false
	}
	if !saneMtime(mtime) {
		return true
	}
	// FAT32 keeps times in steps of two seconds, so an exact match would never come for half of
	// the files there, and each backup run would save them again.
	diff := fi.ModTime().Unix() - mtime
	return diff >= -2 && diff <= 2
}

// backupPresent reports whether the offered file is already stored at abs or
// as a "name (n).ext" sibling, and returns the matching path. A changed file
// is saved as "name (2).ext" (see uniqueName) while "name.ext" keeps its old
// date, so comparing only the exact path would report it missing — and save
// "(3)", "(4)"... — on every backup run.
func (s *Server) backupPresent(abs string, size, mtime int64) (string, bool) {
	ext := filepath.Ext(abs)
	base := strings.TrimSuffix(abs, ext)
	for i := 1; ; i++ {
		p := abs
		if i > 1 {
			p = base + " (" + itoa(i) + ")" + ext
		}
		fi, err := os.Lstat(p)
		if err != nil {
			if i == 1 {
				continue // the exact name may be gone while a (2) copy remains
			}
			return "", false
		}
		if alreadyBackedUp(fi, s.plainSize(p, fi), size, mtime) {
			return p, true
		}
	}
}

// backupCheck answers which of the given files are missing (absent, or present
// with a different size or modified time).
func (s *Server) backupCheck(w http.ResponseWriter, r *http.Request, u config.User) {
	var d struct {
		Files []backupFile `json:"files"`
	}
	if r.Method != http.MethodPost || !readJSON(w, r, &d) {
		return
	}
	if len(d.Files) > maxCheck {
		jerr(w, 400, "too many files in one check")
		return
	}
	missing := []int{}
	for i, f := range d.Files {
		_, abs, err := s.resolve(u, f.Path)
		if err != nil {
			missing = append(missing, i) // let the upload report the real problem
			continue
		}
		if _, ok := s.backupPresent(abs, f.Size, f.MTime); ok {
			continue
		}
		missing = append(missing, i)
	}
	jsonOut(w, 200, map[string]interface{}{"missing": missing, "have": len(d.Files) - len(missing)})
}

// mkdirChain creates abs (inside root) one folder at a time with os.Mkdir, never MkdirAll, so
// a drive that vanished a moment ago can't be re-created on the internal disk.
func mkdirChain(root, abs string) error {
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fsx.ErrEscape
	}
	if rel == "." {
		return nil
	}
	cur := root
	for _, comp := range strings.Split(rel, string(filepath.Separator)) {
		if !fsx.ValidName(comp) {
			return fsx.ErrEscape
		}
		cur = filepath.Join(cur, comp)
		if fi, err := os.Lstat(cur); err == nil {
			if !fi.IsDir() {
				return os.ErrExist
			}
			continue
		}
		if err := os.Mkdir(cur, 0o755); err != nil && !os.IsExist(err) {
			return err
		}
	}
	return nil
}

// uniqueName returns "name (2).ext", "name (3).ext"... for a path that is already taken.
func uniqueName(p string) string {
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 2; ; i++ {
		c := base + " (" + itoa(i) + ")" + ext
		if _, err := os.Lstat(c); os.IsNotExist(err) {
			return c
		}
	}
}

// setPhotoDate gives the saved file the photo's original date (if it is a sane value).
func setPhotoDate(path string, unix int64) {
	if !saneMtime(unix) {
		return
	}
	t := time.Unix(unix, 0)
	_ = os.Chtimes(path, t, t)
}
