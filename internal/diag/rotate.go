package diag

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// RotatingFile is a log file that moves to name.1.log when it outgrows
// maxSize; name.1.log moves to name.2.log and so on, keeping maxFiles in all.
// It is safe for concurrent use.
type RotatingFile struct {
	path     string // dir/name.log
	maxSize  int64
	maxFiles int

	mu   sync.Mutex
	f    *os.File
	size int64
}

// OpenRotating opens or creates path for appending.
func OpenRotating(path string, maxSize int64, maxFiles int) (*RotatingFile, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("log dir: %w", err)
	}
	r := &RotatingFile{path: path, maxSize: maxSize, maxFiles: max(maxFiles, 1)}
	if err := r.open(); err != nil {
		return nil, err
	}
	return r, nil
}

func (r *RotatingFile) open() error {
	f, err := os.OpenFile(r.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("open log: %w", err)
	}
	st, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return fmt.Errorf("stat log: %w", err)
	}
	r.f, r.size = f, st.Size()
	return nil
}

// Write appends p, rotating first if p would overflow the file. A record
// is never split between files.
func (r *RotatingFile) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.size > 0 && r.size+int64(len(p)) > r.maxSize {
		if err := r.rotate(); err != nil {
			return 0, err
		}
	}
	n, err := r.f.Write(p)
	r.size += int64(n)
	return n, err
}

// rotate shifts the old files up by one and starts a new one.
func (r *RotatingFile) rotate() error {
	if err := r.f.Close(); err != nil {
		return fmt.Errorf("close log: %w", err)
	}
	_ = os.Remove(r.numbered(r.maxFiles - 1)) // may not exist
	for i := r.maxFiles - 2; i >= 0; i-- {
		_ = os.Rename(r.numbered(i), r.numbered(i+1)) // gaps are fine
	}
	return r.open()
}

// numbered returns the path of the i-th file: 0 is the current one.
func (r *RotatingFile) numbered(i int) string {
	if i == 0 {
		return r.path
	}
	base := strings.TrimSuffix(r.path, ".log")
	return base + "." + strconv.Itoa(i) + ".log"
}

// Close closes the current file.
func (r *RotatingFile) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.f.Close()
}
