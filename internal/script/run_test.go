package script

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/diag"
)

// fakeDB logs what the runner does; statements with FAIL fail, a commit
// fails when failCommit is set.
type fakeDB struct {
	log        []string
	failCommit bool
	loseCommit bool // no answer to a COMMIT
	failBegin  bool
}

type fakeTx struct{ db *fakeDB }

type lostCommit struct{}

func (lostCommit) Error() string       { return "no answer" }
func (lostCommit) CommitUnknown() bool { return true }

type rowsAffected int64

func (n rowsAffected) LastInsertId() (int64, error) { return 0, errors.New("not supported") }
func (n rowsAffected) RowsAffected() (int64, error) { return int64(n), nil }

func (d *fakeDB) BeginTx(context.Context) (Tx, error) {
	if d.failBegin {
		return nil, errors.New("no connection")
	}
	d.log = append(d.log, "begin")
	return fakeTx{d}, nil
}

func (t fakeTx) ExecContext(_ context.Context, q string, _ ...any) (sql.Result, error) {
	t.db.log = append(t.db.log, q)
	if strings.Contains(q, "PANIC") {
		panic("broken driver")
	}
	if strings.Contains(q, "FAIL") {
		return nil, errors.New("server says no")
	}
	return rowsAffected(1), nil
}

func (t fakeTx) Commit() error {
	t.db.log = append(t.db.log, "commit")
	if t.db.loseCommit {
		return fmt.Errorf("commit: %w", lostCommit{})
	}
	if t.db.failCommit {
		return errors.New("commit failed")
	}
	return nil
}

func (t fakeTx) Rollback() error {
	t.db.log = append(t.db.log, "rollback")
	return nil
}

// statuses returns the last status of each item.
func runScript(t *testing.T, db *fakeDB, src string, opt Options) ([]Status, Result) {
	t.Helper()
	items := Parse(src)
	st := make([]Status, len(items))
	for i := range st {
		st[i] = Pending
	}
	res := Run(t.Context(), db, items, opt, func(e Event) { st[e.Index] = e.Status })
	return st, res
}

