package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// appDir is the application folder in the user config directory.
const appDir = "ember-studio"

// legacyAppDir is the folder used before the rename to Ember Studio.
const legacyAppDir = "fbstudio"

// MigrateLegacyDir moves the pre-rename application folder (profiles, history,
// drafts, logs) to its current place. It does nothing when the current folder
// already exists or there is no old one; moved reports whether it moved it.
func MigrateLegacyDir() (moved bool, err error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return false, fmt.Errorf("user config dir: %w", err)
	}
	return migrateDir(dir)
}

func migrateDir(base string) (bool, error) {
	from, to := filepath.Join(base, legacyAppDir), filepath.Join(base, appDir)
	if _, err := os.Stat(to); !errors.Is(err, fs.ErrNotExist) {
		return false, nil //nolint:nilerr // an unreadable target is left to Open to report
	}
	if _, err := os.Stat(from); err != nil {
		return false, nil //nolint:nilerr // no old folder, nothing to move
	}
	if err := os.Rename(from, to); err != nil {
		return false, fmt.Errorf("move config dir: %w", err)
	}
	return true, nil
}
