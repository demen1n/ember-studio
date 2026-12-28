//go:build integration

package stepper

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/psql"
)

// routines are what the samples call. note keeps the order of the calls.
var routines = []string{
	`create procedure note (msg varchar(100)) as
declare n integer;
begin
  select count(*) from log into :n;
  insert into log values (:n, :msg);
end`,
	`create function f_log (a integer = 7) returns integer as
begin
  execute procedure note('f' || coalesce(a, 'null'));
  if (a is null) then return null;
  return a * 2;
end`,
	`create function f_money (a numeric(18, 4)) returns d_money as
begin
  return a;
end`,
	`create function f_nothing returns varchar(10) as
begin
  if (1 = 0) then return 'x';
end`,
	`create function f_fact (n integer) returns bigint as
begin
  if (n < 2) then return 1;
  return n * f_fact(n - 1);
end`,
	`create procedure p_rows (n integer, step d_id = 2) returns (i integer, s varchar(20)) as
begin
  i = 0;
  while (i < n) do
  begin
    i = i + step;
    s = 'row ' || i;
    suspend;
    execute procedure note('after suspend');
  end
  s = 'no rows';
end`,
	`create procedure p_goods returns (id integer, price numeric(18, 4)) as
begin
  for select id, price from goods order by id into id, price do
  begin
    execute procedure note('goods ' || id || ' ' || price);
    suspend;
  end
end`,
	`create procedure p_exit (n integer) returns (r d_money) as
begin
  if (n > 0) then
  begin
    r = n;
    exit;
  end
  execute procedure note('no exit');
end`,
	`create procedure p_fail (n integer) as
begin
  if (n = 0) then exception e_stop 'deep';
  execute procedure p_fail(n - 1);
end`,
	`create package pk as
begin
  function pub(a integer = 3) returns integer;
  procedure run(n integer) returns (r integer, s varchar(100));
  procedure goods(n integer = 1) returns (id integer);
  function circle(n integer) returns integer;
  function fact(n integer) returns bigint;
end`,
	`create package body pk as
begin
  function priv(a integer, b integer = 10) returns integer;
  procedure remember(msg varchar(50), n integer = 5);
  function even(n integer) returns integer;

  function pub(a integer) returns integer as
  begin
    execute procedure remember('pub', a);
    return priv(a) + 1;
  end

  function odd(n integer) returns integer as
  begin
    if (n = 0) then return 0;
    return even(n - 1);
  end

  function even(n integer) returns integer as
  begin
    if (n = 0) then return 1;
    return pk.odd(n - 1);
  end

  function pub_or(a integer, b integer = 4) returns integer as
  begin
    return coalesce(a, b);
  end

  function priv(a integer, b integer) returns integer as
  declare k integer;
  begin
    k = pub_or(a, 1);
    return k * b;
  end

  procedure remember(msg varchar(50), n integer) as
  begin
    execute procedure note(msg || n);
  end

  procedure list(n integer) returns (i integer) as
  begin
    i = 0;
    while (i < n) do begin i = i + 1; suspend; end
  end

  procedure goods(n integer) returns (id integer) as
  begin
    id = n;
    suspend;
  end

  function circle(n integer) returns integer as
  declare r integer;
  begin
    select odd(:n) * 10 + even(:n) + priv(:n) from rdb$database into :r;
    return r;
  end

  function own_fact(n integer) returns bigint as
  begin
    if (n < 2) then return 1;
    return n * own_fact(n - 1);
  end

  function fact(n integer) returns bigint as
  declare r bigint;
  begin
    select own_fact(:n) from rdb$database into :r;
    return r;
  end

  function nested(a integer) returns integer as
  declare function twice(x integer) returns integer as
  begin
    return pk.pub(x) * 2;
  end
  begin
    return twice(a) + pub(1);
  end

  procedure run(n integer) returns (r integer, s varchar(100)) as
  declare i integer;
  declare k integer;
  begin
    execute procedure remember('start');
    r = pub() + priv(n, 2);
    for select i from list(3) into :i do r = r + i + even(i);
    select sum(pub_or(id)) from goods into :k;
    r = r + k;
    select id from goods(8) into :k;
    r = r + k;
    execute procedure goods returning_values :k;
    r = r + k + nested(2) + odd(3);
    insert into log (id, msg) values (1000, 'run');
    s = r || ' ' || even(4);
  end
end`,
}

