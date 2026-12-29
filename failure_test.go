package main

import (
	"log"
	"log/slog"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fatalEnv makes TestFatalLog, run again as a child, end with log.Fatal.
const fatalEnv = "EMBER_TEST_FATAL"

func TestFatalLog(t *testing.T) {
	if os.Getenv(fatalEnv) != "" {
		w := &fatalLog{log: slog.New(slog.DiscardHandler), fail: func() { os.Exit(42) }}
		l := log.New(w, "", 0)
		l.Print("not the end")
		log.SetOutput(w)
		log.Fatal("no window")
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestFatalLog$") //nolint:gosec // this test binary
	cmd.Env = append(os.Environ(), fatalEnv+"=1")
	var exit *exec.ExitError
	require.ErrorAs(t, cmd.Run(), &exit)
	assert.Equal(t, 42, exit.ExitCode(), "the failure is shown before the process ends")
}

func TestFatalLogGoesOn(t *testing.T) {
	t.Parallel()

	w := &fatalLog{log: slog.New(slog.DiscardHandler), fail: func() { t.Error("not a failure") }}
	log.New(w, "", 0).Print("[WebView2] Environment created successfully")
}
