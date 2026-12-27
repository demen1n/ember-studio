//go:build integration

package api

import (
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

const endless = `execute block as declare n bigint = 0; begin while (n < 100000000000) do n = n + 1; end`

// start runs a statement in an editor and returns when the server has it.
func start(t *testing.T, app testApp, connID, docID, sql string) <-chan ExecResult {
	t.Helper()
	done := make(chan ExecResult, 1)
	go func() {
		res, _ := app.Execute(connID, docID, sql, nil)
		done <- res
	}()
	select {
	case res := <-done:
		require.Fail(t, "the statement ended", "%+v", res.Error)
	case <-time.After(time.Second):
	}
	return done
}

// lockWait makes an editor of a second connection wait for a row lock that
// d1 of the first one holds.
func lockWait(t *testing.T, app testApp, conn Connection) (Connection, <-chan ExecResult) {
	t.Helper()
	execCommit(t, app, conn.ID, "create table t (id int)")
	execCommit(t, app, conn.ID, "insert into t values (1)")
	second, err := app.Connect(conn.ProfileID, "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Disconnect(second.ID) })

	res, err := app.Execute(conn.ID, "d1", "update t set id = 2", nil)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	return second, start(t, app, second.ID, "w", "update t set id = 3")
}

func ended(t *testing.T, done <-chan ExecResult) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		require.Fail(t, "the statement still runs")
	}
}

func TestDisconnectStopsStatement(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", func(t *testing.T, app testApp, conn Connection) {
		done := start(t, app, conn.ID, "d1", endless)
		began := time.Now()
		require.NoError(t, app.Disconnect(conn.ID))
		assert.Less(t, time.Since(began), stopWait, "the server stops it on a cancel")
		ended(t, done)
	})
}

func TestDisconnectInLockWait(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", func(t *testing.T, app testApp, conn Connection) {
		second, done := lockWait(t, app, conn)
		began := time.Now()
		require.NoError(t, app.Disconnect(second.ID))
		assert.Less(t, time.Since(began), stopWait+2*time.Second)
		ended(t, done)

		// The other connection goes on, and the update of the closed one is gone.
		_, err := app.Commit(conn.ID, "d1")
		require.NoError(t, err)
		assert.Equal(t, [][]any{{int64(2)}}, selectAll(t, app, conn.ID, "d2", "select id from t"))
	})
}

func TestReconnectWhileRunning(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	second, done := lockWait(t, app, conn)
	began := time.Now()
	_, err := app.Reconnect(second.ID, "")
	require.NoError(t, err)
	assert.Less(t, time.Since(began), stopWait+3*time.Second)
	ended(t, done)
	assert.Equal(t, [][]any{{int64(1)}}, selectAll(t, app, second.ID, "w", "select id from t"))
}

func TestAbortDoc(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", func(t *testing.T, app testApp, conn Connection) {
		done := start(t, app, conn.ID, "d9", endless)
		require.NoError(t, app.AbortDoc(conn.ID, "d9"))
		ended(t, done)

		// The editor starts anew.
		assert.Equal(t, [][]any{{int64(1)}}, selectAll(t, app, conn.ID, "d9", "select 1 from rdb$database"))
	})
}

// TestSilentServer: nothing stops a statement when the server does not answer
// the cancel. The editor stays, a disconnect drops the socket.
func TestSilentServer(t *testing.T) {
	t.Parallel()
	srv := fbtest.Servers(t)[0]
	p := fbtest.CreateDB(t.Context(), t, srv, "UTF8")
	proxy := fbtest.NewSlowProxy(t, srv.Addr, 0)
	host, port, err := net.SplitHostPort(proxy.Addr)
	require.NoError(t, err)
	portNum, err := strconv.Atoi(port)
	require.NoError(t, err)
	app := newTestApp(t)
	saved, err := app.SaveProfile(ProfileInput{
		Profile:  Profile{Name: "silent", Host: host, Port: portNum, Database: p.Database, User: p.User, Charset: "UTF8"},
		Password: p.Password,
	})
	require.NoError(t, err)
	conn, err := app.Connect(saved.ID, "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Disconnect(conn.ID) })

	done := start(t, app, conn.ID, "d1", endless)
	proxy.Mute.Store(true)
	began := time.Now()
	require.ErrorIs(t, app.AbortDoc(conn.ID, "d1"), errNotStopped)
	assert.Less(t, time.Since(began), stopWait+time.Second)

	began = time.Now()
	require.NoError(t, app.Disconnect(conn.ID))
	assert.Less(t, time.Since(began), stopWait+time.Second)
	ended(t, done)
}
