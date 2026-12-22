//go:build integration

package api

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

// has tells whether an event with this data came.
func (u *recordUI) has(event string, data any) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	for i, e := range u.events {
		if e == event && slices.Contains(u.data[i], data) {
			return true
		}
	}
	return false
}

// TestKeepAliveSession: a loss is noticed without a call of the user, the
// frontend hears of the lost changes, and the connection comes back.
func TestKeepAliveSession(t *testing.T) {
	t.Parallel()
	p, proxy := fbtest.Through(t, fbtest.CreateDB(t.Context(), t, fbtest.Servers(t)[0], "UTF8"))
	app := newTestApp(t)
	ui := &recordUI{}
	app.ui, app.beat, app.retry = ui, 50*time.Millisecond, 50*time.Millisecond
	saved, err := app.SaveProfile(ProfileInput{
		Profile: Profile{Name: "stand", Host: p.Host, Port: p.Port, Database: p.Database, User: p.User, Charset: "UTF8"}, Password: p.Password,
	})
	require.NoError(t, err)
	conn, err := app.Connect(saved.ID, "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Disconnect(conn.ID) })
	came := func(event string, data any) {
		t.Helper()
		require.Eventually(t, func() bool { return ui.has(event, data) }, 15*time.Second, 10*time.Millisecond, "%s %v", event, data)
	}
	run := func(doc, sql string) {
		t.Helper()
		res, err := app.Execute(conn.ID, doc, sql, nil)
		require.NoError(t, err)
		require.Nil(t, res.Error)
	}

	run("changed/1", "create table t (id int)")
	run("read/1", "select 1 from rdb$database")
	time.Sleep(10 * app.beat)
	assert.Empty(t, ui.seen(), "beats alone change nothing")

	proxy.Refuse.Store(true)
	proxy.Cut()
	came(EventTxLost, TxLost{ConnID: conn.ID, DocID: "changed", Dirty: true})
	came(EventTxLost, TxLost{ConnID: conn.ID, DocID: "read"})
	came(EventConnState, ConnState{ConnID: conn.ID})
	proxy.Refuse.Store(false)
	came(EventConnState, ConnState{ConnID: conn.ID, Online: true})
	run("read/1", "select 1 from rdb$database")
	assert.Len(t, ui.seen(), 4, "each once")
}
