package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// lockFile is held by the running copy of the program.
const lockFile = "instance.lock"

// lockRetry is how often a busy lock is tried again.
const lockRetry = 100 * time.Millisecond

// ErrInUse is returned when another copy of the program uses the data.
var ErrInUse = errors.New("the data are used by another copy of the program")

// Lock marks the local data as used by this process. The system drops it when
// the process ends, however that happens.
type Lock struct{ f *os.File }

// LockData locks the data in base, waiting up to wait for another copy that
// is about to close. Wails has a lock of its own, but takes it only when the
// window is made: a restore comes before that.
func LockData(base string, wait time.Duration) (*Lock, error) {
	if err := os.MkdirAll(base, 0o700); err != nil {
		return nil, fmt.Errorf("create dir: %w", err)
	}
	f, err := os.OpenFile(filepath.Join(base, lockFile), os.O_CREATE|os.O_RDWR, 0o600) //nolint:gosec // our own file
	if err != nil {
		return nil, fmt.Errorf("open lock: %w", err)
	}
	for end := time.Now().Add(wait); ; time.Sleep(lockRetry) {
		err = tryLock(f)
		if err == nil {
			return &Lock{f: f}, nil
		}
		if !errors.Is(err, ErrInUse) || !time.Now().Before(end) {
			_ = f.Close()
			return nil, fmt.Errorf("lock data: %w", err)
		}
	}
}

// Close lets another copy use the data.
func (l *Lock) Close() error {
	if l == nil {
		return nil
	}
	return l.f.Close()
}
