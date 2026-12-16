package diag

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
)

// CrashFile is the file in the log directory where the Go runtime writes
// what ended the process: a panic nobody recovered or a fatal error. The
// runtime writes the panic text as it is, with any data it quotes.
const CrashFile = "crash.log"

// maxCrashes is how many files of earlier crashes are kept.
const maxCrashes = 5

// CatchCrashes sends the output of a fatal crash to dir/crash.log. What a
// previous run left there moves to crash-<time>.log and is noted in log.
func CatchCrashes(dir string, log *slog.Logger) error {
	path := filepath.Join(dir, CrashFile)
	if err := keepCrash(path, log); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600) //nolint:gosec // our own log directory
	if err != nil {
		return fmt.Errorf("open crash file: %w", err)
	}
	defer func() { _ = f.Close() }() // the runtime keeps a duplicate
	if err := debug.SetCrashOutput(f, debug.CrashOptions{}); err != nil {
		return fmt.Errorf("set crash output: %w", err)
	}
	return nil
}

// keepCrash renames a crash file with something in it and drops old ones.
func keepCrash(path string, log *slog.Logger) error {
	st, err := os.Stat(path) //nolint:gosec // our own log directory
	if errors.Is(err, fs.ErrNotExist) || (err == nil && st.Size() == 0) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("stat crash file: %w", err)
	}
	name := "crash-" + st.ModTime().Format("20060102-150405") + ".log"
	log.Error("the previous run crashed", "file", name, "at", st.ModTime(), "size", st.Size())
	if err := os.Rename(path, filepath.Join(filepath.Dir(path), name)); err != nil { //nolint:gosec // our own log directory
		return fmt.Errorf("keep crash file: %w", err)
	}
	old, err := filepath.Glob(filepath.Join(filepath.Dir(path), "crash-*.log"))
	if err != nil {
		return fmt.Errorf("list crash files: %w", err)
	}
	slices.Sort(old) // the names sort by time
	for _, f := range old[:max(len(old)-maxCrashes, 0)] {
		_ = os.Remove(f) //nolint:gosec // our own log directory; tried again after the next crash
	}
	return nil
}