// calls are samples that differ when the debugger goes into what they call.
var calls = []sample{
	{"functions in expressions", `create procedure p returns (r integer, s varchar(100)) as
declare i integer = 1;
begin
  r = f_log(1) + f_log(f_log(2)) * f_log();
  s = r;
  if (f_log(3) > 100 or f_log(4) > 0 and f_log(5) = 10) then s = s || ' or';
  if (f_log(3) > 1 or f_log(4) > 0) then s = s || ' first';
  while (f_log(i) < 8) do i = i + 1;
  r = coalesce(f_log(null), f_log(6), f_log(7));
  s = s || ' ' || r || ' ' || i;
  r = case f_log(8) when 16 then f_log(9) else f_log(10) end + f_log(11);
  r = r + iif(f_log(12) = 0, f_log(13), f_log(14)) + nullif(f_log(15), 0);
  r = r + (select f_log(16) from rdb$database) + f_log(17);
  if (f_log(18) in (f_log(19), f_log(18), f_log(20))) then s = s || ' in';
  if (f_log(21) between f_log(22) and f_log(23)) then s = s || ' between';
  if (f_log(null) = f_log(24)) then s = s || ' never';
  s = s || coalesce(f_log(null) + f_log(25), ' sum') || coalesce('' || f_log(null) || f_log(26), ' text');
  f_log(27);
  s = s || coalesce(f_nothing(), ' nothing') || f_fact(10);
  suspend;
end`, nil, 0},
	{"procedures", `create procedure p returns (r numeric(18, 4), i integer, s varchar(40)) as
declare a varchar(10) = '12';
begin
  execute procedure p_rows(a, 5) returning_values i, s;
  suspend;
  execute procedure p_rows(f_log(2)) returning_values :i, :s;
  suspend;
  execute procedure p_rows(0) returning_values (:i, :s);
  suspend;
  execute procedure p_exit 3 returning_values r;
  suspend;
  execute procedure p_exit(-1) returning_values r;
  i = row_count;
  execute procedure note('end');
  suspend;
end`, nil, 0},
	{"a package", `create procedure p (n integer) returns (r integer, s varchar(100), k integer) as
begin
  execute procedure pk.run(n) returning_values r, s;
  k = pk.pub(n) - pk.pub();
  suspend;
end`, []string{"6"}, 0},
	{"a private function that calls itself", `create procedure p returns (r bigint) as
begin
  r = pk.fact(6);
  suspend;
end`, nil, 4},
	{"private functions that call each other", `create procedure p returns (r integer) as
begin
  r = pk.circle(5);
  suspend;
end`, nil, 4},
	{"rows of a procedure", `create procedure p returns (i integer, s varchar(100), n integer) as
declare k integer = 2;
begin
  for select i, s from p_rows(3, 1) into :i, :s do
  begin
    n = row_count;
    execute procedure note('body ' || i);
    suspend;
  end
  n = row_count;
  suspend;
  for select r.i * 10, upper(r.s) || f_log(r.i) from p_rows(f_log(2)) as r where r.i > :k into i, s do
  begin
    k = k + 1;
    suspend;
  end
  for select p_rows.i, (select count(*) from log) from p_rows(4, 1) where p_rows.i <> 2 into i, n do
  begin
    if (i = 3) then leave;
    if (i = 1) then continue;
    s = 'never';
  end
  suspend;
  for select i from p_rows(0) into i do s = 'never';
  n = row_count;
  suspend;
end`, nil, 0},
	{"a query of one row", `create procedure p returns (i integer, s varchar(100), n integer) as
begin
  select i, s from p_rows(3, 1) where i = 2 into i, s;
  n = row_count;
  suspend;
  select i, s from p_rows(3, 1) where i = 7 into i, s;
  n = row_count;
  suspend;
  select id from pk.goods(5) into i;
  select id from pk.goods into n;
  suspend;
end`, nil, 0},
	{"loops in loops", `create procedure p returns (i integer, j integer) as
declare procedure pairs(n integer) returns (a integer, b integer) as
begin
  for select i from p_rows(:n, 1) into a do
    for select i from p_rows(:a, 1) into b do suspend;
end
begin
  for select a, b from pairs(3) into i, j do
  begin
    if (j = 2) then insert into log values (500, 'two');
    suspend;
  end
  for select count(*), max(i) from p_rows(3) into i, j do suspend;
  for select first 1 i from p_rows(3) order by i desc into i do suspend;
end`, nil, 0},
	{"two rows for one", `create procedure p returns (i integer) as
begin
  select i from p_rows(3, 1) into i;
  suspend;
end`, nil, 0},
	{"rows of a table changed by the body", `create procedure p returns (id integer, n integer) as
begin
  for select id from p_goods into id do
  begin
    insert into log values (:id, 'x');
    update goods set price = price + 1 where id = :id + 1;
    select count(*) from log into n;
    suspend;
  end
end`, nil, 0},
	{"a procedure in turns with the body", `create procedure p returns (n integer, s varchar(100)) as
declare i integer;
begin
  s = '';
  for select i from p_rows(4, 1) into i do
  begin
    execute procedure note('body ' || i);
    n = row_count;
    s = s || ' ' || n;
    update goods set price = price + 1;
    s = s || '/' || row_count;
  end
  s = s || ' end ' || row_count;
  for select id from goods into i do
  begin
    s = s || ' ' || row_count;
    update goods set price = price + 1;
  end
  s = s || ' end ' || row_count;
  for select i from p_rows(4, 1) into i do
  begin
    s = s || ' ' || row_count;
    if (i = 2) then update goods set price = 0 where 1 = 0;
    if (i = 3) then select id from goods where id = 1 into n;
  end
  s = s || ' end ' || row_count;
  for select i from p_rows(3, 1) into i do
  begin
    for select id from goods into n do n = 0;
    s = s || ' ' || row_count;
  end
  s = s || ' end ' || row_count;
  suspend;
  for select i from p_rows(4, 1) order by i desc into i do
  begin
    execute procedure note('sorted ' || i);
    if (i = 3) then leave;
  end
end`, nil, 0},
	{"exit from a loop", `create procedure p returns (i integer) as
begin
  for select i from p_rows(9, 1) into i do
  begin
    suspend;
    if (i = 2) then exit;
  end
end`, nil, 0},
	{"an error in the query of a row", `create procedure p returns (i integer) as
begin
  for select 10 / (2 - i) from p_rows(3, 1) into i do suspend;
end`, nil, 0},
	{"an error deep in calls", `create procedure p returns (n integer) as
begin
  execute procedure p_fail(3);
  suspend;
end`, nil, 0},
	{"an argument that is NULL", `create procedure p returns (n integer) as
begin
  execute procedure p_rows(1, null) returning_values n, n;
  suspend;
end`, nil, 0},
	{"an argument of a wrong type", `create procedure p returns (n integer) as
begin
  n = f_log('abc');
  suspend;
end`, nil, 0},
	{"a value too big for the variable", `create procedure p returns (n smallint) as
begin
  n = f_log(100000);
  suspend;
end`, nil, 0},
	{"subroutines that share names", `create procedure p returns (r integer, x integer) as
declare function inc(y integer) returns integer as
begin
  x = x + y;
  return x;
end
declare function twice(x integer) returns integer as
begin
  return inc(x) + inc(x);
end
declare function fact(n integer) returns integer as
begin
  return case when n < 2 then 1 else n * fact(n - 1) end;
end
declare function fact2(n integer) returns integer as
begin
  if (n < 2) then return 1;
  return n * fact2(n - 1);
end
begin
  x = 1;
  r = twice(5) + fact(4) + fact2(5);
  suspend;
end`, nil, 5},
}

