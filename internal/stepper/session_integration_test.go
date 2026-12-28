//go:build integration

package stepper

import (
	"context"
	"database/sql"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/query"
)

var schema = []string{
	`create domain d_money as numeric(18, 4) default 1.5 check (value is null or value >= 0)`,
	`create domain d_id as integer not null`,
	`create table goods (id integer not null primary key, name varchar(40), price numeric(18, 4))`,
	`create table log (id integer, msg varchar(200))`,
	`create sequence g_log`,
	`create exception e_stop 'stop'`,
	`create procedure p_add (a integer, b integer) returns (c integer) as
begin
  insert into log values (:a, 'p_add');
  c = a + b;
end`,
	`create procedure p_spin as
declare i bigint = 0;
begin
  insert into log values (1, 'p_spin');
  while (i < 100000000000) do i = i + 1;
end`,
	`insert into goods values (1, 'Болт', 10.5)`,
	`insert into goods values (2, 'Гайка', 4.25)`,
	`insert into goods values (3, null, 0.0001)`,
}

func stand(t *testing.T, srv fbtest.Server) *fb.Conn {
	t.Helper()
	conn := fbtest.Open(t.Context(), t, srv, "UTF8")
	fbtest.Exec(t.Context(), t, conn, schema...)
	fbtest.Exec(t.Context(), t, conn, routines...)
	return conn
}

func start(t *testing.T, conn *fb.Conn, src string, args ...string) *Session {
	t.Helper()
	p, err := Load(src)
	require.NoError(t, err)
	s, err := Start(t.Context(), conn, p, library(t), argsOf(p, args))
	require.NoError(t, err)
	t.Cleanup(func() { _ = s.Abort(time.Second) })
	return s
}

// argsOf gives args to the parameters in order; "NULL" is NULL.
func argsOf(p *Program, args []string) map[string]*string {
	out := map[string]*string{}
	for i, a := range args {
		arg := p.Params()[i].Arg
		out[arg] = &a
		if a == "NULL" {
			out[arg] = nil
		}
	}
	return out
}

func run(t *testing.T, s *Session, cmd Command) State {
	t.Helper()
	st, err := s.Run(cmd)
	require.NoError(t, err)
	return st
}

func value(t *testing.T, st State, name string) any {
	t.Helper()
	for _, v := range st.Frames[0].Vars {
		if v.Name == name {
			return v.Value
		}
	}
	require.Fail(t, "no variable "+name)
	return nil
}

type sample struct {
	name  string
	src   string
	args  []string
	since int // server major version
}