func TestRun(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		src      string
		opt      Options
		db       fakeDB
		statuses []Status
		log      []string
		ddl      bool
		hasErr   bool
	}{
		{
			name:     "one transaction, committed at the end",
			src:      "create table a (x int); insert into a values (1)",
			statuses: []Status{OK, OK},
			log:      []string{"begin", "create table a (x int)", "insert into a values (1)", "commit"},
			ddl:      true,
		},
		{
			name:     "stop on error rolls back",
			src:      "create table a (x int); FAIL; insert into a values (1)",
			statuses: []Status{RolledBack, Failed, Skipped},
			log:      []string{"begin", "create table a (x int)", "FAIL", "rollback"},
		},
		{
			name:     "continue on error commits the rest",
			src:      "insert into a values (1); FAIL; insert into a values (2)",
			opt:      Options{ContinueOnError: true},
			statuses: []Status{OK, Failed, OK},
			log:      []string{"begin", "insert into a values (1)", "FAIL", "insert into a values (2)", "commit"},
		},
		{
			name:     "explicit commit keeps the first part",
			src:      "create table a (x int); commit; insert into a values (1); FAIL",
			statuses: []Status{OK, OK, RolledBack, Failed},
			log:      []string{"begin", "create table a (x int)", "commit", "begin", "insert into a values (1)", "FAIL", "rollback"},
			ddl:      true,
		},
		{
			name:     "explicit rollback",
			src:      "insert into a values (1); rollback; insert into a values (2)",
			statuses: []Status{RolledBack, OK, OK},
			log:      []string{"begin", "insert into a values (1)", "rollback", "begin", "insert into a values (2)", "commit"},
		},
		{
			name:     "autoddl commits each DDL",
			src:      "set autoddl on; create table a (x int); insert into a values (1); set autoddl off; create table b (x int)",
			statuses: []Status{OK, OK, OK, OK, OK},
			log: []string{
				"begin", "create table a (x int)", "commit", "begin", "insert into a values (1)",
				"create table b (x int)", "commit",
			},
			ddl: true,
		},
		{
			name:     "isql settings are skipped",
			src:      "set list on; set names utf8; select 1 from rdb$database",
			statuses: []Status{Skipped, Skipped, OK},
			log:      []string{"begin", "select 1 from rdb$database", "commit"},
		},
		{
			name:     "unsupported command stops",
			src:      "insert into a values (1); show tables; insert into a values (2)",
			statuses: []Status{RolledBack, Failed, Skipped},
			log:      []string{"begin", "insert into a values (1)", "rollback"},
		},
		{
			name:     "unsupported command with continue",
			src:      "show tables; insert into a values (2)",
			opt:      Options{ContinueOnError: true},
			statuses: []Status{Failed, OK},
			log:      []string{"begin", "insert into a values (2)", "commit"},
		},
		{
			name:     "failed final commit",
			src:      "create table a (x int)",
			db:       fakeDB{failCommit: true},
			statuses: []Status{RolledBack},
			log:      []string{"begin", "create table a (x int)", "commit"},
			hasErr:   true,
		},
		{
			name:     "no answer to the final commit",
			src:      "create table a (x int)",
			db:       fakeDB{loseCommit: true},
			statuses: []Status{Unknown},
			log:      []string{"begin", "create table a (x int)", "commit"},
			hasErr:   true,
			ddl:      true,
		},
		{
			name:     "no answer to a commit in the script",
			src:      "insert into a values (1); commit; insert into a values (2)",
			db:       fakeDB{loseCommit: true},
			statuses: []Status{Unknown, Failed, Skipped},
			log:      []string{"begin", "insert into a values (1)", "commit"},
		},
		{
			name:     "begin fails",
			src:      "create table a (x int); create table b (x int)",
			db:       fakeDB{failBegin: true},
			statuses: []Status{Failed, Skipped},
		},
		{
			name:     "set term items succeed",
			src:      "set term ^ ;\nexecute block as begin exit; end^\nset term ; ^",
			statuses: []Status{OK, OK, OK},
			log:      []string{"begin", "execute block as begin exit; end", "commit"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			db := tt.db
			st, res := runScript(t, &db, tt.src, tt.opt)
			assert.Equal(t, tt.statuses, st)
			assert.Equal(t, tt.log, db.log)
			assert.Equal(t, tt.ddl, res.DDLCommitted, "DDLCommitted")
			assert.Equal(t, tt.hasErr, res.Err != nil, "Err: %v", res.Err)
		})
	}
}

func TestRunCanceled(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	db := &fakeDB{}
	items := Parse("insert into a values (1); insert into a values (2)")
	st := map[int]Status{}
	res := Run(ctx, db, items, Options{}, func(e Event) {
		st[e.Index] = e.Status
		if e.Index == 0 && e.Status == OK {
			cancel()
		}
	})
	require.True(t, res.Canceled)
	assert.Equal(t, map[int]Status{0: RolledBack, 1: Skipped}, st)
	assert.Equal(t, []string{"begin", "insert into a values (1)", "rollback"}, db.log)
	assert.Equal(t, Result{RolledBack: 1, Skipped: 1, Canceled: true, Elapsed: res.Elapsed}, res)
}

func TestRunDDLHint(t *testing.T) {
	t.Parallel()
	var notes []string
	Run(t.Context(), &fakeDB{}, Parse("create table a (x int); insert into FAIL values (1)"), Options{},
		func(e Event) {
			if e.Status == Failed {
				notes = append(notes, e.Note)
			}
		})
	require.Len(t, notes, 1)
	assert.Contains(t, notes[0], "COMMIT")
}

func TestRunPanics(t *testing.T) {
	t.Parallel()

	db := &fakeDB{}
	st, res := runScript(t, db, "insert into a values (1); commit; insert into a values (2); PANIC;", Options{})
	var pe *diag.PanicError
	require.ErrorAs(t, res.Err, &pe)
	assert.Equal(t, RolledBack, st[2], "the open transaction is rolled back")
	assert.Equal(t, 1, res.RolledBack)
	assert.Equal(t, 2, res.OK, "what was committed still counts")
	assert.Equal(t, "rollback", db.log[len(db.log)-1])
}