// stored is a library of the routines of the samples.
type stored map[string][]string

func library(t *testing.T) stored {
	t.Helper()
	lib := stored{}
	for _, src := range append(schema[:len(schema):len(schema)], routines...) {
		if u, err := psql.Parse(src); err == nil {
			key := strings.TrimPrefix(unitID(u.Kind, u.Name.Name), "PROCEDURE ")
			if u.Kind == psql.Package || u.Kind == psql.PackageBody {
				key = u.Name.Name
			}
			lib[key] = append(lib[key], src)
		}
	}
	return lib
}

func (l stored) Routine(kind psql.Kind, name string) (string, error) {
	if src := l[strings.TrimPrefix(unitID(kind, name), "PROCEDURE ")]; src != nil {
		return src[0], nil
	}
	return "", nil
}

func (l stored) Package(name string) (header, body string, err error) {
	if src := l[name]; len(src) == 2 {
		return src[0], src[1], nil
	}
	return "", "", nil
}

func (stored) HasRelation(name string) bool { return name == "GOODS" || name == "LOG" }

func names(st State) []string {
	out := make([]string, 0, len(st.Frames))
	for _, f := range st.Frames {
		out = append(out, f.Name)
	}
	return out
}

func TestIntoAndOut(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		conn := stand(t, srv)
		src := `create procedure p returns (r integer) as
declare s varchar(100);
begin
  r = f_log(1) + pk.pub(2);
  execute procedure pk.run(1) returning_values r, s;
end`
		s := start(t, conn, src)
		st := run(t, s, Command{Mode: Into})
		assert.Equal(t, []string{"F_LOG", "P"}, names(st))
		assert.Equal(t, 3, st.Frames[0].At.Start.Line)
		assert.EqualValues(t, 1, value(t, st, "A"))
		st = run(t, s, Command{Mode: Into})
		assert.Equal(t, []string{"NOTE", "F_LOG", "P"}, names(st))
		st = run(t, s, Command{Mode: Out})
		assert.Equal(t, []string{"F_LOG", "P"}, names(st))
		assert.Equal(t, 4, st.Frames[0].At.Start.Line)
		st = run(t, s, Command{Mode: Out})
		assert.Equal(t, []string{"P"}, names(st))
		require.NotNil(t, st.Returned)
		assert.Equal(t, "F_LOG", st.Returned.Name)
		assert.EqualValues(t, 2, st.Returned.Value)
		assert.Equal(t, 4, st.Frames[0].At.Start.Line, "the sum is still to finish")

		// The other call of the statement, in a package: its private calls
		// are made as a whole by a step.
		st = run(t, s, Command{Mode: Into})
		assert.Equal(t, []string{"PK.PUB", "P"}, names(st))
		assert.Equal(t, "PACKAGE BODY PK", st.Frames[0].Unit)
		text, lines, ok := s.Source(st.Frames[0].Unit)
		require.True(t, ok)
		assert.Contains(t, text, "package body pk")
		assert.Contains(t, lines, st.Frames[0].At.Start.Line)
		run(t, s, Command{Mode: Step})
		st = run(t, s, Command{Mode: Step})
		assert.Equal(t, []string{"P"}, names(st))
		st = run(t, s, Command{Mode: Step})
		assert.EqualValues(t, 23, value(t, st, "R"))
		assert.Equal(t, 5, st.Frames[0].At.Start.Line)

		// A breakpoint further in is reached by a step over the call.
		at := Breakpoint{Unit: "PROCEDURE NOTE", Line: 5}
		st = run(t, s, Command{Mode: Step, Breakpoints: []Breakpoint{at}})
		assert.Equal(t, []string{"NOTE", "PK.REMEMBER", "PK.RUN", "P"}, names(st))
		assert.Equal(t, 5, st.Frames[0].At.Start.Line)
		st = run(t, s, Command{Mode: Continue})
		assert.Equal(t, Finished, st.Status, st.Error)
	})
}

