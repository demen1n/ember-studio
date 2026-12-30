//go:build integration

package api

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/search"
)

// TestSchemaMeasure prints how long the work with a large schema takes
// (#235): 3000 tables with 20 columns, an index and a trigger each, and 3000
// procedures. It needs a test server, see test-int in the Makefile:
//
//	EMBER_MEASURE=1 go test -tags integration -v -timeout 30m -run TestSchemaMeasure ./internal/api
func TestSchemaMeasure(t *testing.T) { //nolint:paralleltest // it measures time and memory
	if os.Getenv("EMBER_MEASURE") == "" {
		t.Skip("EMBER_MEASURE is not set")
	}
	const n = 3000
	ctx := t.Context()
	db := fbtest.CreateDB(ctx, t, fbtest.Servers(t)[0], "UTF8")

	app := newTestApp(t)
	ui := &recordUI{}
	app.ui = ui
	saved, err := app.SaveProfile(ProfileInput{
		Profile:  Profile{Name: "big", Host: db.Host, Port: db.Port, Database: db.Database, User: db.User, Charset: "UTF8"},
		Password: db.Password,
	})
	require.NoError(t, err)
	conn, err := app.Connect(saved.ID, "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Disconnect(conn.ID) })

	exec := func(sqls ...string) {
		for _, sql := range sqls {
			res, err := app.Execute(conn.ID, "fill", sql, nil)
			require.NoError(t, err)
			require.Nil(t, res.Error, sql)
		}
	}
	commit := func() {
		_, err := app.Commit(conn.ID, "fill")
		require.NoError(t, err)
	}
	columns := strings.Builder{}
	for i := range 19 {
		fmt.Fprintf(&columns, ", FIELD_%02d VARCHAR(%d)", i, 10+i)
	}
	body := strings.Repeat("  R = :A + 1; /* a line of the body */\n", 60)
	start := time.Now()
	for i := range n {
		exec(fmt.Sprintf("CREATE TABLE TABLE_%04d (ID INTEGER NOT NULL PRIMARY KEY%s)", i, columns.String()))
	}
	commit()
	for i := range n {
		exec(
			fmt.Sprintf("CREATE INDEX IX_%04d ON TABLE_%04d (FIELD_01)", i, i),
			fmt.Sprintf("CREATE TRIGGER TR_%04d FOR TABLE_%04d BEFORE INSERT AS BEGIN NEW.FIELD_01 = 'x'; END", i, i),
			fmt.Sprintf("CREATE PROCEDURE PROC_%04d (A INTEGER) RETURNS (R INTEGER) AS BEGIN\n%sEND", i, body),
		)
	}
	commit()
	t.Logf("made in %v", time.Since(start))
	require.NoError(t, app.RefreshMetadata(conn.ID))
	require.NoError(t, app.Disconnect(conn.ID))

	conn, err = app.Connect(saved.ID, "")
	require.NoError(t, err)
	timed := func(name string, f func() error) {
		start := time.Now()
		require.NoError(t, f())
		t.Logf("  %-34s %v", name, time.Since(start))
	}
	var tree Explorer
	explorer := func() (err error) { tree, err = app.Explorer(conn.ID); return err }
	timed("tree, first (loads metadata)", explorer)
	timed("tree again", explorer)
	data, err := json.Marshal(tree)
	require.NoError(t, err)
	t.Logf("  the tree goes to the window as %d KB", len(data)>>10)

	complete := func(text string) func() error {
		return func() error { _, err := app.Complete(conn.ID, text, len(text), ""); return err }
	}
	lines := strings.Repeat("select t.id, t.field_01 from table_0001 t where t.id = 1;\n", 5000)
	timed("completion, first", complete("select * from tab"))
	timed("completion, tables", complete("select * from tab"))
	timed("completion, tables, 5000 lines", complete(lines+"select * from tab"))
	timed("completion, columns, 5000 lines", complete(lines+"select * from table_0002 a where a."))
	timed("names of objects, 5000 lines", func() error { _, err := app.ObjectNames(conn.ID, lines); return err })
	timed("open a table", func() error { _, err := app.OpenTable(conn.ID, "TABLE_1500"); return err })
	timed("open a procedure", func() error { _, err := app.OpenRoutine(conn.ID, "procedure", "PROC_1500"); return err })
	timed("search in all texts", func() error {
		_, err := app.SearchMetadata("s", []string{conn.ID}, search.Options{Text: "no such text"})
		return err
	})
	timed("refresh", func() error { return app.RefreshMetadata(conn.ID) })
	exec("CREATE TABLE LATER (ID INTEGER)")
	timed("commit of DDL", func() error { _, err := app.Commit(conn.ID, "fill"); return err })
	timed("open the new table", func() error { _, err := app.OpenTable(conn.ID, "LATER"); return err })
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	t.Logf("  memory kept: %d MB", m.HeapAlloc>>20)
}
