//go:build integration

package api

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/meta"
)

// execCommit runs DDL in an editor tab and commits it.
func execCommit(t *testing.T, app testApp, connID, sql string) {
	t.Helper()
	res, err := app.Execute(connID, "setup", sql, nil)
	require.NoError(t, err)
	require.Nil(t, res.Error, sql)
	_, err = app.Commit(connID, "setup")
	require.NoError(t, err)
}

// errorAt asserts a compile error points at word in the source part.
func errorAt(t *testing.T, res CompileResult, part int, src, word string) {
	t.Helper()
	require.NotNil(t, res.Error)
	assert.Equal(t, part, res.Part)
	i := strings.Index(src, word)
	require.GreaterOrEqual(t, i, 0, word)
	want := len([]rune(src[:i]))
	assert.Equal(t, want, res.Error.Offset, res.Error.Message)
}

func TestRoutineCompile(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{}
	app.ui = ui

	// A new procedure from the template.
	r, err := app.NewRoutine("procedure")
	require.NoError(t, err)
	res, err := app.CompileRoutine(conn.ID, *r, true)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	require.NotNil(t, res.Routine)
	assert.Equal(t, "NEW_PROCEDURE", res.Routine.Name)
	assert.NotEmpty(t, res.Routine.Stamp)
	ui.waitMetaChanged(t)

	// A compile error lands on the right word; nothing is changed.
	r = res.Routine
	bad := strings.Replace(r.Parts[0].SQL, "SUSPEND;", "-- ё\n  UNKNOWN_VAR = 1;\n  SUSPEND;", 1)
	r.Parts[0].SQL = bad
	res, err = app.CompileRoutine(conn.ID, *r, true)
	require.NoError(t, err)
	errorAt(t, res, 0, bad, "UNKNOWN_VAR")
	got, err := app.OpenRoutine(conn.ID, "procedure", "NEW_PROCEDURE")
	require.NoError(t, err)
	assert.NotContains(t, got.Parts[0].SQL, "UNKNOWN_VAR")

	// A change made elsewhere is noticed.
	check, err := app.CheckRoutine(conn.ID, "procedure", "NEW_PROCEDURE", got.Stamp)
	require.NoError(t, err)
	assert.False(t, check.Changed)
	execCommit(t, app, conn.ID, "create or alter procedure new_procedure returns (result int) as begin result = 2; suspend; end")
	check, err = app.CheckRoutine(conn.ID, "procedure", "NEW_PROCEDURE", got.Stamp)
	require.NoError(t, err)
	assert.True(t, check.Changed)
	require.NotNil(t, check.Server)
	assert.Contains(t, check.Server.Parts[0].SQL, "result = 2")

	execCommit(t, app, conn.ID, "drop procedure new_procedure")
	check, err = app.CheckRoutine(conn.ID, "procedure", "NEW_PROCEDURE", check.Server.Stamp)
	require.NoError(t, err)
	assert.True(t, check.Changed)
	assert.Nil(t, check.Server)
}

func TestRoutineTrigger(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	execCommit(t, app, conn.ID, "create table trg_t (id int, note varchar(20))")

	r, err := app.NewRoutine("trigger")
	require.NoError(t, err)
	r.Trigger.Table = "TRG_T"
	r.Trigger.Type = meta.TriggerType{Kind: meta.TriggerDML, Phase: "BEFORE", Events: []string{"INSERT", "UPDATE"}}
	r.Parts[0].SQL = "AS\nBEGIN\n  NEW.NOTE = 'x';\nEND"
	res, err := app.CompileRoutine(conn.ID, *r, true)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	tr := res.Routine
	assert.Equal(t, "NEW_TRIGGER", tr.Name)
	assert.Equal(t, []string{"INSERT", "UPDATE"}, tr.Trigger.Type.Events)

	// The error position is in the body, past the generated header.
	tr.Parts[0].SQL = "AS\nBEGIN\n  NEW.NOPE = 'x';\nEND"
	res, err = app.CompileRoutine(conn.ID, *tr, true)
	require.NoError(t, err)
	errorAt(t, res, 0, tr.Parts[0].SQL, "NEW.NOPE")

	// Header changes go through the form.
	tr.Parts[0].SQL = "AS\nBEGIN\nEND"
	tr.Trigger.Active = false
	tr.Trigger.Position = 5
	res, err = app.CompileRoutine(conn.ID, *tr, true)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	assert.False(t, res.Routine.Trigger.Active)
	assert.Equal(t, 5, res.Routine.Trigger.Position)
}

