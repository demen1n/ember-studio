package stepper

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/psql"
)

func TestLoad(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, src, err string }{
		{"a function", "create function f returns integer as begin return 1; end", errKind.Error()},
		{"no body", "create procedure p external name 'a!b' engine java", errKind.Error()},
		{"a block parameter without a value", "execute block (a integer) as begin end", "параметру A блока нужно значение"},
		{"unknown statement", "create procedure p as\nbegin\n  frobnicate;\nend", "строка 3, столбец 3: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := Load(tt.src)
			require.ErrorContains(t, err, tt.err)
		})
	}
}

func TestParams(t *testing.T) {
	t.Parallel()
	p, err := Load(`execute block (a integer = ?, "b" d_id not null = :x, c date = :X, d type of column t.a = ?) as begin end`)
	require.NoError(t, err)
	assert.True(t, p.IsBlock())
	assert.Equal(t, []Param{
		{Arg: "1", Name: "A", Type: "integer"},
		{Arg: "X", Name: "b", Type: "d_id NOT NULL"},
		{Arg: "X", Name: "C", Type: "date"},
		{Arg: "2", Name: "D", Type: "type of column t.a"},
	}, p.Params())
}

func TestBlockText(t *testing.T) {
	t.Parallel()
	p, err := Load(`create procedure p (a d_id) returns (s varchar(10) character set utf8 not null collate unicode) as
declare "a" type of column t.a;
begin
  s = a || "a" || row_count;
end`)
	require.NoError(t, err)
	sc := newScope(p.unit, p.routine, nil)
	b, err := sc.block(p.routine.Body.Statements[0].Range().Of(p.src), targets(p.routine.Body.Statements[0]))
	require.NoError(t, err)
	b.rows = 3
	sc.vars[0].value = int64(7)
	text, args := b.text()
	assert.Equal(t, `EXECUTE BLOCK (DBG$ROW_COUNT_IN BIGINT = ?, DBG$I0 TYPE OF d_id = ?, `+
		`DBG$I1 varchar(10) character set utf8 COLLATE unicode = ?, DBG$I2 type of column t.a = ?)
RETURNS (DBG$O0 varchar(10) character set utf8 COLLATE unicode)
AS
DECLARE a TYPE OF d_id;
DECLARE s varchar(10) character set utf8 COLLATE unicode;
DECLARE "a" type of column t.a;
DECLARE DBG$C0 varchar(10) character set utf8 NOT NULL COLLATE unicode;
BEGIN
a = :DBG$I0;
s = :DBG$I1;
"a" = :DBG$I2;
s = a || "a" || :DBG$ROW_COUNT_IN;
DBG$C0 = s;
DBG$O0 = s;
SUSPEND;
END`, text)
	assert.Equal(t, []any{int64(3), int64(7), nil, nil}, args)
}

func TestRefusal(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, stmt, want string }{
		{"assignment", "n = 1;", ""},
		{"alias like a cursor", "select c.id from goods c into :n;", ""},
		{"column like a cursor", "select g.c from goods g into :n;", ""},
		{"cursor column", "n = c.id;", "курсора C"},
		{"cursor column with a colon", "insert into log values (:c.id);", "курсора C"},
		{"cursor row", "delete from goods where current of c;", "курсора C"},
		{"open", "open c;", "Явные курсоры"},
		{"fetch", "fetch c into n;", "Явные курсоры"},
		{"session", "set role none;", "настройки соединения"},
		{"raise again", "exception;", "без имени"},
		{"unknown variable", "x = 1;", "переменную x"},
		{"autonomous", "in autonomous transaction do n = 1;", ""},
		{"autonomous with a way out", "in autonomous transaction do begin if (n = 1) then exit; end", "SUSPEND, EXIT"},
		{"a loop of its own cursor", "for select id from goods c into :n as cursor c do n = 2;", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p, err := Load("create procedure p as declare n integer; declare c cursor for (select id from goods);\nbegin " + tt.stmt + " end")
			require.NoError(t, err)
			got := newScope(p.unit, p.routine, nil).refusal(p.routine.Body.Statements[0])
			if tt.want == "" {
				assert.Empty(t, got)
				return
			}
			assert.Contains(t, got, tt.want)
		})
	}
}

func TestLastingStatements(t *testing.T) {
	t.Parallel()
	tests := map[string]bool{
		"execute statement 'x';":                                         false,
		"execute statement 'x' with autonomous transaction;":             true,
		"execute statement 'x' on external data source 'h:db';":          true,
		"for execute statement 'x' on external 'h:db' into :n do n = 1;": true,
		"in autonomous transaction do n = 1;":                            true,
		"n = 1;":                                                         false,
	}
	for stmt, want := range tests {
		t.Run(stmt, func(t *testing.T) {
			t.Parallel()
			p, err := Load("create procedure p as declare n integer; begin " + stmt + " end")
			require.NoError(t, err)
			assert.Equal(t, want, lasting(p.routine.Body.Statements[0]) != "")
		})
	}
}

// yes answers every condition with 1 and keeps the code it was given.
type yes struct{ ran []string }

type oneRow struct{ left int }

func (y *yes) query(_ context.Context, text string, _ []any) (rows, error) {
	y.ran = append(y.ran, text)
	return &oneRow{left: 1}, nil
}

func (r *oneRow) next(context.Context) ([]any, error) {
	if r.left == 0 {
		return nil, nil
	}
	r.left--
	return []any{int64(1), nil}, nil
}

func (r *oneRow) types() []string { return []string{"SHORT", "LONG"} }
func (r *oneRow) close()          {}

// TestWalk: which lines run when every condition is true.
func TestWalk(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		body []string // lines
		want []int
	}{
		{"empty", []string{""}, nil},
		{"empty blocks", []string{"begin end", "begin begin end end"}, nil},
		{"leave", []string{"while (1 = 1) do", "begin", "leave;", "end", "suspend;"}, []int{1, 3, 5}},
		{
			"leave of a label",
			[]string{"a: while (1 = 1) do", "while (1 = 1) do", "leave a;", "suspend;"},
			[]int{1, 2, 3, 4},
		},
		{"exit from a loop", []string{"while (1 = 1) do", "if (1 = 1) then", "exit;", "suspend;"}, []int{1, 2, 3}},
		{"else is not run", []string{"if (1 = 1) then", "suspend;", "else", "exit;", "suspend;"}, []int{1, 2, 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p, err := Load("create procedure p as begin " + strings.Join(tt.body, "\n") + " end")
			require.NoError(t, err)
			m := &machine{frame: &frame{scope: newScope(p.unit, p.routine, nil)}, srv: &yes{}, suspend: func([]*variable) {}}
			m.enter(p.routine.Body)
			var got []int
			for m.cur != nil && len(got) < 20 {
				got = append(got, position(p.src, m.cur.Range().Start).Line)
				require.NoError(t, m.step(t.Context(), false))
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPlace(t *testing.T) {
	t.Parallel()
	src := "a\r\nёж𝄞 x = 1;  "
	start := strings.Index(src, "x")
	got := place(src, psql.Span{Start: start, End: len(src)})
	assert.Equal(t, &Place{Start: Position{2, 6}, End: Position{2, 12}}, got)
}
