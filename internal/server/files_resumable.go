package server

// Resumable uploads use independently encrypted, immutable chunks. Only finalization writes
// a visible file, using the same content I/O, versioning and disk guard as ordinary uploads.
// Session metadata lives in the user's reserved .uploads folder and survives server restarts.
import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Saransh-Jainbu/nestnas/internal/config"
	"github.com/Saransh-Jainbu/nestnas/internal/fsx"
)

// Active sessions are claimed under the user quota lock; cleanup must not remove them.
var activeUploadSessions sync.Map

const uploadsName = ".uploads"
const uploadChunkSize int64 = 4 << 20
const uploadSessionTTL = 24 * time.Hour

type uploadSession struct {
	ID      string `json:"id"`
	Path    string `json:"path"`
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	Offset  int64  `json:"offset"`
	Backup  bool   `json:"backup"`
	MTime   int64  `json:"mtime"`
	Updated int64  `json:"updated"`
}

func validUploadID(id string) bool {
	if len(id) != 48 || strings.ToLower(id) != id {
		return false
	}
	b, err := hex.DecodeString(id)
	return err == nil && len(b) == 24
}

func uploadDir(root, id string) string { return filepath.Join(root, uploadsName, id) }
func uploadPart(dir string, offset int64) string {
	return filepath.Join(dir, fmt.Sprintf("part-%016x.blob", offset))
}

func ensureUploadsDir(root string) (string, error) {
	dir := filepath.Join(root, uploadsName)
	err := os.Mkdir(dir, 0700)
	if err != nil && !os.IsExist(err) {
		return "", err
	}
	fi, err := os.Lstat(dir)
	if err != nil || !fi.IsDir() || fi.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("invalid upload storage")
	}
	return dir, nil
}

func readUploadMeta(dir string) (uploadSession, error) {
	var m uploadSession
	f, err := os.Open(filepath.Join(dir, "meta.json"))
	if err != nil {
		return m, err
	}
	defer func() { _ = f.Close() }()
	if err = json.NewDecoder(io.LimitReader(f, 4096)).Decode(&m); err != nil {
		return m, err
	}
	if !validUploadID(m.ID) || m.Size < 0 || m.Offset < 0 || m.Offset > m.Size || !fsx.ValidName(m.Name) {
		return m, errors.New("invalid session metadata")
	}
	return m, nil
}

func writeUploadMeta(dir string, m uploadSession) error {
	f, err := os.CreateTemp(dir, ".meta-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0600); err == nil {
		err = json.NewEncoder(f).Encode(m)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, "meta.json"))
}

// stagedUsage counts the declared logical sizes rather than both staged chunks and eventual
// assembled bytes. It is called while the user's quota mutex is held.
func stagedUsage(root string) int64 {
	base := filepath.Join(root, uploadsName)
	des, err := os.ReadDir(base)
	if err != nil {
		return 0
	}
	var n int64
	for _, d := range des {
		p := filepath.Join(base, d.Name())
		if !d.IsDir() {
			if fi, e := d.Info(); e == nil {
				n += fi.Size()
			}
			continue
		}
		m, e := readUploadMeta(p)
		if e == nil && m.ID == d.Name() {
			n += m.Size
		} else {
			n += dirSize(p)
		}
	}
	return n
}

func cleanUploadSessions(root string) {
	base := filepath.Join(root, uploadsName)
	des, err := os.ReadDir(base)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-uploadSessionTTL).Unix()
	for _, d := range des {
		if !d.IsDir() || !validUploadID(d.Name()) {
			continue
		}
		p := filepath.Join(base, d.Name())
		if _, active := activeUploadSessions.Load(p); active {
			continue
		}
		m, e := readUploadMeta(p)
		if e == nil && m.ID == d.Name() {
			if m.Updated < cutoff {
				_ = os.RemoveAll(p)
			}
			continue
		}
		// Orphans left by a crash expire too, without following symlinks.
		if fi, e := d.Info(); e == nil && fi.ModTime().Unix() < cutoff {
			_ = os.RemoveAll(p)
		}
	}
}