func TestRoutinePackage(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)

	r, err := app.NewRoutine("package")
	require.NoError(t, err)
	res, err := app.CompileRoutine(conn.ID, *r, true)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	p := res.Routine
	require.Len(t, p.Parts, 2)

	// The tree shows the package members.
	x, err := app.Explorer(conn.ID)
	require.NoError(t, err)
	var members []ExplorerMember
	for _, g := range x.Groups {
		for _, it := range g.Items {
			if g.Kind == "package" && it.Name == "NEW_PACKAGE" {
				members = it.Members
			}
		}
	}
	assert.Equal(t, []ExplorerMember{{Kind: "function", Name: "ANSWER"}}, members)

	// System packages are shown, not compiled.
	sys, err := app.OpenRoutine(conn.ID, "package", "RDB$TIME_ZONE_UTIL")
	require.NoError(t, err)
	assert.True(t, sys.ReadOnly)
	_, err = app.CompileRoutine(conn.ID, *sys, true)
	require.ErrorIs(t, err, meta.ErrNotEditable)

	// A function declared in the header but missing from the body fails in
	// the body part, and the header change is rolled back with it.
	p.Parts[0].SQL = strings.Replace(p.Parts[0].SQL, "END", "  FUNCTION MISSING RETURNS INTEGER;\nEND", 1)
	res, err = app.CompileRoutine(conn.ID, *p, true)
	require.NoError(t, err)
	require.NotNil(t, res.Error)
	assert.Equal(t, 1, res.Part, res.Error.Message)
	got, err := app.OpenRoutine(conn.ID, "package", "NEW_PACKAGE")
	require.NoError(t, err)
	assert.NotContains(t, got.Parts[0].SQL, "MISSING")

	// Dependencies both ways.
	execCommit(t, app, conn.ID, "create table dep_t (id int)")
	execCommit(t, app, conn.ID, "create sequence dep_g")
	execCommit(t, app, conn.ID, `create procedure dep_p as declare x int; begin
  select count(*) from dep_t where id = new_package.answer() into x;
  x = gen_id(dep_g, 1);
end`)
	d, err := app.Dependencies(conn.ID, "procedure", "DEP_P")
	require.NoError(t, err)
	assert.Contains(t, d.Uses, meta.Dependency{Kind: meta.KindTable, Name: "DEP_T", Fields: []string{"ID"}, Known: true})
	assert.Contains(t, d.Uses, meta.Dependency{Kind: meta.KindGenerator, Name: "DEP_G", Known: true})
	assert.Contains(t, d.Uses, meta.Dependency{Kind: meta.KindPackage, Name: "NEW_PACKAGE", Fields: []string{"ANSWER"}, Known: true})
	d, err = app.Dependencies(conn.ID, "table", "DEP_T")
	require.NoError(t, err)
	assert.Contains(t, kinds(d.UsedBy), "procedure DEP_P")
	d, err = app.Dependencies(conn.ID, "package", "NEW_PACKAGE")
	require.NoError(t, err)
	assert.Contains(t, kinds(d.UsedBy), "procedure DEP_P")
}

func kinds(list []meta.Dependency) []string {
	out := make([]string, len(list))
	for i, d := range list {
		out[i] = string(d.Kind) + " " + d.Name
	}
	return out
}

// TestRoutineTriggerText: a trigger compiles as one statement, and an error
// points into it.
func TestRoutineTriggerText(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	execCommit(t, app, conn.ID, "create table trg_x (id int, note varchar(20))")

	r, err := app.NewRoutine("trigger")
	require.NoError(t, err)
	r.Parts[0].SQL, r.Trigger = strings.Replace(r.Text, "NEW_TABLE", "TRG_X", 1), nil
	res, err := app.CompileRoutine(conn.ID, *r, true)
	require.NoError(t, err)
	require.Nil(t, res.Error)
	tr := res.Routine
	assert.Equal(t, "NEW_TRIGGER", tr.Name)
	assert.Equal(t, "TRG_X", tr.Trigger.Table)
	assert.Equal(t, r.Parts[0].SQL, tr.Text)

	bad := strings.Replace(tr.Text, "BEGIN", "BEGIN\n  NEW.NOPE = 1;", 1)
	tr.Parts[0].SQL, tr.Trigger = bad, nil
	res, err = app.CompileRoutine(conn.ID, *tr, true)
	require.NoError(t, err)
	errorAt(t, res, 0, bad, "NEW.NOPE")
}

// TestRoutineSecurity: a compile of what was opened keeps SQL SECURITY, and
// one without the clause removes it.
func TestRoutineSecurity(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	if strings.HasPrefix(conn.Server.Version, "3.") {
		t.Skip("SQL SECURITY is of Firebird 4 and later")
	}
	for _, sql := range []string{
		"create table l (id int)",
		"create procedure p returns (x int) sql security definer as begin x = 1; suspend; end",
		"create function f returns int deterministic sql security definer as begin return 1; end",
		"create package k sql security definer as begin procedure a; end",
		"create package body k as begin procedure a as begin end end",
		"create trigger tr for l before insert sql security definer as begin end",
	} {
		execCommit(t, app, conn.ID, sql)
	}
	require.NoError(t, app.RefreshMetadata(conn.ID))
	security := func(kind, name string) any {
		t.Helper()
		res, err := app.Execute(conn.ID, "look", fmt.Sprintf(
			"select rdb$sql_security from rdb$%ss where rdb$%s_name = '%s'", kind, kind, name), nil)
		require.NoError(t, err)
		require.Nil(t, res.Error)
		_, err = app.Rollback(conn.ID, "look")
		require.NoError(t, err)
		return res.Result.Rows[0][0]
	}
	compile := func(r meta.Routine) *meta.Routine {
		t.Helper()
		res, err := app.CompileRoutine(conn.ID, r, false)
		require.NoError(t, err)
		require.Nil(t, res.Error)
		return res.Routine
	}

	for _, o := range [][2]string{{"procedure", "P"}, {"function", "F"}, {"package", "K"}, {"trigger", "TR"}} {
		kind, name := o[0], o[1]
		r, err := app.OpenRoutine(conn.ID, kind, name)
		require.NoError(t, err)
		r = compile(*r)
		assert.Equal(t, true, security(kind, name), "%s compiled as it was", kind)

		if kind == "trigger" {
			assert.Contains(t, r.Text, "SQL SECURITY DEFINER")
			r.Parts[0].SQL, r.Trigger = r.Text, nil
		}
		r.Parts[0].SQL = strings.Replace(r.Parts[0].SQL, "\nSQL SECURITY DEFINER", "", 1)
		compile(*r)
		assert.Nil(t, security(kind, name), "%s without the clause", kind)
	}
}
