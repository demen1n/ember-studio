//go:build integration

package api

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/importer"
	"github.com/demen1n/ember-studio/internal/script"
)

// cutEnd runs work, which adds one row, with the connection cut at every
// point of the exchange. Whatever work says must agree with the rows
// that are there: only an unknown outcome may go either way.
func cutEnd(t *testing.T, proxy *fbtest.CutProxy, rows func() int64, work func(n int) (saved, unknown bool)) {
	t.Helper()
	proxy.WaitQuiet(t)
	proxy.Cut()
	rows()             // on a new connection, as before every cut below
	proxy.WaitQuiet(t) // the cut makes a metadata load start again
	before := proxy.Sent.Load()
	saved, _ := work(0)
	require.True(t, saved)
	size := proxy.Sent.Load() - before
	require.Positive(t, size)
	require.Less(t, size, int64(5000), "something else used the connection: thousands of cuts would follow")

	kept := 0 // rows there although the outcome was unknown
	n := 0
	for cut := int64(1); cut < size; cut += 8 {
		n++
		was := rows()
		proxy.CutAfter(cut)
		saved, unknown := work(n)
		proxy.Cut() // also cancels a cut that was not reached
		added := rows() - was
		if unknown {
			kept += int(added)
			continue
		}
		require.Equal(t, saved, added == 1, "cut after %d of %d: saved %v, rows added %d", cut, size, saved, added)
	}
	assert.Positive(t, kept, "no cut fell on the answer to the COMMIT: the test proves nothing")
}

// rowsOf counts the rows of T and leaves no transaction behind to be cut.
func rowsOf(t *testing.T, app testApp, connID string) func() int64 {
	return func() int64 {
		t.Helper()
		res, err := app.Execute(connID, "count/1", "select count(*) from t", nil)
		require.NoError(t, err)
		require.Nil(t, res.Error)
		_, err = app.Rollback(connID, "count")
		require.NoError(t, err)
		n, ok := res.Result.Rows[0][0].(int64)
		require.True(t, ok)
		return n
	}
}

func TestScriptCommitUnknown(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		app := newTestApp(t)
		ui := &recordUI{}
		app.ui = ui
		conn, proxy := connectProxied(t, app, srv)
		execCommit(t, app, conn.ID, "create table t (id int)")
		require.NoError(t, app.RefreshMetadata(conn.ID)) // no loads on the way

		cutEnd(t, proxy, rowsOf(t, app, conn.ID), func(int) (saved, unknown bool) {
			_, last, done := runScript(t, app, ui, conn.ID, "insert into t values (1);", script.Options{})
			assert.Equal(t, done.Unknown == 1, last[0].Status == string(script.Unknown))
			return done.OK == 1, done.Unknown == 1
		})
	})
}

func TestImportCommitUnknown(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		app := newTestApp(t)
		ui := &recordUI{}
		app.ui = ui
		conn, proxy := connectProxied(t, app, srv)
		execCommit(t, app, conn.ID, "create table t (id int)")
		require.NoError(t, app.RefreshMetadata(conn.ID)) // no loads on the way
		path := filepath.Join(t.TempDir(), "t.csv")
		require.NoError(t, os.WriteFile(path, []byte("id\n1\n"), 0o600))
		file := importer.FileOptions{Path: path, Format: importer.FormatCSV, Encoding: importer.EncodingAuto, Delimiter: ";", Header: true, HeaderRow: 1}
		job := importer.Job{Table: "T", Map: []importer.FieldMap{{Field: "ID", Source: importer.FromColumn}}}

		cutEnd(t, proxy, rowsOf(t, app, conn.ID), func(n int) (saved, unknown bool) {
			done := runImport(t, app, ui, conn.ID, fmt.Sprintf("r%d", n), file, job)
			if done.Unknown {
				assert.Equal(t, 1, done.UnknownRows)
				assert.Zero(t, done.Committed)
			}
			return done.Committed == 1, done.Unknown
		})
	})
}

func TestCompileCommitUnknown(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		app := newTestApp(t)
		conn, proxy := connectProxied(t, app, srv)
		sess, err := app.session(conn.ID)
		require.NoError(t, err)
		att, err := sess.conn.Attach(t.Context())
		require.NoError(t, err)
		_, err = runCompile(t.Context(), att, []string{"create procedure p as begin end"}, func(context.Context, *sql.Tx) { proxy.CutAfter(1) })
		_ = att.Close()
		assert.True(t, commitUnknown(err), "%v", err)
		require.NoError(t, app.RefreshMetadata(conn.ID))
		_, err = app.OpenRoutine(conn.ID, "procedure", "P")
		require.NoError(t, err, "it is there")
	})
}
