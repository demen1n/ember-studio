//go:build integration

package api

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/script"
)

func TestTableActions(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	ui := &recordUI{}
	app.ui = ui
	_, _, done := runScript(t, app, ui, conn.ID, `create table log (n integer);
create table t (id integer not null primary key, a integer, b integer);
create table child (id integer references t (id) on delete cascade);
create index ix_a on t (a);
create index ix_b on t (b);
alter index ix_b inactive;
set term ^;
create trigger tr_del for t before delete as begin insert into log values (old.id); end^
create trigger tr_off for t inactive before insert as begin new.a = 1; end^
set term ;^
insert into t values (1, 1, 1);
insert into t values (2, 2, 2);
insert into child values (1);
`, script.Options{AutoDDL: true})
	require.Zero(t, done.Failed, done.Error)

	plan := func(action string) TablePlan {
		t.Helper()
		p, err := app.PlanTableAction(conn.ID, "T", action)
		require.NoError(t, err)
		return p
	}
	run := func(p TablePlan) {
		t.Helper()
		_, _, done := runScript(t, app, ui, conn.ID, p.Script, script.Options{AutoDDL: true})
		require.Zero(t, done.Failed, done.Error)
	}

	p := plan(actionIndicesOff)
	assert.Equal(t, "ALTER INDEX IX_A INACTIVE;\n", p.Script, "the key and the inactive one stay")
	assert.Len(t, p.Plan.Warnings, 1)
	run(p)
	p = plan(actionIndicesOn)
	assert.Equal(t, "ALTER INDEX IX_A ACTIVE;\nALTER INDEX IX_B ACTIVE;\n", p.Script)
	run(p)
	assert.Empty(t, plan(actionIndicesOn).Plan.Statements)

	p = plan(actionClear)
	assert.True(t, p.Plan.Dangerous())
	require.Len(t, p.Plan.Warnings, 2)
	assert.Contains(t, p.Plan.Warnings[0], "TR_DEL")
	assert.Contains(t, p.Plan.Warnings[1], "CASCADE")

	p = plan(actionTriggersOff)
	assert.Equal(t, "ALTER TRIGGER TR_DEL INACTIVE;\n", p.Script)
	run(p)
	p = plan(actionClear)
	assert.Len(t, p.Plan.Warnings, 1, "the trigger is off")
	run(p)
	for _, table := range []string{"t", "child", "log"} {
		assert.Empty(t, selectAll(t, app, conn.ID, "check", "select * from "+table), table)
	}
	_, err := app.Rollback(conn.ID, "check")
	require.NoError(t, err)
	assert.Equal(t, "ALTER TRIGGER TR_DEL ACTIVE;\nALTER TRIGGER TR_OFF ACTIVE;\n", plan(actionTriggersOn).Script)

	_, err = app.PlanTableAction(conn.ID, "NOSUCH", actionClear)
	require.ErrorIs(t, err, ErrNotTable)
	_, err = app.PlanTableAction(conn.ID, "T", "x")
	assert.True(t, errors.Is(err, errors.ErrUnsupported))
}
