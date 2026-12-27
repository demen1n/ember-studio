//go:build integration

package api

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/compare"
	"github.com/demen1n/ember-studio/internal/meta"
)

// The extracted script, run on an empty database, gives the same structure
// and privileges.
func TestExtractSchema(t *testing.T) {
	t.Parallel()
	everywhere(t, "WIN1251", func(t *testing.T, app testApp, src Connection) {
		ui := &recordUI{path: filepath.Join(t.TempDir(), "s.sql")}
		app.ui = ui
		for _, sql := range []string{
			"create collation c_ci for utf8 from unicode case insensitive",
			"create table t (id int not null primary key, name varchar(10))",
			"create role r_read",
			"create procedure p returns (n int) as begin select count(*) from t into n; suspend; end",
			"commit",
			"grant select on t to r_read",
			"grant execute on procedure p to public",
			"grant r_read to user ivan with admin option",
		} {
			if sql == "commit" {
				_, err := app.Commit(src.ID, "ddl")
				require.NoError(t, err)
				continue
			}
			res, err := app.Execute(src.ID, "ddl", sql, nil)
			require.NoError(t, err)
			require.Nil(t, res.Error, sql)
		}
		_, err := app.Commit(src.ID, "ddl")
		require.NoError(t, err)

		got, err := app.ExtractSchema("e1", src.ID, ExtractOptions{Grants: true})
		require.NoError(t, err)
		require.Len(t, got.Warnings, 1)
		assert.Contains(t, got.Warnings[0], "C_CI")
		assert.Contains(t, got.Text, "-- CREATE DATABASE '...' DEFAULT CHARACTER SET WIN1251;")
		assert.Contains(t, got.Text, "GRANT R_READ TO USER IVAN WITH ADMIN OPTION;")

		all := compare.Options{Kinds: []meta.Kind{meta.KindTable, meta.KindProcedure, meta.KindRole, compare.KindGrant}}
		rep, err := app.CompareSchemas("c1", CompareSource{Script: got.Text}, src.ID, all)
		require.NoError(t, err)
		for _, it := range rep.Items {
			assert.Equal(t, compare.Same, it.Status, "%s %s", it.Kind, it.Name)
		}

		file, err := app.ExtractSchema("e2", src.ID, ExtractOptions{ToFile: true})
		require.NoError(t, err)
		assert.Equal(t, Extracted{Path: ui.path, Warnings: got.Warnings}, file)
		data, err := os.ReadFile(ui.path)
		require.NoError(t, err)
		assert.True(t, strings.HasPrefix(string(data), "-- Структура базы"))
		assert.NotContains(t, string(data), "GRANT")
	})
}

// The character set of an extracted script comes from its header, not from
// the database it is compared with.
func TestCompareExtractedCharset(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	const text = "-- CREATE DATABASE '...' DEFAULT CHARACTER SET WIN1251;\n\nCREATE TABLE T (A VARCHAR(10));\n"
	rep, err := app.CompareSchemas("c", CompareSource{Script: text}, conn.ID, compare.Options{})
	require.NoError(t, err)
	require.Len(t, rep.Items, 1)
	s, _, _, err := app.scriptSchema(t.Context(), app.conns[conn.ID], text)
	require.NoError(t, err)
	assert.Equal(t, "WIN1251", s.Charset)
}
