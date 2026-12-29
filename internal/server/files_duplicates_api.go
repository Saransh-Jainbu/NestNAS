package server

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Saransh-Jainbu/nestnas/internal/auth"
	"github.com/Saransh-Jainbu/nestnas/internal/config"
	"github.com/Saransh-Jainbu/nestnas/internal/fsx"
)

const (
	duplicateLifetime    = 10 * time.Minute
	duplicateMaxJobs     = 8
	duplicateMoveTimeout = 5 * time.Minute
)

type duplicateJobs struct {
	sync.Mutex
	jobs    map[string]*duplicateJob
	running bool // at most one scan on this server
}

type duplicateJob struct {
	id, root       string
	rootInfo       os.FileInfo
	owner          config.User
	cancel         context.CancelFunc
	phase, message string
	groups         []duplicateGroup
	truncated      bool
	timedOut       bool
	checked        atomic.Int64
	expires        time.Time
}

func (s *Server) duplicateRoot(u config.User) (string, os.FileInfo, bool) {
	if s.isMoving() || s.locked() || s.st.Converting() != "" {
		return "", nil, false
	}
	root, err := s.userRoot(u.Name)
	if err != nil {
		return "", nil, false
	}
	info, err := os.Lstat(root)
	return root, info, err == nil && info.IsDir()
}

func (s *Server) duplicateScan(w http.ResponseWriter, r *http.Request, u config.User) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		jerr(w, http.StatusMethodNotAllowed, "Use GET or POST")
		return
	}
	root, info, ok := s.duplicateRoot(u)
	if !ok {
		jerr(w, 409, "Storage is not ready to scan")
		return
	}
	jobs := &s.duplicates
	jobs.Lock()
	defer jobs.Unlock()
	for name, job := range jobs.jobs {
		if time.Now().After(job.expires) {
			job.cancel()
			delete(jobs.jobs, name)
		}
	}
	job := jobs.jobs[u.Name]
	if job != nil && (job.root != root || !os.SameFile(job.rootInfo, info) || job.owner.Salt != u.Salt) {
		job.cancel()
		delete(jobs.jobs, u.Name)
		job = nil
	}
	if r.Method == http.MethodPost {
		var req struct{ Cancel bool }
		if !readJSON(w, r, &req) {
			return
		}
		if req.Cancel {
			if job != nil {
				job.cancel()
				delete(jobs.jobs, u.Name)
			}
			jsonOut(w, 200, map[string]bool{"ok": true})
			return
		}
		if job != nil && job.phase == "scanning" {
			s.writeDuplicateJob(w, job)
			return
		}
		if jobs.running || (job == nil && len(jobs.jobs) >= duplicateMaxJobs) {
			jerr(w, 409, "The duplicate scanner is busy. Try again in a moment.")
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		job = &duplicateJob{id: auth.Token(16), root: root, rootInfo: info, owner: u, cancel: cancel, phase: "scanning", groups: []duplicateGroup{}, expires: time.Now().Add(duplicateLifetime)}
		if jobs.jobs == nil {
			jobs.jobs = make(map[string]*duplicateJob)
		}
		jobs.jobs[u.Name] = job
		jobs.running = true
		go s.runDuplicateJob(ctx, job)
	}
	s.writeDuplicateJob(w, job)
}

func (s *Server) writeDuplicateJob(w http.ResponseWriter, job *duplicateJob) {
	if job == nil {
		jsonOut(w, 200, map[string]any{"phase": "idle", "groups": []duplicateGroup{}})
		return
	}
	jsonOut(w, 200, map[string]any{"id": job.id, "phase": job.phase, "checked": job.checked.Load(), "error": job.message, "groups": job.groups, "truncated": job.truncated, "timed_out": job.timedOut, "entry_limit": duplicateEntryLimit})
}

func (s *Server) runDuplicateJob(ctx context.Context, job *duplicateJob) {
	defer job.cancel()
	groups, truncated, err := s.scanDuplicateProgress(ctx, job.root, &job.checked, duplicateEntryLimit)
	live, signed := s.st.User(job.owner.Name)
	root, info, available := s.duplicateRoot(job.owner)
	jobs := &s.duplicates
	jobs.Lock()
	defer jobs.Unlock()
	jobs.running = false
	if jobs.jobs[job.owner.Name] != job {
		return
	}
	switch {
	case !signed || live.Salt != job.owner.Salt || !available || root != job.root || !os.SameFile(info, job.rootInfo):
		delete(jobs.jobs, job.owner.Name)
	case err == nil:
		job.phase = "ready"
		job.groups = groups
		job.truncated = truncated
	case errors.Is(err, context.DeadlineExceeded):
		job.phase = "ready"
		job.groups = groups
		job.truncated, job.timedOut = true, true
	default:
		job.phase = "failed"
		job.message = "The scan could not finish. Check that storage is connected and files are not changing, then try again."
	}
}

func findDuplicatePair(groups []duplicateGroup, rel string) (duplicateGroup, duplicateFile, duplicateFile, int) {
	for i, g := range groups {
		if len(g.Files) < 2 {
			continue
		}
		for j, f := range g.Files {
			if f.Path == rel {
				return g, f, g.Files[(j+1)%len(g.Files)], i
			}
		}
	}
	return duplicateGroup{}, duplicateFile{}, duplicateFile{}, -1
}

