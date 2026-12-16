//go:build integration

package api

import (
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/complete"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

// TestNobodyWaitsForMetadata works through a network so slow that a load of
// the metadata takes seconds.
func TestNobodyWaitsForMetadata(t *testing.T) {
	t.Parallel()

	srv := fbtest.Servers(t)[0]
	p := fbtest.CreateDB(t.Context(), t, srv, "UTF8")
	proxy := fbtest.NewSlowProxy(t, srv.Addr, 25*time.Millisecond)
	host, port, err := net.SplitHostPort(proxy.Addr)
	require.NoError(t, err)
	portNum, err := strconv.Atoi(port)
	require.NoError(t, err)

	app := newTestApp(t)
	ui := &recordUI{}
	app.ui = ui
	saved, err := app.SaveProfile(ProfileInput{
		Profile:  Profile{Name: "slow", Host: host, Port: portNum, Database: p.Database, User: p.User, Charset: "UTF8"},
		Password: p.Password,
	})
	require.NoError(t, err)
	conn, err := app.Connect(saved.ID, "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Disconnect(conn.ID) })

	// The metadata are not there: keywords and built-in functions at once.
	c, err := app.Complete(conn.ID, "sel", 3, "")
	require.NoError(t, err)
	assert.True(t, c.Loading)
	assert.Contains(t, c.Items, complete.Item{Label: "select", Kind: complete.KindKeyword, Insert: "select"})
	c, err = app.Complete(conn.ID, "select upp", 10, "")
	require.NoError(t, err)
	require.NotEmpty(t, c.Items)
	assert.Equal(t, complete.KindBuiltin, c.Items[0].Kind)

	start := time.Now()
	_, err = app.Explorer(conn.ID)
	require.NoError(t, err)
	load := time.Since(start)
	c, err = app.Complete(conn.ID, "sel", 3, "")
	require.NoError(t, err)
	assert.False(t, c.Loading)

	// DDL returns before the reload, completion goes on with what it has.
	res, err := app.Execute(conn.ID, "d1", "create table later (id int)", nil)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	_, err = app.Commit(conn.ID, "d1")
	require.NoError(t, err)
	assert.Empty(t, ui.seen(), "the reload is still running")
	const query = "select * from later"
	c, err = app.Complete(conn.ID, query, len(query), "")
	require.NoError(t, err)
	assert.False(t, c.Loading)
	assert.Empty(t, c.Items)

	// Opening the table waits for the reload and finds it.
	_, err = app.OpenTable(conn.ID, "LATER")
	require.NoError(t, err)
	ui.waitMetaChanged(t)
	c, err = app.Complete(conn.ID, query, len(query), "")
	require.NoError(t, err)
	assert.NotEmpty(t, c.Items)
	t.Logf("metadata load: %s", load.Round(time.Millisecond))
}