// TestIntoCursor: the procedure and the body of the loop go in turns.
func TestIntoCursor(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		conn := stand(t, srv)
		s := start(t, conn, `create procedure p returns (n integer) as
declare i integer;
begin
  for select i from p_rows(2, 1) where i > 0 into i do
    n = i;
  for select max(i) from p_rows(2, 1) into i do
    n = -i;
end`)
		step := func(mode Mode, line int, frames ...string) State {
			t.Helper()
			st := run(t, s, Command{Mode: mode})
			require.Equal(t, frames, names(st))
			assert.Equal(t, line, st.Frames[0].At.Start.Line)
			return st
		}
		step(Into, 3, "P_ROWS", "P")
		st := step(Out, 5, "P")
		assert.EqualValues(t, 1, value(t, st, "I"))
		step(Step, 4, "P")
		step(Into, 9, "P_ROWS", "P") // on after SUSPEND
		step(Out, 5, "P")
		step(Step, 4, "P")
		step(Step, 6, "P") // no more rows
		st = step(Into, 7, "P")
		assert.Contains(t, st.Note, "P_ROWS")
		assert.EqualValues(t, 2, value(t, st, "N"))
	})
}

// TestCancelInCall: a canceled call leaves the routine where it was.
func TestCancelInCall(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		conn := stand(t, srv)
		s := start(t, conn, "create procedure p as begin execute procedure p_spin; end")
		run(t, s, Command{Mode: Into})
		time.AfterFunc(300*time.Millisecond, s.Cancel)
		st := run(t, s, Command{Mode: Out})
		assert.True(t, st.Interrupted)
		assert.Equal(t, []string{"P_SPIN", "P"}, names(st))
		st = run(t, s, Command{Mode: Step})
		assert.Equal(t, Paused, st.Status, st.Error)
	})
}

