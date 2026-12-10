//go:build integration

package api

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/fbstudio/internal/fb/fbtest"
)

// recordUI remembers events and answers dialogs with a fixed path.
type recordUI struct {
	mu     sync.Mutex
	events []string
	path   string
}

func (u *recordUI) Emit(event string, _ ...any) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.events = append(u.events, event)
}

func (u *recordUI) SaveFile(string, string, string) (string, error) { return u.path, nil }

func (u *recordUI) seen() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]string(nil), u.events...)
}

func connectStand(t *testing.T) (testApp, Connection) {
	t.Helper()
	srv := fbtest.Servers(t)[0]
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	p := fbtest.CreateDB(ctx, t, srv, "UTF8")

	app := newTestApp(t)
	saved, err := app.SaveProfile(ProfileInput{
		Profile:  Profile{Name: "stand", Host: p.Host, Port: p.Port, Database: p.Database, User: p.User},
		Password: p.Password,
	})
	require.NoError(t, err)
	conn, err := app.Connect(saved.ID, "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Disconnect(conn.ID) })
	return app, conn
}

func TestEditorFlow(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{path: filepath.Join(t.TempDir(), "out.csv")}
	app.ui = ui

	// DDL, then commit: metadata reloads and the frontend hears about it.
	res, err := app.Execute(conn.ID, "d1", "create table t (id int, name varchar(10))", nil)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	assert.True(t, res.Result.Tx.Dirty)
	tx, err := app.Commit(conn.ID, "d1")
	require.NoError(t, err)
	assert.False(t, tx.Active)
	assert.Equal(t, []string{EventMetaChanged}, ui.seen())
	tree, err := app.Explorer(conn.ID)
	require.NoError(t, err)
	var tables []ExplorerItem
	for _, g := range tree.Groups {
		if g.Kind == "table" {
			tables = g.Items
		}
	}
	assert.Contains(t, tables, ExplorerItem{Name: "T"})

	// Named parameter and NULL.
	id := "7"
	res, err = app.Execute(conn.ID, "d1", "insert into t values (:id, :name)", map[string]*string{"ID": &id, "NAME": nil})
	require.NoError(t, err)
	require.Nil(t, res.Error)
	assert.Equal(t, int64(1), res.Result.Affected)

	// Another tab has its own transaction and does not see the insert.
	res, err = app.Execute(conn.ID, "d2", "select count(*) from t", nil)
	require.NoError(t, err)
	assert.Equal(t, int64(0), res.Result.Rows[0][0])

	// Error with position in the statement.
	stmt := "select 'я'\n  , nam from t"
	res, err = app.Execute(conn.ID, "d1", stmt, nil)
	require.NoError(t, err)
	require.NotNil(t, res.Error)
	assert.Equal(t, int32(-206), res.Error.SQLCode)
	assert.Equal(t, "nam from t", string([]rune(stmt)[res.Error.Offset:]))
	assert.True(t, res.Result.Tx.Dirty, "the failed statement keeps the transaction")

	// Export of the uncommitted row, from the tab's own transaction.
	out, err := app.Export(conn.ID, "d1", "select * from t", nil, "csv")
	require.NoError(t, err)
	assert.Equal(t, int64(1), out.Rows)
	data, err := os.ReadFile(ui.path)
	require.NoError(t, err)
	assert.Equal(t, "\uFEFFID;NAME\r\n7;\r\n", string(data))

	// Closing with rollback drops the insert.
	require.NoError(t, app.CloseDoc(conn.ID, "d1", false))
	res, err = app.Execute(conn.ID, "d1", "select count(*) from t", nil)
	require.NoError(t, err)
	assert.Equal(t, int64(0), res.Result.Rows[0][0])

	hist, err := app.History(conn.ProfileID, "insert")
	require.NoError(t, err)
	require.Len(t, hist, 1)
	assert.True(t, strings.HasPrefix(hist[0].SQL, "insert into t"))
}

func TestEditorPaging(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)

	res, err := app.Execute(conn.ID, "d", `execute block returns (n int) as begin n = 0; while (n < 1000) do begin n = n + 1; suspend; end end`, nil)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	assert.Len(t, res.Result.Rows, pageSize)
	assert.True(t, res.Result.More)

	page, err := app.Fetch(conn.ID, "d", 100000)
	require.NoError(t, err)
	assert.Len(t, page.Rows, 800)
	assert.False(t, page.More)
}

func TestEditorPlan(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)

	p, err := app.Plan(conn.ID, "d", "select * from rdb$relations where rdb$relation_name = 'X'", false)
	require.NoError(t, err)
	require.Nil(t, p.Error)
	assert.Contains(t, p.Plan, "RDB$INDEX_0")

	p, err = app.Plan(conn.ID, "d", "select 'я',\n nosuch from rdb$database", false)
	require.NoError(t, err)
	require.NotNil(t, p.Error)
	assert.Equal(t, 13, p.Error.Offset)
}
