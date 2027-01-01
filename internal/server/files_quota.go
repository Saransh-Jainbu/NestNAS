package server

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
)

// Every write checks the allowance before it starts, but writes running side by side all see the
// same free space. So the check is repeated, one at a time, right before a file is put in place:
// uploads do it in commitUpload, and copies claim their size beforehand with reserve.

// userQuota serialises the writes that are about to count against one user's allowance, so a
// scan of one person's folder never holds up anyone else.
type userQuota struct {
	mu       sync.Mutex
	reserved int64 // bytes claimed by running copies
}

func (s *Server) quotaOf(user string) *userQuota {
	q, _ := s.quotas.LoadOrStore(user, &userQuota{})
	return q.(*userQuota)
}

// trackTemp notes an upload that is still being written, so it isn't counted until it lands.
// done must be called once the temporary file has been renamed or removed.
func (s *Server) trackTemp(path string) (done func()) {
	key := filepath.Base(path) // random, so unique; the folder's spelling can differ on some drives
	s.temps.Store(key, true)
	return func() { s.temps.Delete(key) }
}

// storedBytes is what counts against the allowance right now: everything in the folder except
// unfinished uploads, plus what running copies have claimed. q.mu is held.
func (s *Server) storedBytes(q *userQuota, root string) int64 {
	total := q.reserved
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && filepath.Dir(p) == root && internalName(d.Name()) && strings.EqualFold(strings.TrimRight(d.Name(), ". "), uploadsName) {
			return filepath.SkipDir // count declared session reservations, not encrypted chunk bytes
		}
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		if _, unfinished := s.temps.Load(d.Name()); unfinished {
			return nil
		}
		if info, err := d.Info(); err == nil {
			total += info.Size()
		}
		return nil
	})
	total += stagedUsage(root)
	return total
}

// reserve claims n bytes of the allowance for a copy that is about to be made. release must be
// called when the copy is finished (or failed). ok is false if it doesn't fit.
func (s *Server) reserve(u config.User, root string, n int64) (release func(), ok bool) {
	q := s.quotaOf(u.Name)
	q.mu.Lock()
	defer q.mu.Unlock()
	if s.storedBytes(q, root)+n > u.QuotaBytes {
		return nil, false
	}
	q.reserved += n
	return func() {
		q.mu.Lock()
		defer q.mu.Unlock()
		q.reserved -= n
	}, true
}

var errOverQuota = errors.New("over the allowance")

// commitUpload moves the finished temporary file (n bytes of content) to dest, keeping the old
// file as a version. It returns errOverQuota if other writes have used up the space meanwhile.
func (s *Server) commitUpload(u config.User, root, tmp, dest string, n int64) error {
	q := s.quotaOf(u.Name)
	q.mu.Lock()
	defer q.mu.Unlock()
	if s.storedBytes(q, root)+n > u.QuotaBytes {
		return errOverQuota
	}
	if err := s.replaceWithVersion(root, tmp, dest); err != nil {
		return err
	}
	s.temps.Delete(filepath.Base(tmp))
	return nil
}

// replaceWithVersion commits a staged replacement. The caller holds the owner's quota lock so
// a duplicate check cannot see the interval between saving the old version and installing the new file.
func (s *Server) replaceWithVersion(root, tmp, dest string) error {
	undo := s.saveVersion(root, dest)
	if err := os.Rename(tmp, dest); err != nil {
		undo()
		return err
	}
	return nil
}

func (s *Server) commitRestore(user, root, tmp, dest string) error {
	q := s.quotaOf(user)
	q.mu.Lock()
	defer q.mu.Unlock()
	return s.replaceWithVersion(root, tmp, dest)
}

var errDiskFull = errors.New("the disk is nearly full")

// diskFreeFn is a variable so tests can fill the disk.
var diskFreeFn = diskFree

// diskGuard stops an upload before it eats the free-space reserve. The declared length can't be
// relied on for that: it may be missing, and other uploads are filling the same disk.
type diskGuard struct {
	r     io.Reader
	dir   string
	since int64 // bytes read since the last look; starts high so the first read looks
}

const diskGuardStep = 16 << 20

func newDiskGuard(r io.Reader, dir string) *diskGuard {
	return &diskGuard{r: r, dir: dir, since: diskGuardStep}
}

func (g *diskGuard) Read(p []byte) (int, error) {
	if g.since >= diskGuardStep {
		g.since = 0
		if free, ok := diskFreeFn(g.dir); ok && free < uint64(config.GB/20) {
			return 0, errDiskFull
		}
	}
	n, err := g.r.Read(p)
	g.since += int64(n)
	return n, err
}

// revokeShares ends the links to what was just deleted, so that a later file with the same name
// isn't served to whoever holds an old link. Case is ignored for drives that ignore it; a link
// whose file is still there is kept.
func (s *Server) revokeShares(user, root, rel string) {
	gone := strings.ToLower(rel)
	_ = s.st.RemoveShares(user, func(p string) bool {
		// Exact grants end even if a concurrent upload recreates the old path.
		if p == rel || strings.HasPrefix(p, rel+"/") {
			return true
		}
		low := strings.ToLower(p)
		if low != gone && !strings.HasPrefix(low, gone+"/") {
			return false
		}
		_, err := os.Lstat(storedPath(root, p))
		return errors.Is(err, fs.ErrNotExist)
	})
}