// TestRoutinesAsPrograms: functions and routines of a package from the start,
// private ones too; those the server runs only through a public one.
func TestRoutinesAsPrograms(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		pack   bool
		kind   psql.Kind
		args   []string
		server string // the call on the server
		want   [][]any
	}{
		{name: "F_LOG", kind: psql.Function, args: []string{"4"}, server: "select f_log(cast(? as integer)) from rdb$database"},
		{name: "F_LOG", kind: psql.Function, args: []string{"NULL"}, server: "select f_log(cast(? as integer)) from rdb$database"},
		{name: "F_LOG", kind: psql.Function, server: "select f_log() from rdb$database"},
		{name: "F_NOTHING", kind: psql.Function, server: "select f_nothing() from rdb$database"},
		{name: "F_FACT", kind: psql.Function, args: []string{"5"}, server: "select f_fact(cast(? as integer)) from rdb$database"},
		{name: "PUB", pack: true, kind: psql.Function, server: "select pk.pub() from rdb$database"},
		{name: "RUN", pack: true, kind: psql.Procedure, args: []string{"6"}, server: "execute block (n integer = ?) returns (r integer, s varchar(100)) as begin execute procedure pk.run(n) returning_values r, s; end"},
		{name: "GOODS", pack: true, kind: psql.Procedure, server: "select * from pk.goods"},
		{name: "PRIV", pack: true, kind: psql.Function, args: []string{"3"}, want: [][]any{{int64(30)}}},
		{name: "LIST", pack: true, kind: psql.Procedure, args: []string{"2"}, want: [][]any{{int64(1)}, {int64(2)}}},
	}
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		for _, tt := range tests {
			conn := stand(t, srv)
			lib := library(t)
			var p *Program
			var err error
			if tt.pack {
				p, err = LoadMember(lib["PK"][0], lib["PK"][1], tt.kind, tt.name)
			} else {
				var src string
				src, err = lib.Routine(tt.kind, tt.name)
				require.NoError(t, err)
				p, err = Load(src)
			}
			require.NoError(t, err)
			for _, mode := range []Mode{Continue, Into} {
				got := outcomeOf(t, conn, p, tt.args, mode)
				if tt.server == "" {
					assert.Equal(t, tt.want, got.rows, tt.name)
					continue
				}
				assert.Equal(t, onServer(t, conn, tt.server, tt.args), got, "%s %s", tt.name, mode)
			}
		}
	})
}
