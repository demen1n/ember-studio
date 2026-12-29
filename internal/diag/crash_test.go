package diag

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// crashDirEnv makes TestCatchCrashes, run again as a child, crash.
const crashDirEnv = "EMBER_TEST_CRASH_DIR"

func TestCatchCrashes(t *testing.T) {
	if dir := os.Getenv(crashDirEnv); dir != "" {
		_, err := CatchCrashes(dir, slog.New(slog.DiscardHandler))
		require.NoError(t, err)
		done := make(chan struct{})
		go func() { panic("fatal in a goroutine") }()
		<-done
	}

	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestCatchCrashes$") //nolint:gosec // this test binary
	cmd.Env = append(os.Environ(), crashDirEnv+"="+dir)
	require.Error(t, cmd.Run(), "the child must crash")

	data, err := os.ReadFile(filepath.Join(dir, CrashFile)) //nolint:gosec // test temp dir
	require.NoError(t, err)
	assert.Contains(t, string(data), "fatal in a goroutine")
	assert.Contains(t, string(data), "crash_test.go")

	var buf bytes.Buffer
	log := slog.New(slog.NewTextHandler(&buf, nil))
	at, err := keepCrash(filepath.Join(dir, CrashFile), log)
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now(), at, time.Minute)
	assert.Contains(t, buf.String(), "the previous run crashed")
	assert.NotContains(t, buf.String(), "fatal in a goroutine", "the text may hold data")
	assert.NoFileExists(t, filepath.Join(dir, CrashFile))

	buf.Reset()
	at, err = keepCrash(filepath.Join(dir, CrashFile), log)
	require.NoError(t, err)
	assert.Zero(t, at)
	assert.Empty(t, buf.String(), "a crash is noted once")
}

func TestKeepCrashDropsOld(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	write := func(name string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600))
	}
	for i := range maxCrashes + 2 {
		write(fmt.Sprintf("crash-2020010%d-000000.log", i+1))
	}
	write(CrashFile)
	_, err := keepCrash(filepath.Join(dir, CrashFile), slog.New(slog.DiscardHandler))
	require.NoError(t, err)

	left, err := filepath.Glob(filepath.Join(dir, "crash-*.log"))
	require.NoError(t, err)
	assert.Len(t, left, maxCrashes)
	assert.NoFileExists(t, filepath.Join(dir, "crash-20200103-000000.log"))
	assert.FileExists(t, filepath.Join(dir, "crash-20200104-000000.log"))
}

func TestRecover(t *testing.T) {
	t.Parallel()

	explode := func() (err error) {
		defer Recover(&err)
		panic("secret value")
	}
	err := explode()
	var pe *PanicError
	require.ErrorAs(t, err, &pe)
	assert.Equal(t, "string", pe.Kind)
	assert.Contains(t, pe.Stack, "TestRecover")
	assert.NotContains(t, err.Error()+pe.Stack, "secret value")

	fine := func() (err error) {
		defer Recover(&err)
		return nil
	}
	assert.NoError(t, fine())
}