func (s *Server) uploadCleanupLoop() {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for range t.C {
		if !s.st.Configured() || !s.storageOK() || s.isMoving() {
			continue
		}
		for _, u := range s.st.Users() {
			root, err := s.userRoot(u.Name)
			if err != nil {
				continue
			}
			q := s.quotaOf(u.Name)
			q.mu.Lock()
			cleanUploadSessions(root)
			q.mu.Unlock()
			s.invalidate(u.Name)
		}
	}
}

func (s *Server) sessionFor(u config.User, id string) (root, dir string, m uploadSession, err error) {
	if !validUploadID(id) {
		return "", "", m, os.ErrNotExist
	}
	root, err = s.userRoot(u.Name)
	if err != nil {
		return
	}
	dir = uploadDir(root, id)
	m, err = readUploadMeta(dir)
	if err != nil || m.ID != id {
		err = os.ErrNotExist
		return
	}
	return
}

func (s *Server) uploadSessionStart(w http.ResponseWriter, r *http.Request, u config.User) {
	if r.Method != http.MethodPost {
		jerr(w, 405, "POST only")
		return
	}
	atomic.AddInt32(&s.activeWrites, 1)
	defer atomic.AddInt32(&s.activeWrites, -1)
	if s.isMoving() {
		jerr(w, 503, storageMovingMsg)
		return
	}
	var d struct {
		Path   string `json:"path"`
		Name   string `json:"name"`
		Size   int64  `json:"size"`
		Backup bool   `json:"backup"`
		MTime  int64  `json:"mtime"`
	}
	if !readJSON(w, r, &d) {
		return
	}
	if !fsx.ValidName(d.Name) || d.Size < 0 || len(d.Name) > 255 || len(d.Path) > 2048 {
		jerr(w, 400, "bad upload target")
		return
	}
	root, folder, err := s.resolve(u, d.Path)
	if err != nil {
		jerr(w, 400, "bad upload target")
		return
	}
	if d.Backup {
		if err = mkdirChain(root, folder); err != nil {
			jerr(w, 400, "can't create the backup folder")
			return
		}
	}
	if fi, e := os.Stat(folder); e != nil || !fi.IsDir() {
		jerr(w, 400, "bad upload target")
		return
	}
	dest := filepath.Join(folder, d.Name)
	if reserved(root, dest) {
		jerr(w, 400, reservedNameMsg)
		return
	}
	if fi, e := os.Lstat(dest); e == nil && fi.IsDir() {
		jerr(w, 409, "A folder with that name exists")
		return
	}
	q := s.quotaOf(u.Name)
	q.mu.Lock()
	defer q.mu.Unlock()
	cleanUploadSessions(root)
	if d.Size > u.QuotaBytes || s.storedBytes(q, root) > u.QuotaBytes-d.Size {
		jerr(w, 413, quotaMessage(r))
		return
	}
	if free, ok := diskFreeFn(root); ok && uint64(d.Size) > 0 && (free < uint64(config.GB/20) || (free-uint64(config.GB/20))/2 < uint64(d.Size)) {
		jerr(w, 507, "The laptop's disk is nearly full")
		return
	}
	if d.Backup {
		if found, ok := s.backupPresent(dest, d.Size, d.MTime); ok {
			jsonOut(w, 200, map[string]interface{}{"ok": true, "skipped": true, "saved": filepath.Base(found)})
			return
		}
	}
	base, e := ensureUploadsDir(root)
	if e != nil {
		jerr(w, 500, "can't prepare upload")
		return
	}
	var random [24]byte
	if _, e = rand.Read(random[:]); e != nil {
		jerr(w, 500, "can't prepare upload")
		return
	}
	if sessions, e := os.ReadDir(base); e != nil || len(sessions) >= 64 {
		jerr(w, 429, "Too many active uploads. Finish or cancel an earlier upload.")
		return
	}
	id := hex.EncodeToString(random[:])
	dir := filepath.Join(base, id)
	if e = os.Mkdir(dir, 0700); e != nil {
		jerr(w, 500, "can't prepare upload")
		return
	}
	m := uploadSession{ID: id, Path: d.Path, Name: d.Name, Size: d.Size, Backup: d.Backup, MTime: d.MTime, Updated: time.Now().Unix()}
	if e = writeUploadMeta(dir, m); e != nil {
		os.RemoveAll(dir)
		jerr(w, 500, "can't prepare upload")
		return
	}
	s.invalidate(u.Name)
	jsonOut(w, 201, map[string]interface{}{"id": id, "offset": int64(0), "size": d.Size, "chunkSize": uploadChunkSize})
}