// same are procedures that must do under the debugger what they do on the
// server: return the same rows and leave the same tables, or fail the same.
var same = []sample{
	{"types", `create procedure p (n numeric(18, 4), d double precision, f float, s varchar(20), c char(6), dt date,
  tm time, ts timestamp, b boolean, tx blob sub_type text, bi blob sub_type binary, o char(4) character set octets)
returns (r varchar(500), n2 numeric(18, 4), d2 double precision, f2 float, c2 char(6), tm2 time, tx2 blob sub_type text)
as
declare i integer = 2;
begin
  i = i + 1;
  r = n || '|' || d || '|' || s || '|' || c || '|' || dt || '|' || tm || '|' || ts || '|' || b || '|' || tx || '|' || octet_length(bi)
    || '|' || octet_length(o) || '|' || char_length(c) || '|' || i;
  n2 = n / 3; d2 = d / 3; f2 = f; c2 = c; tm2 = tm; tx2 = tx || 'й';
  suspend;
end`, []string{
		"12345678901234.5678", "0.1", "0.1", "ёж", "ab", "2024-02-29", "10:11:12.3456", "2024-02-29 23:59:59.9999",
		"true", "текст", "abc", "wxyz",
	}, 3},
	{"types of FB 4", `create procedure p (a int128, b decfloat(34), c timestamp with time zone, d numeric(38, 10), e time with time zone)
returns (r varchar(500), a2 int128, b2 decfloat(34)) as
declare c2 timestamp with time zone;
declare e2 time with time zone;
begin
  c2 = c;
  e2 = e;
  r = c2 || '|' || d || '|' || extract(timezone_hour from c2) || '|' || e2;
  a2 = a - 1;
  b2 = b * 3;
  suspend;
end`, []string{
		"170141183460469231731687303715884105727", "1.234567890123456789012345678901234", "2024-07-02 03:04:05.1234 Europe/Berlin",
		"1234567890123456789012345678.0123456789", "10:11:12 +05:30",
	}, 4},
	{"no arguments but defaults", `create procedure p (a integer = 5, b type of column goods.price = 2.5) returns (x integer, y d_money, z numeric(18, 4), w integer) as
declare k integer = 10;
declare m d_money;
declare u type of d_money;
begin
  x = k; y = m; z = coalesce(u, -1) + b;
  suspend;
end`, nil, 0},
	{"branches and loops", `create procedure p (n integer) returns (i integer, s varchar(60)) as
declare k integer;
begin
  i = 0;
  outer_loop: while (i < n) do
  begin
    i = i + 1;
    k = 0;
    if (mod(i, 2) = 0) then continue;
    else if (i = 9) then leave;
    while (1 = 1) do
    begin
      k = k + 1;
      if (k > i) then leave;
      if (k = 5) then continue outer_loop;
      if (i = 7) then leave outer_loop;
    end
    s = i || ':' || k;
    suspend;
  end
  if (n < 0) then exit;
  s = 'end';
  suspend;
end`, []string{"20"}, 0},
	{"a loop does not see its rows", `create procedure p returns (id integer, name varchar(40), n integer) as
declare price numeric(18, 4);
begin
  n = 0;
  for select id, name, price from goods order by id into :id, :name, :price do
  begin
    insert into goods values (:id + 100, :name, :price * 2);
    update goods set name = 'x' where id = 2;
    n = n + row_count;
  end
  suspend;
end`, nil, 0},
	{"a loop with SUSPEND sees its rows", `create procedure p returns (id integer, name varchar(40), n integer) as
begin
  n = 0;
  for select id, name from goods into :id, :name do
  begin
    n = n + 1;
    if (id < 1000) then insert into goods values (:id + 500, :name, 0);
    update goods set name = 'x' where id = :id + 1;
    delete from goods where id = 3;
    suspend;
  end
end`, nil, 0},
	{"NOT NULL in a loop with SUSPEND", `create procedure p returns (id integer) as
declare name varchar(40) not null = '';
begin
  for select id, name from goods order by id into :id, :name do suspend;
end`, nil, 0},
	{"natural order", `create procedure p returns (n integer) as
declare id integer;
begin
  n = 0;
  for select id from goods into :id do begin insert into goods values (:id + 100, 'a', 1); n = n + 1; end
  for execute statement ('select id from goods where id > ?') (100) into :id do n = n + id;
  suspend;
end`, nil, 0},
	{"SQL", `create procedure p returns (id integer, name varchar(40), c integer, rc integer) as
declare nn d_id;
begin
  id = 7;
  select id, name from goods where id = -1 into :id, :name;
  rc = row_count;
  suspend;
  select id from goods where id = -1 into :nn;
  select max(id) from goods into :nn;
  update goods set price = price + 1 where id <= :nn;
  rc = row_count;
  suspend;
  insert into goods (id, name) values (50, 'Шайба') returning id, name into :id, :name;
  execute procedure p_add(:id, 2) returning_values :c;
  delete from goods where id = 1;
  execute statement ('update goods set name = :n where id = 3') (n := 'з');
  execute statement 'select count(*) from goods' into :rc;
  suspend;
end`, nil, 0},
	{"names", `create procedure p ("Имя" varchar(20), id integer) returns ("Select" varchar(40)) as
declare name varchar(40);
begin
  select name from goods where goods.id = :id into :name;
  "Select" = "Имя" || name; -- comment
  suspend;
end`, []string{"Б-", "1"}, 0},
	{"subroutines", `create procedure p returns (r integer) as
declare procedure put(x integer) as
begin
  insert into log values (:x, 'put');
end
declare function twice(x integer) returns integer as
begin
  return x * 2;
end
begin
  r = twice(4);
  if (twice(r) > 10) then execute procedure put(r);
  suspend;
end`, nil, 3},
	{"a subroutine declared ahead", `create procedure p returns (r integer) as
declare function odd(n integer) returns integer;
declare k integer = 2;
declare function even(n integer) returns integer as
begin
  return iif(n = 0, 1, odd(n - 1));
end
declare function odd(n integer) returns integer as
begin
  if (n = 0) then return 0;
  return even(n - 1);
end
begin
  r = even(k) * 10 + odd(5);
  suspend;
end`, nil, 4},
	{"subroutines that change outer variables", `create procedure p returns (r integer) as
declare total integer = 1;
declare procedure bump as
begin
  total = total + 10;
end
begin
  execute procedure bump;
  execute procedure bump;
  r = total;
  suspend;
end`, nil, 5},
	{"big strings", `create procedure p returns (n integer) as
declare a varchar(8000) = 'a';
declare b varchar(8000) = 'b';
declare c varchar(8000) = 'c';
declare d varchar(8000) = 'd';
begin
  a = rpad(a, 8000, 'й') || '';
  b = substring(a || b || c || d from 1 for 8000);
  select :a, :b, :c, :d from rdb$database into :d, :c, :b, :a;
  n = char_length(a) + char_length(b) + char_length(c) + char_length(d);
  suspend;
end`, nil, 0},
	{"exception", `create procedure p returns (n integer) as
begin
  n = 1;
  suspend;
  exception e_stop 'n = ' || n;
end`, nil, 0},
	{"NOT NULL", `create procedure p returns (n integer) as
declare k integer not null = 1;
begin
  k = null;
  suspend;
end`, nil, 0},
	{"CHECK of a domain", `create procedure p returns (n d_money) as
begin
  select -price from goods where id = 1 into :n;
  suspend;
end`, nil, 0},
	{"bad argument", `create procedure p (n d_id) returns (r integer) as
begin
  r = n;
  suspend;
end`, []string{"NULL"}, 0},
	{"an error after some rows", `create procedure p returns (n numeric(18, 4)) as
declare id integer;
begin
  for select id, 10 / (3 - id) from goods order by id into :id, :n do suspend;
end`, nil, 0},
}

