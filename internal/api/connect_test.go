package api

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCancelConnect stops a connect to a server that takes the connection and
// never answers.
func TestCancelConnect(t *testing.T) {
	t.Parallel()
	var lc net.ListenConfig
	l, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
	accepted := make(chan net.Conn, 8)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			accepted <- c
		}
	}()

	app := newTestApp(t)
	app.Startup(context.Background())
	addr, ok := l.Addr().(*net.TCPAddr)
	require.True(t, ok)
	p, err := app.SaveProfile(ProfileInput{
		Profile:  Profile{Name: "silent", Host: "127.0.0.1", Port: addr.Port, Database: "x", User: "U"},
		Password: "p",
	})
	require.NoError(t, err)

	app.CancelConnect(p.ID) // nothing to stop yet
	done := make(chan error, 1)
	go func() {
		_, err := app.Connect(p.ID, "")
		done <- err
	}()
	select {
	case c := <-accepted:
		defer func() { _ = c.Close() }()
	case <-time.After(5 * time.Second):
		t.Fatal("no connection came")
	}
	app.CancelConnect(p.ID)
	select {
	case err := <-done:
		require.ErrorIs(t, err, errConnectCanceled)
	case <-time.After(5 * time.Second):
		t.Fatal("the connect goes on")
	}
	assert.Empty(t, app.Connections())
	assert.Empty(t, app.running)
}
