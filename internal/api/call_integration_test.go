//go:build integration

package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The call of a procedure runs as it is, with the defaults of the dialog,
// and leaves its transaction open.
func TestProcedureCallRuns(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", func(t *testing.T, app testApp, conn Connection) {
		exec := func(doc, sql string, params map[string]*string) ExecResult {
			t.Helper()
			res, err := app.Execute(conn.ID, doc, sql, params)
			require.NoError(t, err)
			require.Nil(t, res.Error, sql)
			return res
		}
		for _, sql := range []string{
			"create domain d_id as integer",
			"create table log_t (id integer)",
			"commit",
			`create procedure p_rows (id d_id not null = -5, "my note" varchar(10) = 'it''s',
				d date = current_date /* today */, n numeric(9, 2) = 1.50, f boolean = true, e integer = null)
			returns (oid integer, note varchar(10), od date, onum numeric(9, 2), ofl boolean, oe integer) as
			begin oid = id; note = "my note"; od = d; onum = n; ofl = f; oe = e; suspend; end`,
			"create procedure p_run (id integer) as begin insert into log_t values (:id); end",
		} {
			if sql == "commit" {
				_, err := app.Commit(conn.ID, "ddl/1")
				require.NoError(t, err)
				continue
			}
			exec("ddl/1", sql, nil)
		}
		_, err := app.Commit(conn.ID, "ddl/1")
		require.NoError(t, err)

		c, err := app.ProcedureCall(conn.ID, "P_ROWS")
		require.NoError(t, err)
		t.Log(c.SQL)
		assert.True(t, c.Asks)
		hints, err := app.ParamHints(conn.ID, c.SQL)
		require.NoError(t, err)
		params := map[string]*string{}
		for _, h := range hints {
			assert.True(t, h.HasValue, h.Param)
			params[h.Param] = h.Value
		}
		assert.Len(t, params, 5, "the date is in the call")
		rows := exec("run/1", c.SQL, params).Result.Rows
		require.Len(t, rows, 1)
		want := exec("run/1", "select * from p_rows", nil).Result.Rows
		assert.Equal(t, want, rows, "the same as with every default left to the server")

		c, err = app.ProcedureCall(conn.ID, "P_RUN")
		require.NoError(t, err)
		res := exec("run/1", c.SQL, map[string]*string{"ID": ptr("7")})
		assert.True(t, res.Result.Tx.Active, "nothing is committed by itself")
		assert.Len(t, exec("run/1", "select * from log_t", nil).Result.Rows, 1)
		_, err = app.Rollback(conn.ID, "run/1")
		require.NoError(t, err)
		assert.Empty(t, exec("run/1", "select * from log_t", nil).Result.Rows)

		_, err = app.ProcedureCall(conn.ID, "NOPE")
		require.Error(t, err)
	})
}