func TestSameAsServer(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		for _, tt := range slices.Concat(same, calls) {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()
				if srv.Major < tt.since {
					t.Skip("not in this version")
				}
				conn := stand(t, srv)
				fbtest.Exec(t.Context(), t, conn, tt.src)
				want := onServer(t, conn, callOf(tt.args), tt.args)
				assert.Equal(t, want, debugged(t, conn, tt.src, tt.args, Continue))
				assert.Equal(t, want, debugged(t, conn, tt.src, tt.args, Into), "into every call")

				block, ok := asBlock(t, tt.src)
				if !ok {
					return
				}
				want = onServer(t, conn, block, tt.args)
				assert.Equal(t, want, debugged(t, conn, block, tt.args, Into), "as a block")
			})
		}
	})
}

// asBlock makes a procedure of the samples an EXECUTE BLOCK. Its parameters
// have no defaults: a sample with some is not ok.
func asBlock(t *testing.T, src string) (block string, ok bool) {
	t.Helper()
	p, err := Load(src)
	require.NoError(t, err)
	for _, in := range slices.Backward(p.routine.In) {
		if !in.Default.Empty() {
			return "", false
		}
		src = src[:in.End] + " = ?" + src[in.End:]
	}
	rest, ok := strings.CutPrefix(src, "create procedure p")
	require.True(t, ok)
	return "execute block" + rest, true
}

func callOf(args []string) string {
	if len(args) == 0 {
		return "select * from p"
	}
	return "select * from p(" + strings.TrimSuffix(strings.Repeat("?, ", len(args)), ", ") + ")"
}

// outcome is what a procedure did.
type outcome struct {
	rows   [][]any
	err    string
	tables [][]any
}

// serverLine is a place that only the server names: the debugger shows it.
var serverLine = regexp.MustCompile(`(?m)^At (procedure '|block line).*$`)

func onServer(t *testing.T, conn *fb.Conn, call string, args []string) outcome {
	t.Helper()
	tx, err := conn.BeginTx(t.Context())
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	vals := []any{}
	for _, a := range args {
		if a == "NULL" {
			vals = append(vals, nil)
			continue
		}
		vals = append(vals, a)
	}
	var out outcome
	out.rows, err = read(t.Context(), tx, call, vals...)
	if err != nil {
		se, ok := fb.AsServerError(err)
		require.True(t, ok, err)
		out.err = strings.TrimSpace(serverLine.ReplaceAllString(se.Message, ""))
		return out
	}
	out.tables = tables(t, tx)
	return out
}

func debugged(t *testing.T, conn *fb.Conn, src string, args []string, mode Mode) outcome {
	t.Helper()
	p, err := Load(src)
	require.NoError(t, err)
	return outcomeOf(t, conn, p, args, mode)
}

