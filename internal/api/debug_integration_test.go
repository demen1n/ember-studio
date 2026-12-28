//go:build integration

package api

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/stepper"
)

func TestDebug(t *testing.T) {
	t.Parallel()
	everywhere(t, "UTF8", func(t *testing.T, app testApp, conn Connection) {
		for _, sql := range []string{
			"create table log_t (id integer)",
			`create procedure p_run (id integer, k integer = 5, d date = current_date) returns (n integer, y integer) as
begin
  insert into log_t values (:id);
  n = id + k;
  y = extract(year from d);
  suspend;
end`,
			"create procedure p_spin as declare i bigint = 0; begin while (i < 100000000000) do i = i + 1; end",
		} {
			res, err := app.Execute(conn.ID, "ddl/1", sql, nil)
			require.NoError(t, err)
			require.Nil(t, res.Error, sql)
			_, err = app.Commit(conn.ID, "ddl/1")
			require.NoError(t, err)
		}
		logged := func() int {
			res, err := app.Execute(conn.ID, "q/1", "select * from log_t", nil)
			require.NoError(t, err)
			_, err = app.Rollback(conn.ID, "q/1")
			require.NoError(t, err)
			return len(res.Result.Rows)
		}

		p, err := app.DebugOpen(conn.ID, DebugTarget{Kind: "procedure", Name: "P_RUN"})
		require.NoError(t, err)
		require.Len(t, p.Params, 2, "the date is left to the server")
		assert.Equal(t, []string{"N", "Y"}, p.Outputs)

		params := map[string]*string{"ID": ptr("2"), "K": ptr("3")}
		_, err = app.DebugStart(conn.ID, "d1", DebugTarget{Kind: "procedure", Name: "P_RUN"}, map[string]*string{"ID": ptr("two"), "K": nil})
		require.ErrorContains(t, err, "conversion error")
		started, err := app.DebugStart(conn.ID, "d1", DebugTarget{Kind: "procedure", Name: "P_RUN"}, params)
		require.NoError(t, err)
		assert.Equal(t, started.Program.Lines[0], started.State.Frames[0].At.Start.Line)
		require.ErrorIs(t, app.DebugEnd(conn.ID, "d1", true), stepper.ErrNotDone)
		st, err := app.DebugRun(conn.ID, "d1", stepper.Command{Mode: stepper.Continue})
		require.NoError(t, err)
		assert.Equal(t, stepper.Finished, st.Status, st.Error)
		assert.Equal(t, [][]any{{int64(5), int64(time.Now().Year())}}, st.Rows)
		assert.Zero(t, logged(), "nothing is committed by itself")

		// A new start rolls the old one back; a commit keeps the work.
		_, err = app.DebugStart(conn.ID, "d1", DebugTarget{Kind: "procedure", Name: "P_RUN"}, params)
		require.NoError(t, err)
		_, err = app.DebugRun(conn.ID, "d1", stepper.Command{Mode: stepper.Continue})
		require.NoError(t, err)
		require.NoError(t, app.DebugEnd(conn.ID, "d1", true))
		assert.Equal(t, 1, logged())
		_, err = app.DebugRun(conn.ID, "d1", stepper.Command{Mode: stepper.Step})
		require.ErrorIs(t, err, errNoDebug)
		require.NoError(t, app.DebugEnd(conn.ID, "d1", false))

		// A block of the editor, with a :name of two parameters.
		block := DebugTarget{Block: "execute block (a integer = :id, b bigint = :id, c integer = ?) returns (n integer) as\nbegin\n  n = a + b + c;\n  suspend;\nend"}
		p, err = app.DebugOpen(conn.ID, block)
		require.NoError(t, err)
		assert.Equal(t, []ParamHint{{Param: "ID", Name: "A", Type: "integer"}, {Param: "1", Name: "C", Type: "integer"}}, p.Params)
		_, err = app.DebugStart(conn.ID, "d3", block, map[string]*string{"ID": ptr("2"), "1": ptr("3")})
		require.NoError(t, err)
		st, err = app.DebugRun(conn.ID, "d3", stepper.Command{Mode: stepper.Continue})
		require.NoError(t, err)
		assert.Equal(t, [][]any{{int64(7)}}, st.Rows)
		_, err = app.DebugOpen(conn.ID, DebugTarget{Block: "create procedure p as begin end"})
		require.ErrorIs(t, err, errDebugOnlyBlock)

		// Into a package and its private function.
		for _, sql := range []string{
			"create package pk as begin function pub(a integer = 4) returns integer; end",
			"create package body pk as begin function priv(a integer) returns integer as begin return a * 2; end function pub(a integer) returns integer as\nbegin\n  return priv(a) + 1;\nend end",
		} {
			res, err := app.Execute(conn.ID, "ddl/1", sql, nil)
			require.NoError(t, err)
			require.Nil(t, res.Error, sql)
			_, err = app.Commit(conn.ID, "ddl/1")
			require.NoError(t, err)
		}
		into := stepper.Command{Mode: stepper.Into}
		_, err = app.DebugStart(conn.ID, "d4", DebugTarget{Block: "execute block returns (n integer) as begin n = pk.pub(); end"}, nil)
		require.NoError(t, err)
		_, err = app.DebugRun(conn.ID, "d4", into)
		require.NoError(t, err)
		st, err = app.DebugRun(conn.ID, "d4", into)
		require.NoError(t, err)
		require.Len(t, st.Frames, 3, st.Note)
		assert.Equal(t, "PK.PRIV", st.Frames[0].Name)
		assert.Equal(t, int64(4), st.Frames[0].Vars[0].Value)
		unit, err := app.DebugUnit(conn.ID, "d4", st.Frames[0].Unit)
		require.NoError(t, err)
		assert.Contains(t, unit.Source, "return priv(a) + 1")
		assert.Contains(t, unit.Lines, st.Frames[1].At.Start.Line)

		// A routine of the package from the start.
		pub := DebugTarget{Kind: "function", Package: "PK", Name: "PUB"}
		p, err = app.DebugOpen(conn.ID, pub)
		require.NoError(t, err)
		assert.Equal(t, []string{"RETURN"}, p.Outputs)
		require.Len(t, p.Params, 1)
		assert.Equal(t, "4", *p.Params[0].Value)
		_, err = app.DebugStart(conn.ID, "d5", pub, map[string]*string{"A": ptr("5")})
		require.NoError(t, err)
		st, err = app.DebugRun(conn.ID, "d5", stepper.Command{Mode: stepper.Continue})
		require.NoError(t, err)
		assert.Equal(t, stepper.Finished, st.Status, st.Error)
		assert.Equal(t, [][]any{{int64(11)}}, st.Rows)
		_, err = app.DebugOpen(conn.ID, DebugTarget{Kind: "function", Package: "PK", Name: "NOSUCH"})
		require.ErrorContains(t, err, "NOSUCH")

		// Disconnecting ends one that runs.
		_, err = app.DebugStart(conn.ID, "d2", DebugTarget{Kind: "procedure", Name: "P_SPIN"}, nil)
		require.NoError(t, err)
		done := make(chan error, 1)
		go func() {
			_, err := app.DebugRun(conn.ID, "d2", stepper.Command{Mode: stepper.Continue})
			done <- err
		}()
		time.Sleep(200 * time.Millisecond)
		require.NoError(t, app.Disconnect(conn.ID))
		select {
		case <-done: //nolint:errcheck // it only has to end
		case <-time.After(10 * time.Second):
			require.Fail(t, "the debugger still runs")
		}
	})
}
