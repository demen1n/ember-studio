package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigrateDir(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		legacy    bool
		current   bool
		wantMoved bool
		wantFile  string // file expected in the current folder afterwards
	}{
		{name: "nothing", wantMoved: false},
		{name: "only legacy", legacy: true, wantMoved: true, wantFile: "old"},
		{name: "only current", current: true, wantFile: "new"},
		{name: "both kept apart", legacy: true, current: true, wantFile: "new"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			write := func(dir, content string) {
				require.NoError(t, os.MkdirAll(filepath.Join(base, dir), 0o700))
				require.NoError(t, os.WriteFile(filepath.Join(base, dir, "connections.json"), []byte(content), 0o600))
			}
			if tt.legacy {
				write(legacyAppDir, "old")
			}
			if tt.current {
				write(appDir, "new")
			}

			moved, err := migrateDir(base)
			require.NoError(t, err)
			assert.Equal(t, tt.wantMoved, moved)

			if tt.wantFile == "" {
				assert.NoDirExists(t, filepath.Join(base, appDir))
				return
			}
			data, err := os.ReadFile(filepath.Join(base, appDir, "connections.json")) //nolint:gosec // test temp dir
			require.NoError(t, err)
			assert.Equal(t, tt.wantFile, string(data))
			assert.Equal(t, tt.legacy && tt.current, dirExists(filepath.Join(base, legacyAppDir)))
		})
	}
}

func dirExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
