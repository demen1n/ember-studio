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

		p, err := app.DebugOpen(conn.ID, "P_RUN")
		require.NoError(t, err)
		require.Len(t, p.Params, 2, "the date is left to the server")
		assert.Equal(t, []string{"N", "Y"}, p.Outputs)

		params := map[string]*string{"ID": ptr("2"), "K": ptr("3")}
		_, err = app.DebugStart(conn.ID, "d1", "P_RUN", map[string]*string{"ID": ptr("two"), "K": nil})
		require.ErrorContains(t, err, "conversion error")
		started, err := app.DebugStart(conn.ID, "d1", "P_RUN", params)
		require.NoError(t, err)
		assert.Equal(t, started.Program.Lines[0], started.State.At.Start.Line)
		require.ErrorIs(t, app.DebugEnd(conn.ID, "d1", true), stepper.ErrNotDone)
		st, err := app.DebugRun(conn.ID, "d1", stepper.Command{Mode: stepper.Continue})
		require.NoError(t, err)
		assert.Equal(t, stepper.Finished, st.Status, st.Error)
		assert.Equal(t, [][]any{{int64(5), int64(time.Now().Year())}}, st.Rows)
		assert.Zero(t, logged(), "nothing is committed by itself")

		// A new start rolls the old one back; a commit keeps the work.
		_, err = app.DebugStart(conn.ID, "d1", "P_RUN", params)
		require.NoError(t, err)
		_, err = app.DebugRun(conn.ID, "d1", stepper.Command{Mode: stepper.Continue})
		require.NoError(t, err)
		require.NoError(t, app.DebugEnd(conn.ID, "d1", true))
		assert.Equal(t, 1, logged())
		_, err = app.DebugRun(conn.ID, "d1", stepper.Command{Mode: stepper.Step})
		require.ErrorIs(t, err, errNoDebug)
		require.NoError(t, app.DebugEnd(conn.ID, "d1", false))

		// Disconnecting ends one that runs.
		_, err = app.DebugStart(conn.ID, "d2", "P_SPIN", nil)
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