func (s *Server) uploadSessionStatus(w http.ResponseWriter, r *http.Request, u config.User) {
	if r.Method != http.MethodGet {
		jerr(w, 405, "GET only")
		return
	}
	root, err := s.userRoot(u.Name)
	if err != nil {
		jerr(w, 503, "storage unavailable")
		return
	}
	q := s.quotaOf(u.Name)
	q.mu.Lock()
	defer q.mu.Unlock()
	cleanUploadSessions(root)
	if r.URL.Query().Get("id") == "" {
		sessions := make([]uploadSession, 0)
		base := filepath.Join(root, uploadsName)
		entries, _ := os.ReadDir(base)
		for _, entry := range entries {
			if !entry.IsDir() || !validUploadID(entry.Name()) {
				continue
			}
			m, err := readUploadMeta(filepath.Join(base, entry.Name()))
			if err == nil && m.ID == entry.Name() {
				sessions = append(sessions, m)
			}
		}
		jsonOut(w, 200, map[string]interface{}{"sessions": sessions})
		return
	}
	_, _, m, e := s.sessionFor(u, r.URL.Query().Get("id"))
	if e != nil {
		jerr(w, 404, "upload session not found or expired")
		return
	}
	jsonOut(w, 200, map[string]interface{}{"id": m.ID, "offset": m.Offset, "size": m.Size, "chunkSize": uploadChunkSize})
}