func (s *Server) duplicateTrash(w http.ResponseWriter, r *http.Request, u config.User) {
	if r.Method != http.MethodPost {
		jerr(w, 405, "POST only")
		return
	}
	var req struct{ ID, Path string }
	if !readJSON(w, r, &req) {
		return
	}
	// Copy the selected pair, then release the results lock while reading disk.
	jobs := &s.duplicates
	jobs.Lock()
	job := jobs.jobs[u.Name]
	if job == nil || job.id != req.ID || job.phase != "ready" || time.Now().After(job.expires) || job.owner.Salt != u.Salt {
		jobs.Unlock()
		jerr(w, 409, "Scan again before moving a duplicate.")
		return
	}
	group, file, keeper, index := findDuplicatePair(job.groups, req.Path)
	jobs.Unlock()
	if index < 0 || os.SameFile(file.info, keeper.info) {
		jerr(w, 409, "A separate copy must remain. Scan again before moving this file.")
		return
	}
	if !s.duplicateMoveBusy.CompareAndSwap(false, true) {
		jerr(w, 409, "Another duplicate is being checked. Try again in a moment.")
		return
	}
	defer s.duplicateMoveBusy.Store(false)

	stale := func() { jerr(w, 409, "A copy changed or is no longer available. Scan again; nothing was moved.") }
	root, info, available := s.duplicateRoot(u)
	if !available || root != job.root || !os.SameFile(info, job.rootInfo) {
		stale()
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), duplicateMoveTimeout)
	defer cancel()
	buf := make([]byte, 64*1024)
	for _, f := range []duplicateFile{file, keeper} {
		sum, err := s.hashDuplicate(ctx, root, duplicateCandidate{f.Path, f.info}, group.Size, buf)
		if err != nil {
			writeDuplicateCheckError(w, err)
			return
		}
		if sum != group.sum {
			stale()
			return
		}
	}
	// The expensive reads are over. Serialize only rechecking identity and
	// moving with normal delete/rename/DAV and overwrite-at-commit operations.
	s.shareMu.Lock()
	defer s.shareMu.Unlock()
	q := s.quotaOf(u.Name)
	q.mu.Lock()
	defer q.mu.Unlock()
	atomic.AddInt32(&s.activeWrites, 1)
	defer atomic.AddInt32(&s.activeWrites, -1)
	jobs.Lock()
	defer jobs.Unlock()
	live, signed := s.currentUser(r)
	currentRoot, info, available := s.duplicateRoot(u)
	if err := ctx.Err(); err != nil {
		writeDuplicateCheckError(w, err)
		return
	}
	if !signed || live.Name != u.Name || jobs.jobs[u.Name] != job ||
		time.Now().After(job.expires) || !available || currentRoot != root || !os.SameFile(info, job.rootInfo) {
		stale()
		return
	}
	_, _, currentKeeper, currentIndex := findDuplicatePair(job.groups, req.Path)
	if currentIndex < 0 || currentKeeper.Path != keeper.Path {
		stale()
		return
	}
	index = currentIndex
	absolute, valid := duplicateLivePath(root, file)
	if _, keepValid := duplicateLivePath(root, keeper); !valid || !keepValid {
		stale()
		return
	}
	if err := moveToTrash(root, absolute, file.Path); err != nil {
		jerr(w, 500, "The file could not be moved to Trash.")
		return
	}
	s.revokeShares(u.Name, root, file.Path)
	s.invalidate(u.Name)
	// Remove moved copy from this snapshot. Still immutable for readers because
	// only this writer can update the slice; every response uses the jobs lock.
	files := job.groups[index].Files[:0]
	for _, f := range job.groups[index].Files {
		if f.Path != file.Path {
			files = append(files, f)
		}
	}
	if len(files) < 2 {
		job.groups = append(job.groups[:index], job.groups[index+1:]...)
	} else {
		job.groups[index].Files = files
	}
	jsonOut(w, 200, map[string]bool{"ok": true})
}

func writeDuplicateCheckError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		jerr(w, http.StatusRequestTimeout, "Checking took too long. Try again; nothing was moved.")
	case errors.Is(err, context.Canceled):
		jerr(w, http.StatusRequestTimeout, "Checking was canceled. Nothing was moved.")
	case errors.Is(err, errDuplicateFileChanged), errors.Is(err, os.ErrNotExist):
		jerr(w, http.StatusConflict, "A copy changed or is no longer available. Scan again; nothing was moved.")
	default:
		jerr(w, http.StatusInternalServerError, "A copy could not be read. Check that storage is available and try again; nothing was moved.")
	}
}

// Do not follow aliases discovered after the scan, even within the user's root.
func duplicateLivePath(root string, f duplicateFile) (string, bool) {
	absolute, err := fsx.Resolve(root, f.Path)
	if err != nil {
		return "", false
	}
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", false
	}
	realFile, err := filepath.EvalSymlinks(absolute)
	if err != nil || realFile != filepath.Join(realRoot, filepath.FromSlash(f.Path)) {
		return "", false
	}
	stat, err := os.Lstat(absolute)
	return absolute, err == nil && matchesDuplicate(f.info, stat)
}