func outcomeOf(t *testing.T, conn *fb.Conn, p *Program, args []string, mode Mode) outcome {
	t.Helper()
	s, err := Start(t.Context(), conn, p, library(t), argsOf(p, args))
	if err != nil {
		return outcome{err: err.Error()}
	}
	defer func() { require.NoError(t, s.Abort(time.Second)) }()
	st := run(t, s, Command{Mode: mode})
	rows := st.Rows
	for ; st.Status == Paused && st.Refusal == "" && len(rows) < 1000; rows = append(rows, st.Rows...) {
		st = run(t, s, Command{Mode: mode})
	}
	st.Rows = rows
	require.Empty(t, st.Refusal)
	out := outcome{rows: st.Rows, err: strings.TrimSpace(serverLine.ReplaceAllString(st.Error, ""))}
	if len(out.rows) == 0 {
		out.rows = nil
	}
	if st.Status == Failed {
		out.rows = nil // the driver gives none before an error
		return out
	}
	require.Equal(t, Finished, st.Status)
	out.tables = tables(t, s.tx)
	return out
}

func tables(t *testing.T, tx *sql.Tx) [][]any {
	t.Helper()
	var out [][]any
	for _, q := range []string{"select * from goods order by id", "select * from log order by id, msg"} {
		rows, err := read(t.Context(), tx, q)
		require.NoError(t, err)
		out = append(out, rows...)
	}
	return out
}

func read(ctx context.Context, tx *sql.Tx, q string, args ...any) ([][]any, error) {
	srv := &txServer{ctx: ctx, tx: tx, stmts: map[string]*sql.Stmt{}}
	rs, err := srv.query(ctx, q, args)
	if err != nil {
		return nil, err
	}
	defer rs.close()
	var out [][]any
	for {
		row, err := rs.next(ctx)
		if err != nil || row == nil {
			return out, err
		}
		for i := range row {
			row[i] = query.Cell(row[i], rs.types()[i])
		}
		out = append(out, row)
	}
}

func TestSteps(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		conn := stand(t, srv)
		src := `create procedure p returns (id integer) as
declare n integer = 0;
begin
  for select id from goods order by id into :id do
  begin
    n = n + id;
    suspend;
  end
  if (n > 5) then
    n = -1;
end`
		p, err := Load(src)
		require.NoError(t, err)
		assert.Equal(t, []int{4, 6, 7, 9, 10}, p.Lines())
		s := start(t, conn, src)

		var lines []int
		for st := s.State(); st.Status == Paused; st = run(t, s, Command{Mode: Step}) {
			lines = append(lines, st.Frames[0].At.Start.Line)
		}
		assert.Equal(t, []int{4, 6, 7, 4, 6, 7, 4, 6, 7, 4, 9, 10}, lines)
		st := s.State()
		assert.Equal(t, 3, st.Suspended)
		assert.EqualValues(t, -1, value(t, st, "N"))
		_, err = s.Run(Command{Mode: Step})
		require.ErrorIs(t, err, ErrOver)

		s = start(t, conn, src)
		st = run(t, s, Command{Mode: Continue, Breakpoints: []Breakpoint{{Line: 7}}})
		assert.Equal(t, 7, st.Frames[0].At.Start.Line)
		assert.EqualValues(t, 1, value(t, st, "N"))
		st = run(t, s, Command{Mode: Continue, Breakpoints: []Breakpoint{{Line: 7}}})
		assert.EqualValues(t, 3, value(t, st, "N"))
		assert.Equal(t, [][]any{{int64(1)}}, st.Rows)
		assert.Equal(t, Finished, run(t, s, Command{Mode: Continue}).Status)
	})
}

// TestBlockIsCompiledFirst: a mistake of the last line shows before the first
// one runs.
func TestBlockIsCompiledFirst(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		conn := stand(t, srv)
		p, err := Load("execute block (a integer = :id) as\nbegin\n  a = a + 1;\n  update goods set nosuch = 1;\nend")
		require.NoError(t, err)
		_, err = Start(t.Context(), conn, p, nil, map[string]*string{"ID": nil})
		require.ErrorContains(t, err, "NOSUCH")
		require.ErrorContains(t, err, "line 4")
	})
}