func (s *Server) uploadSessionChunk(w http.ResponseWriter, r *http.Request, u config.User) {
	if r.Method != http.MethodPut {
		jerr(w, 405, "PUT only")
		return
	}
	offset, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	if err != nil || offset < 0 {
		jerr(w, 400, "bad offset")
		return
	}
	q := s.quotaOf(u.Name)
	q.mu.Lock()
	locked := true
	defer func() {
		if locked {
			q.mu.Unlock()
		}
	}()
	root, dir, m, err := s.sessionFor(u, r.URL.Query().Get("id"))
	if err != nil {
		jerr(w, 404, "upload session not found or expired")
		return
	}
	if _, busy := activeUploadSessions.LoadOrStore(dir, true); busy {
		jerr(w, 409, "upload session busy")
		return
	}
	defer activeUploadSessions.Delete(dir)
	if m.Updated < time.Now().Add(-uploadSessionTTL).Unix() {
		os.RemoveAll(dir)
		jerr(w, 404, "upload session expired")
		return
	}
	if m.Offset != offset {
		jsonOut(w, 409, map[string]interface{}{"error": "offset changed", "offset": m.Offset})
		return
	}
	if offset >= m.Size {
		jerr(w, 409, "upload already complete")
		return
	}
	allowed := m.Size - offset
	if allowed > uploadChunkSize {
		allowed = uploadChunkSize
	}
	if r.ContentLength <= 0 || r.ContentLength > allowed {
		jerr(w, 413, "invalid chunk length")
		return
	}
	if s.storedBytes(q, root) > u.QuotaBytes {
		jerr(w, 413, quotaMessage(r))
		return
	}
	atomic.AddInt32(&s.activeWrites, 1)
	defer atomic.AddInt32(&s.activeWrites, -1)
	if s.isMoving() {
		jerr(w, 503, storageMovingMsg)
		return
	}
	q.mu.Unlock()
	locked = false
	part := uploadPart(dir, offset)
	// An orphaned chunk may survive a crash between data and metadata persistence.
	_ = os.Remove(part)
	f, err := os.OpenFile(part, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		jerr(w, 500, "can't write chunk")
		return
	}
	cw, err := s.newContentWriter(f)
	if err != nil {
		_ = f.Close()
		os.Remove(part)
		contentErr(w, err)
		return
	}
	n, copyErr := io.Copy(cw, io.LimitReader(newDiskGuard(r.Body, root), allowed+1))
	if e := cw.Close(); copyErr == nil {
		copyErr = e
	}
	if e := f.Sync(); copyErr == nil {
		copyErr = e
	}
	if e := f.Close(); copyErr == nil {
		copyErr = e
	}
	if copyErr != nil || n != r.ContentLength {
		os.Remove(part)
		if errors.Is(copyErr, errDiskFull) {
			jerr(w, 507, "The laptop's disk is nearly full")
		} else {
			jerr(w, 400, "upload interrupted")
		}
		return
	}
	q.mu.Lock()
	locked = true
	if s.storedBytes(q, root) > u.QuotaBytes {
		os.Remove(part)
		jerr(w, 413, quotaMessage(r))
		return
	}
	m.Offset += n
	m.Updated = time.Now().Unix()
	if err = writeUploadMeta(dir, m); err != nil {
		os.Remove(part)
		jerr(w, 500, "can't save progress")
		return
	}
	jsonOut(w, 200, map[string]interface{}{"offset": m.Offset, "size": m.Size})
}

