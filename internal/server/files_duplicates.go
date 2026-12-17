package server

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"

	"github.com/Saransh-Jainbu/nestnas/internal/fsx"
)

const duplicateEntryLimit = 50000
const duplicateResultLimit = 256

var errDuplicateScanLimit = errors.New("too many files and folders to scan")
var errDuplicateFileChanged = errors.New("files changed during the scan; scan again")

type duplicateFile struct {
	Path     string `json:"path"`
	Modified int64  `json:"modified"`
	info     os.FileInfo
}

type duplicateGroup struct {
	Size  int64           `json:"size"`
	Files []duplicateFile `json:"files"`
	sum   [sha256.Size]byte
}

type duplicateCandidate struct {
	rel  string
	info os.FileInfo
}

// scanDuplicates reads only the user's active tree. It never mutates files.
func (s *Server) scanDuplicates(ctx context.Context, root string) ([]duplicateGroup, error) {
	return s.scanDuplicateProgress(ctx, root, nil)
}

func (s *Server) scanDuplicateProgress(ctx context.Context, root string, progress *atomic.Int64) ([]duplicateGroup, error) {
	bySize := map[int64][]duplicateCandidate{}
	err := walkDuplicateEntries(ctx, root, func(rel string, d fs.DirEntry) error {
		if progress != nil {
			progress.Add(1)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		abs, err := fsx.Resolve(root, rel)
		if err != nil {
			return err
		}
		fi, err := os.Lstat(abs)
		if err != nil {
			return err
		}
		if !fi.Mode().IsRegular() {
			return nil
		}
		size := s.plainSize(abs, fi)
		// Moving empty files cannot free content space.
		if size > 0 && size < math.MaxInt64 {
			bySize[size] = append(bySize[size], duplicateCandidate{rel, fi})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	groups := []duplicateGroup{}
	results := 0
	buf := make([]byte, 64*1024)
	for size, candidates := range bySize {
		if len(candidates) < 2 {
			continue
		}
		matches := map[[sha256.Size]byte][]duplicateFile{}
		seen := map[[2]uint64]bool{}
		for _, c := range candidates {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			if key, ok := fileKey(c.info); ok {
				// Names that point at the same inode do not account for separate copies.
				if seen[key] {
					continue
				}
				seen[key] = true
			}
			sum, err := s.hashDuplicate(ctx, root, c, size, buf)
			if err != nil {
				return nil, err
			}
			matches[sum] = append(matches[sum], duplicateFile{c.rel, c.info.ModTime().Unix(), c.info})
		}
		for sum, files := range matches {
			if len(files) > 1 {
				sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
				results += len(files)
				if results > duplicateResultLimit {
					return nil, errDuplicateScanLimit
				}
				groups = append(groups, duplicateGroup{size, files, sum})
			}
		}
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Size != groups[j].Size {
			return groups[i].Size > groups[j].Size
		}
		return groups[i].Files[0].Path < groups[j].Files[0].Path
	})
	return groups, ctx.Err()
}

// Open one directory at a time and read entries in small batches. Neither a
// deep tree nor a single huge directory requires opening or loading it all.
func walkDuplicateEntries(ctx context.Context, root string, visit func(string, fs.DirEntry) error) error {
	jail, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer func() { _ = jail.Close() }()
	dirs := []string{"."}
	entries := 0
	for len(dirs) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		last := len(dirs) - 1
		rel := dirs[last]
		dirs = dirs[:last]
		d, err := jail.Open(rel)
		if err != nil {
			return err
		}
		err = func() error {
			defer func() { _ = d.Close() }()
			for {
				if err := ctx.Err(); err != nil {
					return err
				}
				batch, readErr := d.ReadDir(128)
				for _, entry := range batch {
					entries++
					if entries > duplicateEntryLimit {
						return errDuplicateScanLimit
					}
					name := entry.Name()
					if !fsx.ValidName(name) || len(childPath(rel, name)) > 1024 || internalName(name) || (strings.HasPrefix(name, ".") && strings.HasSuffix(name, ".part")) {
						continue
					}
					if entry.Type()&os.ModeSymlink != 0 {
						continue
					}
					child := childPath(rel, name)
					if entry.IsDir() {
						dirs = append(dirs, child)
					} else if err := visit("/"+filepath.ToSlash(child), entry); err != nil {
						return err
					}
				}
				if readErr == io.EOF {
					return nil
				}
				if readErr != nil {
					return readErr
				}
			}
		}()
		if err != nil {
			return err
		}
	}
	return nil
}

func childPath(dir, name string) string { return filepath.Join(dir, name) }

func matchesDuplicate(want, fi os.FileInfo) bool {
	return fi.Mode().IsRegular() && os.SameFile(want, fi) && fi.Size() == want.Size() && fi.ModTime().Equal(want.ModTime())
}

func (s *Server) hashDuplicate(ctx context.Context, root string, c duplicateCandidate, size int64, buf []byte) ([sha256.Size]byte, error) {
	var sum [sha256.Size]byte
	abs, err := fsx.Resolve(root, c.rel)
	if err != nil {
		return sum, err
	}
	current := func(fi os.FileInfo) bool {
		return matchesDuplicate(c.info, fi)
	}
	fi, err := os.Lstat(abs)
	if err != nil || !current(fi) {
		return sum, errDuplicateFileChanged
	}
	r, fi, closeFile, err := s.openContent(abs)
	if err != nil {
		return sum, err
	}
	defer closeFile()
	if !current(fi) {
		return sum, errDuplicateFileChanged
	}
	h := sha256.New()
	n, err := io.CopyBuffer(h, io.LimitReader(duplicateReader{ctx, r}, size+1), buf)
	if err != nil {
		return sum, err
	}
	fi, err = os.Lstat(abs)
	if n != size || err != nil || !current(fi) {
		return sum, errDuplicateFileChanged
	}
	copy(sum[:], h.Sum(nil))
	return sum, nil
}

type duplicateReader struct {
	ctx context.Context
	r   io.Reader
}

func (r duplicateReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}
