//go:build integration

package api

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

// recordUI remembers events and answers dialogs with a fixed path.
type recordUI struct {
	mu     sync.Mutex
	events []string
	data   [][]any
	path   string
	clip   string
}

func (u *recordUI) Emit(event string, data ...any) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.events = append(u.events, event)
	u.data = append(u.data, data)
}

func (u *recordUI) SaveFile(string, string, string) (string, error) { return u.path, nil }

func (u *recordUI) OpenFile(string, string) (string, error) { return u.path, nil }

func (u *recordUI) OpenDir(string) error { return nil }

func (u *recordUI) RejectCall(string, string) {}

func (u *recordUI) Quit() {}

func (u *recordUI) Raise() {}

func (*recordUI) OpenURL(string) {}

func (u *recordUI) PickDir(string) (string, error) { return u.path, nil }

func (u *recordUI) ClipboardText() (string, error) { return u.clip, nil }

func (u *recordUI) seen() []string {
	u.mu.Lock()
	defer u.mu.Unlock()
	return append([]string(nil), u.events...)
}

// waitMetaChanged waits for the end of a reload in the background.
func (u *recordUI) waitMetaChanged(t *testing.T) {
	t.Helper()
	require.Eventually(t, func() bool { return slices.Contains(u.seen(), EventMetaChanged) }, 10*time.Second, 5*time.Millisecond)
}

func connectStand(t *testing.T) (testApp, Connection) {
	t.Helper()
	return connectCharset(t, "UTF8")
}

// connectCharset connects to a new database of a character set, with the
// connection in the same character set.
func connectCharset(t *testing.T, charset string) (testApp, Connection) {
	t.Helper()
	return connectServer(t, fbtest.Servers(t)[0], charset)
}

// everywhere runs a test on a new database of every server of the stand.
func everywhere(t *testing.T, charset string, test func(t *testing.T, app testApp, conn Connection)) {
	t.Helper()
	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name+"/"+charset, func(t *testing.T) {
			t.Parallel()
			app, conn := connectServer(t, srv, charset)
			test(t, app, conn)
		})
	}
}

