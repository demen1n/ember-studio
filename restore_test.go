package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/api"
	"github.com/demen1n/ember-studio/internal/config"
)

// Two copies start with a planned restore: the second leaves it alone.
func TestRestoreDataOnce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	log := slog.New(slog.DiscardHandler)
	first, err := config.LockData(dir, 0)
	require.NoError(t, err)
	plan := filepath.Join(dir, "restore.zip")
	require.NoError(t, os.WriteFile(plan, []byte("a copy"), 0o600))

	start := time.Now()
	lock, got := restoreData(dir, log)
	assert.Nil(t, lock)
	assert.Equal(t, api.Restored{}, got)
	assert.GreaterOrEqual(t, time.Since(start), closingFor, "the first one may be closing")
	assert.FileExists(t, plan)

	require.NoError(t, first.Close())
	lock, got = restoreData(dir, log)
	require.ErrorIs(t, got.Err, config.ErrBadBackup, "now the plan is taken")
	assert.NoFileExists(t, plan)
	require.NoError(t, lock.Close())
}
