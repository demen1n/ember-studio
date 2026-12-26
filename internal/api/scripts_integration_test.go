//go:build integration

package api

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/script"
)

// runScript runs a script through the API and waits for its end. It
// returns the last status of each item, the events and the end.
func runScript(t *testing.T, app testApp, ui *recordUI, connID, text string, opt script.Options) (
	ScriptPlan, []ScriptEvent, ScriptDone,
) {
	t.Helper()
	const runID = "r1"
	ui.mu.Lock()
	from := len(ui.events) // earlier runs of the test reuse the run ID
	ui.mu.Unlock()
	plan, err := app.RunScript(connID, runID, text, opt.ContinueOnError, opt.AutoDDL)
	require.NoError(t, err)

	deadline := time.Now().Add(time.Minute)
	for time.Now().Before(deadline) {
		ui.mu.Lock()
		var (
			events []ScriptEvent
			done   *ScriptDone
		)
		for i := from; i < len(ui.events); i++ {
			e := ui.events[i]
			switch p := ui.data[i][0].(type) {
			case ScriptProgress:
				if p.RunID == runID {
					events = append(events, p.Events...)
				}
			case ScriptDone:
				if e == EventScriptDone && p.RunID == runID {
					done = &p
				}
			}
		}
		ui.mu.Unlock()
		if done != nil {
			last := make([]ScriptEvent, len(plan.Items))
			for _, e := range events {
				last[e.Index] = e
			}
			return plan, last, *done
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the script did not finish")
	return ScriptPlan{}, nil, ScriptDone{}
}

func statuses(events []ScriptEvent) []string {
	out := make([]string, len(events))
	for i, e := range events {
		out[i] = e.Status
	}
	return out
}

func countRows(t *testing.T, app testApp, connID, table string) any {
	t.Helper()
	res, err := app.Execute(connID, "count", "select count(*) from "+table, nil)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	_, err = app.Rollback(connID, "count")
	require.NoError(t, err)
	return res.Result.Rows[0][0]
}

const modesScript = `create table s1 (id int);
commit;
insert into s1 values (1);
insert into nope values (1);
insert into s1 values (2);`

func TestScriptStopOnError(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{}
	app.ui = ui

	_, ev, done := runScript(t, app, ui, conn.ID, modesScript, script.Options{})
	assert.Equal(t, []string{"ok", "ok", "rolled-back", "error", "skipped"}, statuses(ev))
	assert.Equal(t, 1, done.Failed)
	require.NotNil(t, ev[3].Error)
	assert.Equal(t, strings.Index(modesScript, "nope"), ev[3].Error.Offset, "error offset in the script")
	assert.EqualValues(t, 0, countRows(t, app, conn.ID, "s1"))
	ui.waitMetaChanged(t) // committed CREATE TABLE reloads metadata
}

func TestScriptContinue(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{}
	app.ui = ui

	_, ev, done := runScript(t, app, ui, conn.ID, modesScript, script.Options{ContinueOnError: true})
	assert.Equal(t, []string{"ok", "ok", "ok", "error", "ok"}, statuses(ev))
	assert.Equal(t, 4, done.OK)
	assert.EqualValues(t, 2, countRows(t, app, conn.ID, "s1"))
}

func TestScriptSetTerm(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{}
	app.ui = ui

	text := "SET SQL DIALECT 3;\nSET TERM ^ ;\n" +
		"CREATE PROCEDURE sp1 RETURNS (x INT) AS BEGIN x = 1; SUSPEND; END^\n" +
		"SET TERM ; ^\nCOMMIT;\nSELECT x FROM sp1;"
	plan, ev, done := runScript(t, app, ui, conn.ID, text, script.Options{AutoDDL: true})
	assert.Equal(t, []string{"skipped", "ok", "ok", "ok", "ok", "ok"}, statuses(ev))
	assert.Zero(t, done.Failed)
	assert.Equal(t, 1, plan.Summary.Statements-1, "one DDL statement")

	x, err := app.Explorer(conn.ID)
	require.NoError(t, err)
	var procs []string
	for _, g := range x.Groups {
		if g.Kind == "procedure" {
			for _, it := range g.Items {
				procs = append(procs, it.Name)
			}
		}
	}
	assert.Contains(t, procs, "SP1")
}

func TestScriptDDLHint(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{}
	app.ui = ui

	// Without AUTODDL the new table is unknown to DML of the same transaction.
	text := "create table s3 (id int);\ninsert into s3 values (1);"
	_, ev, _ := runScript(t, app, ui, conn.ID, text, script.Options{})
	assert.Equal(t, []string{"rolled-back", "error"}, statuses(ev))
	assert.Contains(t, ev[1].Note, "COMMIT")

	// With it, as in isql, the script works.
	_, ev, done := runScript(t, app, ui, conn.ID, text, script.Options{AutoDDL: true})
	assert.Equal(t, []string{"ok", "ok"}, statuses(ev))
	assert.Zero(t, done.Failed)
	assert.EqualValues(t, 1, countRows(t, app, conn.ID, "s3"))
	ui.waitMetaChanged(t) // the reload would keep the database in use
}

func TestScriptCancel(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{}
	app.ui = ui

	text := "create table s4 (id int);\ncommit;\ninsert into s4 values (1);\n" +
		"execute block as declare i bigint = 0; begin while (i < 2000000000) do i = i + 1; end;\n" +
		"insert into s4 values (2);"
	go func() {
		time.Sleep(500 * time.Millisecond)
		assert.NoError(t, app.CancelScript(conn.ID, "r1")) // the run ID of runScript
	}()
	start := time.Now()
	_, ev, done := runScript(t, app, ui, conn.ID, text, script.Options{})
	assert.Less(t, time.Since(start), 20*time.Second)
	assert.True(t, done.Canceled, "%+v", done)
	assert.Empty(t, done.Error)
	assert.Equal(t, []string{"ok", "ok", "rolled-back"}, statuses(ev)[:3])
	assert.Equal(t, "skipped", ev[4].Status)
	assert.EqualValues(t, 0, countRows(t, app, conn.ID, "s4"))
}
