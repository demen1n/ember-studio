//go:build integration

package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/ddl"
	"github.com/demen1n/ember-studio/internal/script"
)

// TestCountOrphans: the count agrees with what the server lets through.
func TestCountOrphans(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{}
	app.ui = ui
	_, _, done := runScript(t, app, ui, conn.ID, `create table p (a integer not null, "b c" integer not null, primary key (a, "b c"));
create table c (x integer, y integer);
insert into p values (1, 1);
insert into c values (1, 1);
insert into c values (1, 2);
insert into c values (2, null);
insert into c values (null, null);
`, script.Options{AutoDDL: true})
	require.Zero(t, done.Failed, done.Error)

	count := func() int64 {
		t.Helper()
		r, err := app.CountOrphans(conn.ID, "orphans", "C", []string{"X", "Y"}, "P", []string{"A", "b c"})
		require.NoError(t, err)
		require.Nil(t, r.Error)
		return r.Count
	}
	plan := func(name string) string {
		t.Helper()
		orig, err := app.OpenTable(conn.ID, "C")
		require.NoError(t, err)
		edited := *orig
		edited.ForeignKeys = []ddl.ForeignKey{{Name: name, Columns: []string{"X", "Y"}, RefTable: "P", RefColumns: []string{"A", "b c"}}}
		p, err := app.PlanTable(conn.ID, orig, edited)
		require.NoError(t, err)
		require.Empty(t, p.Plan.Blocked)
		return p.Script
	}

	assert.Equal(t, int64(1), count())
	_, _, done = runScript(t, app, ui, conn.ID, plan("FK_C_P"), script.Options{AutoDDL: true})
	assert.Equal(t, 1, done.Failed, "the row without a pair is in the way")

	execCommit(t, app, conn.ID, "delete from c where y = 2")
	assert.Zero(t, count(), "rows with a NULL do not count")
	_, _, done = runScript(t, app, ui, conn.ID, plan(""), script.Options{AutoDDL: true})
	assert.Zero(t, done.Failed, "a key without a name")

	r, err := app.CountOrphans(conn.ID, "orphans", "C", []string{"NOPE"}, "P", []string{"A"})
	require.NoError(t, err)
	assert.NotNil(t, r.Error)
	_, err = app.CountOrphans(conn.ID, "orphans", "C", []string{"X"}, "P", nil)
	require.ErrorIs(t, err, ErrKeyColumns)
	_, err = app.CountOrphans(conn.ID, "sql/q1", "C", []string{"X"}, "P", []string{"A"})
	require.ErrorIs(t, err, ErrOwnDoc)
}
