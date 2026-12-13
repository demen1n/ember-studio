// Package diag writes the application log to a rotating file and times
// operations for finding faults and slowness.
//
// The log must not hold passwords or data from a database: callers log
// identifiers, sizes, codes and fingerprints, never values or SQL text.
package diag

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// Log file limits: five files of 10 MB.
const (
	logMaxSize  = 10 << 20
	logMaxFiles = 5
)

// LogFile is the name of the current log file in the log directory.
const LogFile = "ember-studio.log"

// Open returns a logger writing to dir/ember-studio.log and to stderr (seen in
// wails dev), and the file to close on exit. The level comes from the
// EMBER_LOG environment variable: debug (the default while the
// application is young), info, warn or error.
func Open(dir string) (*slog.Logger, io.Closer, error) {
	f, err := OpenRotating(filepath.Join(dir, LogFile), logMaxSize, logMaxFiles)
	if err != nil {
		return nil, nil, err
	}
	h := slog.NewTextHandler(io.MultiWriter(f, os.Stderr), &slog.HandlerOptions{Level: levelFromEnv()})
	return slog.New(h), f, nil
}

func levelFromEnv() slog.Level {
	var l slog.Level
	if err := l.UnmarshalText([]byte(strings.TrimSpace(os.Getenv("EMBER_LOG")))); err != nil {
		return slog.LevelDebug
	}
	return l
}