func connectServer(t *testing.T, srv fbtest.Server, charset string) (testApp, Connection) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	p := fbtest.CreateDB(ctx, t, srv, charset)

	app := newTestApp(t)
	saved, err := app.SaveProfile(ProfileInput{
		Profile: Profile{
			Name: "stand", Host: p.Host, Port: p.Port, Database: p.Database, User: p.User, Charset: charset,
		},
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
	tree, err := app.Explorer(conn.ID)
	require.NoError(t, err)
	var tables []ExplorerItem
	for _, g := range tree.Groups {
		if g.Kind == "table" {
			tables = g.Items
		}
	}
	assert.Contains(t, tables, ExplorerItem{Name: "T"}, "the tree waits for the reload")
	ui.waitMetaChanged(t)
	assert.Equal(t, []string{EventMetaChanged}, ui.seen())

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
	out, err := app.Export(conn.ID, "d1", "select * from t", nil, ExportOptions{Format: "csv"})
	require.NoError(t, err)
	assert.Equal(t, int64(1), out.Rows)
	assert.True(t, out.Tx.Dirty)
	data, err := os.ReadFile(ui.path)
	require.NoError(t, err)
	assert.Equal(t, "\uFEFFID;NAME\r\n7;\r\n", string(data))

	// Closing with rollback drops the insert.
	require.NoError(t, app.CloseDoc(conn.ID, "d1", false))
	res, err = app.Execute(conn.ID, "d1", "select count(*) from t", nil)
	require.NoError(t, err)
	assert.Equal(t, int64(0), res.Result.Rows[0][0])

	// Query tabs of one editor share its transaction; closing a tab keeps it.
	res, err = app.Execute(conn.ID, "e/a", "insert into t values (1, 'a')", nil)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	res, err = app.Execute(conn.ID, "e/b", "select count(*) from t", nil)
	require.NoError(t, err)
	assert.Equal(t, int64(1), res.Result.Rows[0][0])
	require.NoError(t, app.CloseDoc(conn.ID, "e/a", false))
	res, err = app.Execute(conn.ID, "e/b", "select count(*) from t", nil)
	require.NoError(t, err)
	assert.Equal(t, int64(1), res.Result.Rows[0][0])
	assert.True(t, res.Result.Tx.Dirty)
	require.NoError(t, app.CloseDoc(conn.ID, "e", false))
	res, err = app.Execute(conn.ID, "e/b", "select count(*) from t", nil)
	require.NoError(t, err)
	assert.Equal(t, int64(0), res.Result.Rows[0][0])

	hist, err := app.History(conn.ProfileID, HistoryFilter{Text: "insert"}, 100)
	require.NoError(t, err)
	require.Len(t, hist.Items, 2)
	assert.True(t, strings.HasPrefix(hist.Items[1].Entry.SQL, "insert into t values (:id"))

	// A password does not get there, whether the server takes the statement or not.
	for _, sql := range []string{"create user hist_u password 'S3cretPw'", "create user hist_u password 'S3cretPw' oops"} {
		_, err = app.Execute(conn.ID, "u", sql, nil)
		require.NoError(t, err)
	}
	_, err = app.Rollback(conn.ID, "u")
	require.NoError(t, err)
	hist, err = app.History(conn.ProfileID, HistoryFilter{Text: "hist_u"}, 100)
	require.NoError(t, err)
	require.Len(t, hist.Items, 2)
	for _, it := range hist.Items {
		e := it.Entry
		assert.Contains(t, e.SQL, "password '***'")
		assert.NotContains(t, e.SQL+e.Error, "S3cretPw")
	}
	require.NoError(t, app.ClearHistory(conn.ProfileID))
	hist, err = app.History(conn.ProfileID, HistoryFilter{Text: ""}, 100)
	require.NoError(t, err)
	assert.Empty(t, hist.Items)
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

func TestEditorCompletion(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)

	res, err := app.Execute(conn.ID, "d", `create table "Клиенты" (id int, "Имя" varchar(10))`, nil)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	_, err = app.Commit(conn.ID, "d")
	require.NoError(t, err)

	_, err = app.Explorer(conn.ID) // completion does not wait for the reload, this does
	require.NoError(t, err)

	// Offsets are UTF-16: the Cyrillic text before the cursor counts by characters.
	text := `select 'ё', k. from "Клиенты" k`
	cursor := len([]rune("select 'ё', k."))
	c, err := app.Complete(conn.ID, text, cursor, ".")
	require.NoError(t, err)
	assert.Equal(t, cursor, c.From)
	names := make([]string, 0, len(c.Items))
	for _, it := range c.Items {
		names = append(names, it.Label)
	}
	assert.Equal(t, []string{"id", `"Имя"`}, names, "lower case like the statement; quoted names as they are")

	marks, err := app.ObjectNames(conn.ID, text)
	require.NoError(t, err)
	from := len([]rune("select 'ё', k. from "))
	assert.Equal(t, []int{from, from + len([]rune(`"Клиенты"`))}, marks.Objects)
	assert.Empty(t, marks.Domains)

	h, err := app.Hover(conn.ID, text, len([]rune(`select 'ё', k. from "Клие`)))
	require.NoError(t, err)
	assert.Contains(t, h, "таблица **Клиенты**")

	d, err := app.Definition(conn.ID, text, len([]rune("select 'ё', k")))
	require.NoError(t, err)
	require.NotNil(t, d)
	assert.Equal(t, "Клиенты", d.Name)

	// A table created later shows up once its DDL is committed.
	res, err = app.Execute(conn.ID, "d", "create table later_t (x int)", nil)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	_, err = app.Commit(conn.ID, "d")
	require.NoError(t, err)
	_, err = app.Explorer(conn.ID)
	require.NoError(t, err)
	c, err = app.Complete(conn.ID, "select * from later", len("select * from later"), "")
	require.NoError(t, err)
	require.NotEmpty(t, c.Items)
	assert.Equal(t, "later_t", c.Items[0].Label)
}

// Preparing a statement checks it and must not run it.
func TestPlanRunsNothing(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)

	res, err := app.Execute(conn.ID, "d", "create table t (id int)", nil)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	_, err = app.Commit(conn.ID, "d")
	require.NoError(t, err)

	for _, sql := range []string{"insert into t values (1)", "insert into t values (:id)", "create table t2 (id int)", "drop table t"} {
		p, err := app.Plan(conn.ID, "d", sql, false)
		require.NoError(t, err)
		require.Nil(t, p.Error, sql)
		assert.False(t, p.Tx.Dirty, sql)
	}
	_, err = app.Commit(conn.ID, "d")
	require.NoError(t, err)

	assert.EqualValues(t, 0, countRows(t, app, conn.ID, "t"))
	res, err = app.Execute(conn.ID, "d", "select 1 from t2", nil)
	require.NoError(t, err)
	assert.NotNil(t, res.Error, "t2 was not created")
}
