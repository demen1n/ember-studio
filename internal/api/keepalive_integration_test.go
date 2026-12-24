//go:build integration

package api

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/config"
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

// TestEndIdleTx: with the setting on, only a transaction without changes
// ends; with it off, none does.
func TestEndIdleTx(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		for _, on := range []bool{false, true} {
			t.Run(strconv.FormatBool(on), func(t *testing.T) {
				t.Parallel()
				p := fbtest.CreateDB(t.Context(), t, srv, "UTF8")
				app := newTestApp(t)
				ui := &recordUI{}
				app.ui, app.beat, app.endIdle = ui, 50*time.Millisecond, 300*time.Millisecond
				require.NoError(t, app.SaveSettings(config.Settings{EndIdleTx: on}))
				saved, err := app.SaveProfile(ProfileInput{
					Profile: Profile{Name: "stand", Host: p.Host, Port: p.Port, Database: p.Database, User: p.User, Charset: "UTF8"}, Password: p.Password,
				})
				require.NoError(t, err)
				conn, err := app.Connect(saved.ID, "")
				require.NoError(t, err)
				t.Cleanup(func() { _ = app.Disconnect(conn.ID) })
				for doc, sql := range map[string]string{"changed/1": "create table t (id int)", "read/1": "select 1 from rdb$database"} {
					res, err := app.Execute(conn.ID, doc, sql, nil)
					require.NoError(t, err)
					require.Nil(t, res.Error)
				}

				idle := TxIdle{ConnID: conn.ID, DocID: "read"}
				if on {
					require.Eventually(t, func() bool { return ui.has(EventTxIdle, idle) }, 10*time.Second, 10*time.Millisecond)
				}
				time.Sleep(3 * app.endIdle)
				sess, err := app.session(conn.ID)
				require.NoError(t, err)
				read, _ := sess.doc("read")
				changed, _ := sess.doc("changed")
				assert.Equal(t, !on, read.State().Active)
				assert.True(t, changed.State().Active, "changes are never dropped")
				assert.Equal(t, on, len(ui.seen()) == 1)
			})
		}
	})
}

// TestKeepAliveSession: a loss is noticed without a call of the user, the
// frontend hears of the lost changes, and the connection comes back.
func TestKeepAliveSession(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		p, proxy := fbtest.Through(t, fbtest.CreateDB(t.Context(), t, srv, "UTF8"))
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
	})
}

// TestTxChanged: the window learns that reading rows changed data.
func TestTxChanged(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{}
	app.ui = ui
	run := func(sql string) {
		t.Helper()
		res, err := app.Execute(conn.ID, "ed/1", sql, nil)
		require.NoError(t, err)
		require.Nil(t, res.Error)
	}
	run("create table chg (id int)")
	run("create procedure ins returns (n int) as begin insert into chg values (1); n = 1; suspend; end")
	_, err := app.Commit(conn.ID, "ed")
	require.NoError(t, err)

	changed := TxChanged{ConnID: conn.ID, DocID: "ed"}
	run("select * from chg")
	assert.False(t, ui.has(EventTxChanged, changed))
	run("select * from ins")
	assert.True(t, ui.has(EventTxChanged, changed))
}
