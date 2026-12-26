package api

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/demen1n/ember-studio/internal/config"
)

// replaceUserFile writes a file the user chose. The old text stays until the
// new one is on the disk: a full disk or a lost network drive must not cost
// the user the file. A new file gets the mode perm, an old one keeps its own,
// and a symbolic link stays a link.
func replaceUserFile(path string, data []byte, perm fs.FileMode) error {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	st, err := os.Stat(path)
	if err != nil { // nothing to lose
		return os.WriteFile(path, data, perm) //nolint:gosec // the file the user chose
	}
	perm = st.Mode().Perm()
	if perm&0o200 == 0 { // replacing would go around the protection
		return fmt.Errorf("%s: %w", path, fs.ErrPermission)
	}
	err = config.WriteFile(path, data)
	if errors.Is(err, fs.ErrPermission) {
		// The directory takes no new files, or another program holds this
		// one: write into the file itself.
		return os.WriteFile(path, data, perm) //nolint:gosec // the file the user chose
	}
	if err != nil {
		return err
	}
	return os.Chmod(path, perm)
}