func (s *Server) uploadSessionFinish(w http.ResponseWriter, r *http.Request, u config.User) {
	if r.Method != http.MethodPost {
		jerr(w, 405, "POST only")
		return
	}
	q := s.quotaOf(u.Name)
	q.mu.Lock()
	locked := true
	defer func() {
		if locked {
			q.mu.Unlock()
		}
	}()
	root, dir, m, err := s.sessionFor(u, r.URL.Query().Get("id"))
	if err != nil {
		jerr(w, 404, "upload session not found or expired")
		return
	}
	if _, busy := activeUploadSessions.LoadOrStore(dir, true); busy {
		jerr(w, 409, "upload session busy")
		return
	}
	defer activeUploadSessions.Delete(dir)
	if m.Updated < time.Now().Add(-uploadSessionTTL).Unix() {
		os.RemoveAll(dir)
		jerr(w, 404, "upload session expired")
		return
	}
	if m.Offset != m.Size {
		jsonOut(w, 409, map[string]interface{}{"error": "upload incomplete", "offset": m.Offset})
		return
	}
	if s.storedBytes(q, root) > u.QuotaBytes {
		jerr(w, 413, quotaMessage(r))
		return
	}
	atomic.AddInt32(&s.activeWrites, 1)
	defer atomic.AddInt32(&s.activeWrites, -1)
	if s.isMoving() {
		jerr(w, 503, storageMovingMsg)
		return
	}
	tmp, err := os.CreateTemp(dir, ".upload-*.part")
	if err != nil {
		jerr(w, 500, "can't save file")
		return
	}
	done := s.trackTemp(tmp.Name())
	defer func() { done(); os.Remove(tmp.Name()) }()
	q.mu.Unlock()
	locked = false
	cw, err := s.newContentWriter(tmp)
	if err != nil {
		_ = tmp.Close()
		contentErr(w, err)
		return
	}
	var n int64
	var copyErr error
	for offset := int64(0); offset < m.Size; {
		part := uploadPart(dir, offset)
		rs, fi, closePart, e := s.openContent(part)
		if e != nil {
			copyErr = e
			break
		}
		// An interrupted upload may have a shorter committed chunk.
		// Check its plaintext length rather than assuming a fixed chunk size.
		amount := s.plainSize(part, fi)
		if amount <= 0 || amount > uploadChunkSize || amount > m.Size-offset {
			closePart()
			copyErr = errors.New("invalid chunk size")
			break
		}
		k, e := io.Copy(cw, io.LimitReader(newDiskGuard(rs, root), amount+1))
		closePart()
		if e != nil || k != amount {
			copyErr = errors.New("incomplete chunk")
			if e != nil {
				copyErr = e
			}
			break
		}
		n += k
		offset += k
	}
	if e := cw.Close(); copyErr == nil {
		copyErr = e
	}
	if e := tmp.Sync(); copyErr == nil {
		copyErr = e
	}
	if e := tmp.Close(); copyErr == nil {
		copyErr = e
	}
	if copyErr != nil || n != m.Size {
		if errors.Is(copyErr, errDiskFull) {
			jerr(w, 507, "The laptop's disk is nearly full")
		} else {
			jerr(w, 500, "can't assemble upload")
		}
		return
	}
	q.mu.Lock()
	locked = true
	if s.storedBytes(q, root) > u.QuotaBytes {
		jerr(w, 413, quotaMessage(r))
		return
	}
	_, folder, err := s.resolve(u, m.Path)
	if err != nil {
		jerr(w, 400, "bad destination")
		return
	}
	if m.Backup {
		if err = mkdirChain(root, folder); err != nil {
			jerr(w, 400, "bad destination")
			return
		}
	}
	if fi, e := os.Stat(folder); e != nil || !fi.IsDir() {
		jerr(w, 400, "bad destination")
		return
	}
	dest := filepath.Join(folder, m.Name)
	if reserved(root, dest) {
		jerr(w, 400, reservedNameMsg)
		return
	}
	if fi, e := os.Lstat(dest); e == nil && fi.IsDir() {
		jerr(w, 409, "A folder with that name exists")
		return
	}
	if m.Backup {
		if found, ok := s.backupPresent(dest, m.Size, m.MTime); ok {
			os.RemoveAll(dir)
			s.invalidate(u.Name)
			jsonOut(w, 200, map[string]interface{}{"ok": true, "skipped": true, "saved": filepath.Base(found)})
			return
		}
		if _, e := os.Lstat(dest); e == nil {
			dest = uniqueName(dest)
		}
	}
	// The session's declared size is already reserved by storedBytes. Under q.mu,
	// replacing its reservation with the final file cannot consume extra allowance.
	undo := s.saveVersion(root, dest)
	if err = os.Rename(tmp.Name(), dest); err != nil {
		undo()
		jerr(w, 500, "can't save file")
		return
	}
	_ = os.Chmod(dest, 0644)
	setPhotoDate(dest, m.MTime)
	_ = os.RemoveAll(dir)
	s.invalidate(u.Name)
	jsonOut(w, 200, map[string]interface{}{"ok": true, "saved": filepath.Base(dest)})
}

func (s *Server) uploadSessionCancel(w http.ResponseWriter, r *http.Request, u config.User) {
	if r.Method != http.MethodPost {
		jerr(w, 405, "POST only")
		return
	}
	q := s.quotaOf(u.Name)
	q.mu.Lock()
	defer q.mu.Unlock()
	_, dir, _, err := s.sessionFor(u, r.URL.Query().Get("id"))
	if err != nil {
		jerr(w, 404, "upload session not found")
		return
	}
	if _, busy := activeUploadSessions.Load(dir); busy {
		jerr(w, 409, "upload session busy")
		return
	}
	if err = os.RemoveAll(dir); err != nil {
		jerr(w, 500, "can't cancel upload")
		return
	}
	s.invalidate(u.Name)
	jsonOut(w, 200, map[string]bool{"ok": true})
}
