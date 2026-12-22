//go:build integration

package api

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/history"
	"github.com/demen1n/ember-studio/internal/meta"
)

// compileOK compiles a routine, with its version going to the database, and
// returns its new source.
func compileOK(t *testing.T, app testApp, connID string, r meta.Routine) *meta.Routine {
	t.Helper()
	res, err := app.CompileRoutine(connID, r, true)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	require.Equal(t, savedDatabase, res.History.Saved, res.History.Reason)
	return res.Routine
}

// versions lists the history of an object.
func versions(t *testing.T, app testApp, connID, kind, name string) []history.Version {
	t.Helper()
	h, err := app.ObjectHistory(connID, kind, name)
	require.NoError(t, err)
	require.Empty(t, h.Error)
	return h.Versions
}

// value reads one value in an editor of its own.
func value(t *testing.T, app testApp, connID, sql string) any {
	t.Helper()
	res, err := app.Execute(connID, "value", sql, nil)
	require.NoError(t, err)
	require.Nil(t, res.Error, sql)
	require.Len(t, res.Result.Rows, 1)
	_, err = app.Rollback(connID, "value")
	require.NoError(t, err)
	return res.Result.Rows[0][0]
}

func TestHistoryWrite(t *testing.T) {
	t.Parallel()
	app, conn := connectCharset(t, "WIN1251")

	plan, err := app.HistoryPlan(conn.ID)
	require.NoError(t, err)
	assert.True(t, plan.Create)
	assert.Contains(t, plan.SQL, "CREATE GENERATOR IBE$VERSION_HISTORY_ID_GEN;")
	assert.Contains(t, plan.SQL, history.InsertSQL)

	// The first compile creates the table and writes the new text.
	r, err := app.NewRoutine("procedure")
	require.NoError(t, err)
	r.Parts[0].SQL = "CREATE PROCEDURE TEA\nAS\nBEGIN\n  /* чай 1 */\nEND"
	r = compileOK(t, app, conn.ID, *r)
	plan, err = app.HistoryPlan(conn.ID)
	require.NoError(t, err)
	assert.Equal(t, HistoryPlan{SQL: history.InsertSQL + ";"}, plan)

	r.Parts[0].SQL = strings.Replace(r.Parts[0].SQL, "чай 1", "чай 2", 1)
	r = compileOK(t, app, conn.ID, *r)
	list := versions(t, app, conn.ID, "procedure", "TEA")
	require.Len(t, list, 2)
	assert.Equal(t, "SYSDBA", list[0].User)
	assert.NotEmpty(t, list[0].Address)
	assert.False(t, list[0].Local)

	// Stored as IBExpert does: CRLF, the character set of the database.
	text, err := app.VersionText(conn.ID, list[1].ID)
	require.NoError(t, err)
	assert.Equal(t, history.Text{SQL: "CREATE PROCEDURE TEA\r\nAS\r\nBEGIN\r\n  /* чай 1 */\r\nEND", Charset: "WIN1251"}, text)

	// A failed compile leaves no version.
	bad := *r
	bad.Parts = []meta.SourcePart{{SQL: "CREATE OR ALTER PROCEDURE TEA AS BEGIN NOPE = 1; END"}}
	res, err := app.CompileRoutine(conn.ID, bad, true)
	require.NoError(t, err)
	require.NotNil(t, res.Error)
	assert.Len(t, versions(t, app, conn.ID, "procedure", "TEA"), 2)

	// A taken version compiles over the present object, though it says CREATE.
	src, err := app.TakeVersion(conn.ID, "procedure", "TEA", 0, list[1].ID)
	require.NoError(t, err)
	assert.Nil(t, src.Trigger)
	r.Parts[0].SQL = src.SQL
	r = compileOK(t, app, conn.ID, *r)
	assert.Contains(t, r.Parts[0].SQL, "чай 1")
	assert.Len(t, versions(t, app, conn.ID, "procedure", "TEA"), 3)
}

func TestHistoryWriteParts(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	execCommit(t, app, conn.ID, "create table cups (id int)")

	// The header and the body of a package are versions apart.
	p, err := app.NewRoutine("package")
	require.NoError(t, err)
	p = compileOK(t, app, conn.ID, *p)
	list := versions(t, app, conn.ID, "package", p.Name)
	require.Len(t, list, 2)
	assert.Equal(t, []int{1, 0}, []int{list[0].Part, list[1].Part})
	body, err := app.TakeVersion(conn.ID, "package", p.Name, 1, list[0].ID)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(body.SQL, "RECREATE PACKAGE BODY"), body.SQL)

	// A trigger is kept with its header and taken apart again.
	tr, err := app.NewRoutine("trigger")
	require.NoError(t, err)
	tr.Trigger.Table = "CUPS"
	tr.Trigger.Type = meta.TriggerType{Kind: meta.TriggerDML, Phase: "AFTER", Events: []string{"INSERT", "DELETE"}}
	tr.Trigger.Position = 4
	tr.Parts[0].SQL = "AS\nBEGIN\n  /* old */\nEND"
	tr = compileOK(t, app, conn.ID, *tr)
	old, oldText := *tr.Trigger, tr.Text
	tr.Trigger.Position, tr.Parts[0].SQL = 0, "AS\nBEGIN\nEND"
	tr = compileOK(t, app, conn.ID, *tr)
	list = versions(t, app, conn.ID, "trigger", tr.Name)
	require.Len(t, list, 2)
	src, err := app.TakeVersion(conn.ID, "trigger", tr.Name, 0, list[1].ID)
	require.NoError(t, err)
	assert.Equal(t, history.Source{SQL: "AS\nBEGIN\n  /* old */\nEND", Trigger: &old, Text: oldText}, src)
}

func TestHistoryLocal(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)

	// A table that is there but does not take the version: the compile
	// goes on, all of the version goes to this computer.
	execCommit(t, app, conn.ID, `create table ibe$version_history (ibe$vh_id int, ibe$vh_modify_date timestamp,
  ibe$vh_user_name varchar(67), ibe$vh_object_type smallint check (ibe$vh_object_type <> 6),
  ibe$vh_object_name varchar(67), ibe$vh_body blob sub_type binary, ibe$vh_client_address varchar(40))`)
	p, err := app.NewRoutine("package")
	require.NoError(t, err)
	res, err := app.CompileRoutine(conn.ID, *p, true)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	assert.Equal(t, savedLocal, res.History.Saved)
	assert.NotEmpty(t, res.History.Reason)
	assert.EqualValues(t, 0, value(t, app, conn.ID, "select count(*) from ibe$version_history"))

	list := versions(t, app, conn.ID, "package", res.Routine.Name)
	require.Len(t, list, 2)
	assert.True(t, list[0].Local)
	assert.Equal(t, 1, list[0].Part)
	text, err := app.VersionText(conn.ID, list[0].ID)
	require.NoError(t, err)
	assert.Equal(t, p.Parts[1].SQL, text.SQL)
	_, err = app.TakeVersion(conn.ID, "package", res.Routine.Name, 1, list[0].ID)
	require.NoError(t, err)

	// No table and no leave to create it.
	execCommit(t, app, conn.ID, "drop table ibe$version_history")
	res, err = app.CompileRoutine(conn.ID, *res.Routine, false)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	assert.Equal(t, savedLocal, res.History.Saved)
	assert.Contains(t, res.History.Reason, history.Table)
	h, err := app.ObjectHistory(conn.ID, "package", res.Routine.Name)
	require.NoError(t, err)
	assert.False(t, h.Available)
	assert.Len(t, h.Versions, 4)
	assert.Len(t, h.Current, 2)
}