func TestEnd(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		conn := stand(t, srv)
		src := `create procedure p as begin insert into log values (1, 'p'); insert into log values (2, 'p'); end`
		count := func() (n int) {
			tx, err := conn.BeginTx(t.Context())
			require.NoError(t, err)
			defer func() { _ = tx.Rollback() }()
			require.NoError(t, tx.QueryRowContext(t.Context(), "select count(*) from log").Scan(&n))
			return n
		}
		s := start(t, conn, src)
		run(t, s, Command{Mode: Step})
		require.ErrorIs(t, s.Commit(), ErrNotDone)
		require.NoError(t, s.Abort(time.Second))
		assert.Zero(t, count())

		s = start(t, conn, src)
		run(t, s, Command{Mode: Continue})
		require.NoError(t, s.Commit())
		assert.Equal(t, 2, count())
		_, err := s.Run(Command{Mode: Step})
		require.ErrorIs(t, err, ErrOver)
	})
}

// TestCancel: a canceled statement leaves nothing and may run again.
func TestCancel(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		conn := stand(t, srv)
		s := start(t, conn, `create procedure p returns (n integer) as
begin
  insert into log values (0, 'p');
  execute procedure p_spin;
end`)
		run(t, s, Command{Mode: Step})
		for range 2 {
			time.AfterFunc(300*time.Millisecond, s.Cancel)
			st := run(t, s, Command{Mode: Step})
			assert.True(t, st.Interrupted)
			assert.Equal(t, Paused, st.Status, st.Error)
			assert.Equal(t, 4, st.Frames[0].At.Start.Line)
			log, err := read(t.Context(), s.tx, "select msg from log")
			require.NoError(t, err)
			assert.Equal(t, [][]any{{"p"}}, log)
		}

		s = start(t, conn, `create procedure p as declare i integer = 0; begin while (1 = 1) do i = i + 1; end`)
		time.AfterFunc(300*time.Millisecond, s.Cancel)
		st := run(t, s, Command{Mode: Continue})
		assert.True(t, st.Interrupted)
		assert.Equal(t, Paused, st.Status, st.Error)
	})
}

func TestLasting(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		conn := stand(t, srv)
		s := start(t, conn, `create procedure p returns (n integer) as
begin
  in autonomous transaction do
  begin
    insert into log values (1, 'own');
    n = row_count + 4; -- 5
  end
  n = n + 1;
end`)
		st := run(t, s, Command{Mode: Continue})
		assert.NotEmpty(t, st.Lasting)
		assert.Equal(t, 3, st.Frames[0].At.Start.Line)
		st = run(t, s, Command{Mode: Continue, Lasting: true})
		assert.Equal(t, Finished, st.Status, st.Error)
		assert.EqualValues(t, 6, value(t, st, "N"), "ROW_COUNT inside is that of the INSERT")
		require.NoError(t, s.Abort(time.Second))
		tx, err := conn.BeginTx(t.Context())
		require.NoError(t, err)
		defer func() { _ = tx.Rollback() }()
		log, err := read(t.Context(), tx, "select msg from log")
		require.NoError(t, err)
		assert.Equal(t, [][]any{{"own"}}, log)
	})
}

// TestManyRows: a loop longer than what is read before its body.
func TestManyRows(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		conn := stand(t, srv)
		s := start(t, conn, `create procedure p returns (n integer) as
declare i integer;
begin
  n = 0;
  for select a.rdb$type from rdb$types a, rdb$types b, rdb$types c into :i do
  begin
    n = n + 1;
    if (n = 3) then leave;
  end
  n = -n;
end`)
		run(t, s, Command{Mode: Step})
		st := run(t, s, Command{Mode: Step})
		assert.True(t, st.Late)
		st = run(t, s, Command{Mode: Continue})
		assert.Equal(t, Finished, st.Status, st.Error)
		assert.EqualValues(t, -3, value(t, st, "N"))
	})
}

// TestCharset: names and values go through a connection of one byte a letter.
func TestCharset(t *testing.T) {
	t.Parallel()
	fbtest.Each(t, func(t *testing.T, srv fbtest.Server) {
		conn := fbtest.Open(t.Context(), t, srv, "WIN1251")
		src := `create procedure p ("Имя" varchar(20)) returns (r varchar(40), n integer) as
begin
  r = "Имя" || 'ёж';
  n = octet_length(r);
end`
		st := run(t, start(t, conn, src, "Щука "), Command{Mode: Continue})
		assert.Equal(t, Finished, st.Status, st.Error)
		assert.Equal(t, "Щука ёж", value(t, st, "R"))
		assert.EqualValues(t, 7, value(t, st, "N"))
	})
}
