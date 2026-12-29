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

const duplicateEntryLimit = 100_000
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

// scanDuplicateProgress reads only the user's active tree. It never mutates files.
// When ctx runs out of time it returns the groups confirmed so far together with
// context.DeadlineExceeded. A cancelled scan returns nothing.
func (s *Server) scanDuplicateProgress(ctx context.Context, root string, progress *atomic.Int64, entryLimit int) ([]duplicateGroup, bool, error) {
	bySize := map[int64][]duplicateCandidate{}
	err := walkDuplicateEntries(ctx, root, entryLimit, func(rel string, d fs.DirEntry) error {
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
	entryLimited := errors.Is(err, errDuplicateScanLimit)
	timedOut := errors.Is(err, context.DeadlineExceeded)
	if err != nil && !entryLimited && !timedOut {
		return nil, false, err
	}

	sizes := make([]int64, 0, len(bySize))
	for size, candidates := range bySize {
		if len(candidates) >= 2 {
			sizes = append(sizes, size)
		}
	}
	sort.Slice(sizes, func(i, j int) bool { return sizes[i] > sizes[j] })
	groups := []duplicateGroup{}
	buf := make([]byte, 64*1024)
	for _, size := range sizes {
		candidates := bySize[size]
		matches := map[[sha256.Size]byte][]duplicateFile{}
		seen := map[[2]uint64]bool{}
		for _, c := range candidates {
			if err := ctx.Err(); errors.Is(err, context.DeadlineExceeded) {
				timedOut = true
				break
			} else if err != nil {
				return nil, false, err
			}
			if key, ok := fileKey(c.info); ok {
				// Names that point at the same inode do not account for separate copies.
				if seen[key] {
					continue
				}
				seen[key] = true
			}
			sum, err := s.hashDuplicate(ctx, root, c, size, buf)
			if errors.Is(err, context.DeadlineExceeded) {
				timedOut = true
				break
			}
			if err != nil {
				return nil, false, err
			}
			matches[sum] = append(matches[sum], duplicateFile{c.rel, c.info.ModTime().Unix(), c.info})
		}
		start := len(groups)
		for sum, files := range matches {
			if len(files) > 1 {
				sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
				groups = append(groups, duplicateGroup{size, files, sum})
			}
		}
		sameSize := groups[start:]
		sort.Slice(sameSize, func(i, j int) bool {
			return sameSize[i].Files[0].Path < sameSize[j].Files[0].Path
		})
		var resultLimited bool
		groups, resultLimited = capDuplicateGroups(groups)
		if timedOut {
			break
		}
		if resultLimited {
			return groups, true, nil
		}
	}
	if err := ctx.Err(); errors.Is(err, context.DeadlineExceeded) || timedOut {
		return groups, true, context.DeadlineExceeded
	} else if err != nil {
		return nil, false, err
	}
	return groups, entryLimited, nil
}

// Results are already ordered largest first. Never expose a group without a
// separate keeper, even when the file budget falls in the middle of a group.
func capDuplicateGroups(groups []duplicateGroup) ([]duplicateGroup, bool) {
	remaining := duplicateResultLimit
	for i, group := range groups {
		if len(group.Files) > remaining {
			if remaining >= 2 {
				groups[i].Files = group.Files[:remaining:remaining]
				i++
			}
			return groups[:i], true
		}
		remaining -= len(group.Files)
	}
	return groups, false
}

// Open one directory at a time and read entries in small batches. Neither a
// deep tree nor a single huge directory requires opening or loading it all.
func walkDuplicateEntries(ctx context.Context, root string, entryLimit int, visit func(string, fs.DirEntry) error) error {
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
					if entries > entryLimit {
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
