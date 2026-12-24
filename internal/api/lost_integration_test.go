//go:build integration

package api

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/search"
)

// connectProxied connects through a proxy that can cut connections.
func connectProxied(t *testing.T, app testApp, srv fbtest.Server) (Connection, *fbtest.CutProxy) {
	t.Helper()
	p, proxy := fbtest.Through(t, fbtest.CreateDB(t.Context(), t, srv, "UTF8"))
	saved, err := app.SaveProfile(ProfileInput{
		Profile: Profile{Name: "stand", Host: p.Host, Port: p.Port, Database: p.Database, User: p.User, Charset: "UTF8"}, Password: p.Password,
	})
	require.NoError(t, err)
	conn, err := app.Connect(saved.ID, "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Disconnect(conn.ID) })
	return conn, proxy
}

// TestReadsSurviveLoss: whatever only reads does so again when the
// connection breaks on the way, at any point of the exchange.
func TestReadsSurviveLoss(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		app := newTestApp(t)
		conn, proxy := connectProxied(t, app, srv)
		proxy.Reset.Store(true)
		execCommit(t, app, conn.ID, "create table t (id int, name varchar(20))")
		execCommit(t, app, conn.ID, "create view v as select id, name from t")
		execCommit(t, app, conn.ID, "create procedure p as declare n int; begin select max(id) from t into n; end")
		require.NoError(t, app.RefreshMetadata(conn.ID))

		reads := map[string]func() error{
			"dependencies": func() error {
				d, err := app.Dependencies(conn.ID, "table", "T")
				if err == nil {
					assert.Len(t, d.UsedBy, 2)
				}
				return err
			},
			"grants":  func() error { _, err := app.Grants(conn.ID, "table", "T"); return err },
			"ddl":     func() error { _, err := app.ObjectDDL(conn.ID, "view", "V"); return err },
			"check":   func() error { _, err := app.CheckRoutine(conn.ID, "procedure", "P", ""); return err },
			"monitor": func() error { _, err := app.Monitor(conn.ID); return err },
			"refresh": func() error { return app.RefreshMetadata(conn.ID) },
			"search": func() error {
				rs, err := app.SearchMetadata("s1", []string{conn.ID}, search.Options{Text: "max(id)"})
				if err == nil {
					assert.Len(t, rs, 1, "nothing is found twice")
				}
				return err
			},
		}
		for name, read := range reads {
			for _, after := range []int64{1, 40, 100, 200, 400, 800, 1600} {
				proxy.CutAfter(after)
				require.NoError(t, read(), "%s, cut after %d bytes", name, after)
			}
		}

		proxy.Refuse.Store(true)
		proxy.Cut()
		_, err := app.Dependencies(conn.ID, "table", "T")
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "127.0.0.1", "no addresses on the screen")
	})
}

// TestStaleSchemaReloaded: a reload that did not reach the server is made up
// for when the connection is back.
func TestStaleSchemaReloaded(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		app := newTestApp(t)
		ui := &recordUI{}
		app.ui, app.beat, app.retry = ui, 50*time.Millisecond, 50*time.Millisecond
		conn, proxy := connectProxied(t, app, srv)
		_, err := app.Explorer(conn.ID)
		require.NoError(t, err)

		proxy.Refuse.Store(true)
		proxy.Cut()
		require.Error(t, app.RefreshMetadata(conn.ID))
		assert.False(t, ui.has(EventMetaChanged, conn.ID))
		proxy.Refuse.Store(false)
		require.Eventually(t, func() bool { return ui.has(EventMetaChanged, conn.ID) }, 15*time.Second, 10*time.Millisecond)
	})
}
