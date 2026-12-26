//go:build integration

package api

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/script"
)

// endTx is a transaction whose COMMIT the test replaces.
type endTx struct {
	runTx
	commit func(runTx) error
}

func (t endTx) Commit() error { return t.commit(t.runTx) }

type endBeginner struct {
	att    *fb.Attachment
	commit func(runTx) error
}

func (b endBeginner) BeginTx(ctx context.Context) (script.Tx, error) {
	tx, err := b.att.BeginDDL(ctx)
	if err != nil {
		return nil, err
	}
	return endTx{runTx{tx}, b.commit}, nil
}

// TestDDLTrace: each statement leaves a trace when it is committed and none
// when it is rolled back; those that cannot be told apart stay unknown.
func TestDDLTrace(t *testing.T) {
	t.Parallel()
	const unseen = "?"
	steps := []struct{ sql, mark string }{
		{sql: "create domain d as int"},
		{sql: "create table t (id int not null, a d, u int, constraint uq unique (u), constraint ck check (a > 0))"},
		{sql: "alter table t add b varchar(10)"},
		{sql: "alter table t alter b type varchar(20)"},
		{sql: "alter table t alter b set default 'x'"},
		{sql: "alter table t alter b position 1"},
		{sql: "alter table t alter b to c"},
		{sql: "alter table t drop c"},
		{sql: "alter table t add constraint pk primary key (id)"},
		{sql: "create table c (id int, constraint fk foreign key (id) references t (id))"},
		{sql: "alter table c drop constraint fk", mark: unseen},
		{sql: "alter table t drop constraint uq", mark: unseen},
		{sql: "create global temporary table gt (x int)"},
		{sql: "recreate table gt (y int)"},
		{sql: "create index i on t (a)"},
		{sql: "alter index i inactive"},
		{sql: "create view v as select id from t"},
		{sql: "create or alter view v as select id, a from t"},
		{sql: "recreate view v as select id from t"},
		{sql: "create procedure p as begin end"},
		{sql: "alter procedure p as begin end"},
		{sql: "create or alter procedure p2 as begin end"},
		{sql: "recreate procedure p as begin end"},
		{sql: "create function f returns int as begin return 1; end"},
		{sql: "alter function f returns int as begin return 1; end"},
		{sql: "create trigger tr for t before insert as begin end"},
		{sql: "alter trigger tr inactive"},
		{sql: "create or alter trigger tr for t before insert as begin end"},
		{sql: "create package k as begin procedure q; end"},
		{sql: "create package body k as begin procedure q as begin end end"},
		{sql: "drop package body k"},
		{sql: "create sequence g"},
		{sql: "alter sequence g restart with 5", mark: unseen},
		{sql: "create exception e 'x'"},
		{sql: "alter exception e 'y'"},
		{sql: "create role r"},
		{sql: "alter domain d set default 1"},
		{sql: "drop package k"},
		{sql: "drop trigger tr"},
		{sql: "drop function f"},
		{sql: "drop procedure p"},
		{sql: "drop view v"},
		{sql: "drop index i"},
		{sql: "drop table t"},
		{sql: "drop domain d"},
		{sql: "drop sequence g"},
		{sql: "drop exception e"},
		{sql: "drop role r"},
	}
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		conn := fbtest.Open(t.Context(), t, srv, "UTF8")
		att, err := conn.Attach(t.Context())
		require.NoError(t, err)
		defer func() { _ = att.Close() }()
		run := func(sql string, commit func(runTx) error) script.Result {
			return script.Run(t.Context(), endBeginner{att, commit}, script.Parse("set term ^ ;\n" + sql + "^")[1:], script.Options{
				AutoDDL: true, Checker: ddlChecker{conn: conn, limit: ddlCheckLimit},
			}, nil)
		}
		for _, s := range steps {
			lost := &fb.CommitUnknownError{Err: context.DeadlineExceeded}
			back := run(s.sql, func(tx runTx) error {
				require.NoError(t, tx.Rollback())
				return lost
			})
			saved := run(s.sql, func(tx runTx) error {
				require.NoError(t, tx.Commit(), s.sql)
				return lost
			})
			if s.mark == unseen {
				assert.Equal(t, 1, back.Unknown, "rolled back: %s", s.sql)
				assert.Equal(t, 1, saved.Unknown, "committed: %s", s.sql)
				continue
			}
			assert.Equal(t, 1, back.Failed, "rolled back: %s", s.sql)
			assert.Equal(t, 1, saved.OK, "committed: %s", s.sql)
		}
	})
}

// TestScriptChecksDDL cuts the connection before the server gets the COMMIT
// and before its answer comes.
func TestScriptChecksDDL(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		p, proxy := fbtest.Through(t, fbtest.CreateDB(t.Context(), t, srv, "UTF8"))
		conn, err := fb.Open(t.Context(), p)
		require.NoError(t, err)
		defer func() { _ = conn.Close() }()

		run := func(sql string, commit func(runTx) error) (script.Result, error) {
			att, err := conn.Attach(t.Context())
			require.NoError(t, err)
			defer func() { _ = att.Close() }()
			var end error
			res := script.Run(t.Context(), endBeginner{att, func(tx runTx) error {
				end = commit(tx)
				return end
			}}, script.Parse(sql), script.Options{AutoDDL: true, Checker: ddlChecker{conn: conn, limit: ddlCheckLimit}}, nil)
			return res, end
		}
		answer := func(tx runTx) error {
			proxy.CutAfter(1)
			return tx.Commit()
		}
		before := func(tx runTx) error {
			proxy.Cut()
			err := tx.Commit()
			if !commitUnknown(err) {
				err = &fb.CommitUnknownError{Err: err} // the write failed at once
			}
			return err
		}

		res, end := run("create table a (x int); create table b (x int)", answer)
		require.True(t, commitUnknown(end), "%v", end)
		assert.Equal(t, []int{1, 1}, []int{res.OK, res.Skipped})
		assert.True(t, res.DDLCommitted)
		require.Error(t, res.Err)

		res, _ = run("create table b (x int); create table c (x int)", before)
		assert.Equal(t, []int{1, 1}, []int{res.Failed, res.Skipped})
		assert.False(t, res.DDLCommitted)

		res, _ = run("drop table a", answer)
		assert.Equal(t, 1, res.OK)
		require.NoError(t, res.Err)
	})
}

// TestDDLCheckWaits: while the transaction lives nothing is told, and the
// wait ends at its limit or when it is canceled.
func TestDDLCheckWaits(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		conn := fbtest.Open(t.Context(), t, srv, "UTF8")
		att, err := conn.Attach(t.Context())
		require.NoError(t, err)
		defer func() { _ = att.Close() }()
		tx, err := att.BeginDDL(t.Context())
		require.NoError(t, err)
		defer func() { _ = tx.Rollback() }()
		c := ddlChecker{conn: conn, limit: time.Second}
		id, err := c.TxID(t.Context(), runTx{tx})
		require.NoError(t, err)
		target := script.Target{Kind: "table", Name: "NONE", Op: "CREATE"}
		assert.Equal(t, script.OutcomeUnknown, c.Outcome(t.Context(), id, target))

		c.limit = time.Minute
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		start := time.Now()
		assert.Equal(t, script.OutcomeUnknown, c.Outcome(ctx, id, target))
		assert.Less(t, time.Since(start), 20*time.Second)

		require.NoError(t, tx.Rollback())
		assert.Equal(t, script.OutcomeNotSaved, c.Outcome(t.Context(), id, target))
	})
}
