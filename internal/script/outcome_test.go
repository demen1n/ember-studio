package script

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/demen1n/ember-studio/internal/meta"
)

func TestLastTarget(t *testing.T) {
	t.Parallel()
	tests := []struct {
		src  string
		want Target // empty: cannot be seen
	}{
		{"create table a (x int)", Target{Kind: meta.KindTable, Name: "A", Op: "CREATE"}},
		{"create global temporary table \"a b\" (x int)", Target{Kind: meta.KindTable, Name: "a b", Op: "CREATE"}},
		{"create unique desc index i on a (x)", Target{Kind: meta.KindIndex, Name: "I", Op: "CREATE"}},
		{"recreate /* x */ view v as select 1 x from rdb$database", Target{Kind: meta.KindView, Name: "V", Op: "CREATE"}},
		{"create or alter procedure p as begin end", Target{Kind: meta.KindProcedure, Name: "P", Op: "CREATE"}},
		{"alter table a add y int", Target{Kind: meta.KindTable, Name: "A", Op: "ALTER"}},
		{"alter table a add y int, drop constraint c", Target{Kind: meta.KindTable, Name: "A", Op: "ALTER", Traceless: true}},
		{"drop package body k", Target{Kind: meta.KindPackage, Name: "K", Op: "ALTER"}},
		{"create package k as begin end; recreate package body k as begin end", Target{Kind: meta.KindPackage, Name: "K", Op: "CREATE"}},
		{"drop trigger t", Target{Kind: meta.KindTrigger, Name: "T", Op: "DROP"}},
		{"create sequence g", Target{Kind: meta.KindGenerator, Name: "G", Op: "CREATE"}},
		{"alter sequence g restart with 1", Target{}},
		{"create table if not exists a (x int)", Target{}},
		{"create table s.a (x int)", Target{}},
		{"grant select on a to b", Target{}},
		{"insert into a values (1)", Target{}},

		{"create table a (x int); create view v as select 1 x from a; grant select on v to b", Target{Kind: meta.KindView, Name: "V", Op: "CREATE"}},
		{"create table a (x int); alter sequence g restart", Target{}},
		{"create table a (x int); drop table a", Target{}},
		{"create table a (x int); drop table b", Target{Kind: meta.KindTable, Name: "B", Op: "DROP"}},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			t.Parallel()
			got, ok := lastTarget(Parse(tt.src))
			assert.Equal(t, tt.want.Name != "", ok)
			if ok {
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestDecide(t *testing.T) {
	t.Parallel()
	const tx = 100
	var (
		none  = meta.Trace{}
		mine  = meta.Trace{Found: true, Version: tx, Mine: true}
		part  = meta.Trace{Found: true, Version: 90, Mine: true}
		old   = meta.Trace{Found: true, Version: 90}
		later = meta.Trace{Found: true, Version: 110}
	)
	tests := []struct {
		name      string
		op        string
		traceless bool
		tr        meta.Trace
		want      Outcome
	}{
		{"created", "CREATE", false, mine, OutcomeSaved},
		{"not created", "CREATE", false, none, OutcomeNotSaved},
		{"recreate rolled back", "CREATE", false, old, OutcomeNotSaved},
		{"created, changed by somebody", "CREATE", false, later, OutcomeUnknown},
		{"altered", "ALTER", false, mine, OutcomeSaved},
		{"altered in a part", "ALTER", false, part, OutcomeSaved},
		{"not altered", "ALTER", false, old, OutcomeNotSaved},
		{"altered or not, changed by somebody", "ALTER", false, later, OutcomeUnknown},
		{"altered, gone", "ALTER", false, none, OutcomeUnknown},
		{"constraint dropped or not", "ALTER", true, old, OutcomeUnknown},
		{"dropped", "DROP", false, none, OutcomeSaved},
		{"not dropped", "DROP", false, old, OutcomeNotSaved},
		{"dropped or not, there again", "DROP", false, later, OutcomeUnknown},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, Target{Op: tt.op, Traceless: tt.traceless}.Decide(tt.tr, tx))
		})
	}
}

type fakeChecker struct {
	out   Outcome
	idErr error
}

func (c fakeChecker) TxID(context.Context, Tx) (int64, error)        { return 1, c.idErr }
func (c fakeChecker) Outcome(context.Context, int64, Target) Outcome { return c.out }

func TestRunChecked(t *testing.T) {
	t.Parallel()
	const table = "create table a (x int)"
	tests := []struct {
		name     string
		src      string
		check    fakeChecker
		autoDDL  bool
		statuses []Status
		ddl      bool
		hasErr   bool
	}{
		{"autoddl, saved", table + "; insert into a values (1)", fakeChecker{out: OutcomeSaved}, true, []Status{OK, Skipped}, true, true},
		{"autoddl, saved, the last", table, fakeChecker{out: OutcomeSaved}, true, []Status{OK}, true, false},
		{"autoddl, not saved", table + "; insert into a values (1)", fakeChecker{out: OutcomeNotSaved}, true, []Status{Failed, Skipped}, false, false},
		{"autoddl, unknown", table, fakeChecker{}, true, []Status{Unknown}, true, true},
		{"no transaction number", table, fakeChecker{out: OutcomeSaved, idErr: errors.New("no")}, true, []Status{Unknown}, true, true},
		{"commit in the script, saved", table + "; commit; insert into a values (1)", fakeChecker{out: OutcomeSaved}, false, []Status{OK, OK, Skipped}, true, true},
		{"commit in the script, not saved", table + "; commit; insert into a values (1)", fakeChecker{out: OutcomeNotSaved}, false, []Status{RolledBack, Failed, Skipped}, false, false},
		{"final commit, saved", table, fakeChecker{out: OutcomeSaved}, false, []Status{OK}, true, false},
		{"final commit, not saved", table, fakeChecker{out: OutcomeNotSaved}, false, []Status{RolledBack}, false, true},
		{"only data", "insert into a values (1)", fakeChecker{out: OutcomeSaved}, false, []Status{Unknown}, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			st, res := runScript(t, &fakeDB{loseCommit: true}, tt.src, Options{AutoDDL: tt.autoDDL, Checker: tt.check})
			assert.Equal(t, tt.statuses, st)
			assert.Equal(t, tt.ddl, res.DDLCommitted)
			assert.Equal(t, tt.hasErr, res.Err != nil, "%v", res.Err)
			counts := map[Status]int{}
			for _, s := range st {
				counts[s]++
			}
			assert.Equal(t, counts, nonZero(res))
		})
	}
}

func nonZero(r Result) map[Status]int {
	m := map[Status]int{}
	for s, n := range map[Status]int{OK: r.OK, Failed: r.Failed, Skipped: r.Skipped, RolledBack: r.RolledBack, Unknown: r.Unknown} {
		if n != 0 {
			m[s] = n
		}
	}
	return m
}
