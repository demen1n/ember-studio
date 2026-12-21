package sqlparse

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLex(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		src  string
		want []Kind
	}{
		{"words", "select a", []Kind{Ident, Space, Ident}},
		{"string with quote", "'it''s'", []Kind{String}},
		{"quoted ident", `"My ""Table"""`, []Kind{QuotedIdent}},
		{"alt string", "q'{a ' b}'", []Kind{String}},
		{"hex string", "x'AB'", []Kind{String}},
		{"line comment", "-- hi\nx", []Kind{Comment, Space, Ident}},
		{"block comment", "/* ; */x", []Kind{Comment, Ident}},
		{"params", ":id ?", []Kind{NamedParam, Space, Placeholder}},
		{"numbers", "1.5e3 0xFF .5", []Kind{Number, Space, Number, Space, Number}},
		{"operators", "a||b<>c", []Kind{Ident, Punct, Ident, Punct, Ident}},
		{"cyrillic ident", "имя_1", []Kind{Ident}},
		{"unterminated", "'abc", []Kind{String}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []Kind
			for _, tok := range Lex(tt.src) {
				got = append(got, tok.Kind)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSplit(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{"two", "select 1 from rdb$database;\nselect 2 from rdb$database", []string{"select 1 from rdb$database", "select 2 from rdb$database"}},
		{"semicolon in string", "select ';' from t; x", []string{"select ';' from t", "x"}},
		{"semicolon in comment", "a /* ; */ b; -- ;\nc", []string{"a /* ; */ b", "c"}},
		{"empty statements", ";; a ;;", []string{"a"}},
		{
			"execute block",
			"execute block returns (n int) as declare x int; begin n = 1; suspend; end; select 1 from t",
			[]string{"execute block returns (n int) as declare x int; begin n = 1; suspend; end", "select 1 from t"},
		},
		{
			"subroutines",
			"execute block returns (n int) as declare procedure p (a int) as begin end declare function f (a int) returns int as declare t int; begin t = a; return t; end declare procedure fwd (a int); begin n = f(1); end; select 1 from t",
			[]string{"execute block returns (n int) as declare procedure p (a int) as begin end declare function f (a int) returns int as declare t int; begin t = a; return t; end declare procedure fwd (a int); begin n = f(1); end", "select 1 from t"},
		},
		{
			"subroutine with case",
			"create procedure p as declare function f returns int as begin return case when 1 = 1 then 1 end; end declare x int; begin x = f(); end; select 2 from t",
			[]string{"create procedure p as declare function f returns int as begin return case when 1 = 1 then 1 end; end declare x int; begin x = f(); end", "select 2 from t"},
		},
		{
			"package body",
			"create package body pk as begin procedure p1 as declare v int; begin v = 1; end function f1 returns int as begin return 1; end end; select 3 from t",
			[]string{"create package body pk as begin procedure p1 as declare v int; begin v = 1; end function f1 returns int as begin return 1; end end", "select 3 from t"},
		},
		{
			"procedure with case and nested blocks",
			"create or alter procedure p as declare v int = 1; begin v = case when v = 1 then 2 end; if (v = 2) then begin v = 3; end end;\ncommit",
			[]string{"create or alter procedure p as declare v int = 1; begin v = case when v = 1 then 2 end; if (v = 2) then begin v = 3; end end", "commit"},
		},
		{
			"package header",
			"create package pk as begin procedure p; function f returns int; end; x",
			[]string{"create package pk as begin procedure p; function f returns int; end", "x"},
		},
		{"create table is not psql", "create table t (a int); create view v as select 1 x from t; y", []string{"create table t (a int)", "create view v as select 1 x from t", "y"}},
		{"trailing comment", "select 1 from t -- done", []string{"select 1 from t"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, s := range Split(tt.src) {
				assert.Equal(t, s.Text, tt.src[s.Start:s.End])
				got = append(got, s.Text)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestStatementAt(t *testing.T) {
	t.Parallel()
	src := "select 1 from t;\n\nselect 2 from t;  -- c\n\nselect 3 from t"
	tests := []struct {
		name   string
		offset int
		want   string
	}{
		{"start", 0, "select 1 from t"},
		{"inside", 5, "select 1 from t"},
		{"after semicolon", 16, "select 1 from t"},
		{"blank line between", 17, "select 1 from t"},
		{"second", 20, "select 2 from t"},
		{"after comment", 40, "select 2 from t"},
		{"end", len(src), "select 3 from t"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := StatementAt(src, tt.offset)
			assert.True(t, ok)
			assert.Equal(t, tt.want, got.Text)
		})
	}

	_, ok := StatementAt("  -- nothing\n", 3)
	assert.False(t, ok)
}

func TestPrepare(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		stmt   string
		sql    string
		params []string
		args   []int
	}{
		{"none", "select 1 from t", "select 1 from t", nil, nil},
		{"named", "select * from t where a = :id and b = :Name or c = :ID", "select * from t where a = ?   and b = ?     or c = ?  ", []string{"ID", "NAME"}, []int{0, 1, 0}},
		{"positional", "insert into t values (?, ?)", "insert into t values (?, ?)", []string{"1", "2"}, []int{0, 1}},
		{"not in strings", "select ':x', \":y\" from t where a = :z", "select ':x', \":y\" from t where a = ? ", []string{"Z"}, []int{0}},
		{"psql variables", "execute block (a int = ?) as declare x int; begin x = :a; end", "execute block (a int = ?) as declare x int; begin x = :a; end", []string{"1"}, []int{0}},
		{"block inputs", "execute block (a numeric(18, 2) = :a, b int = ?)\nreturns (r int) as begin r = :a + :b; suspend; end", "execute block (a numeric(18, 2) = ? , b int = ?)\nreturns (r int) as begin r = :a + :b; suspend; end", []string{"A", "1"}, []int{0, 1}},
		{"block inputs after a comment", "/* p */ EXECUTE /* x */ BLOCK(id int = :Id) as begin end", "/* p */ EXECUTE /* x */ BLOCK(id int = ?  ) as begin end", []string{"ID"}, []int{0}},
		{"block without inputs", "execute block returns (x int) as begin x = :y; end", "execute block returns (x int) as begin x = :y; end", nil, nil},
		{"unclosed block inputs", "execute block (a int = :a", "execute block (a int = :a", nil, nil},
		{"procedure", "create procedure p (a int) as begin a = :a; end", "create procedure p (a int) as begin a = :a; end", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := Prepare(tt.stmt)
			assert.Equal(t, tt.sql, p.SQL)
			assert.Len(t, p.SQL, len(tt.stmt))
			assert.Equal(t, tt.params, p.Params)
			assert.Equal(t, tt.args, p.Args)
		})
	}
}

func TestClassify(t *testing.T) {
	t.Parallel()
	tests := []struct {
		stmt   string
		action Action
		ddl    bool
	}{
		{"select 1 from t", Query, false},
		{"set time zone 'Europe/Moscow'", Exec, false},
		{"set time on", Rejected, false},
		{"  -- c\n WITH x AS (select 1 a from t) select * from x", Query, false},
		{"insert into t values (1)", Exec, false},
		{"insert into t (a) values (1) returning id", Query, false},
		{"update t set a = (select max(b) from u returning_x)", Exec, false},
		{"execute procedure p", Query, false},
		{"execute block as begin end", Exec, false},
		{"execute block returns (n int) as begin suspend; end", Query, false},
		{"create table t (a int)", Exec, true},
		{"comment on table t is 'x'", Exec, true},
		{"set generator g to 1", Exec, true},
		{"set term ^ ;", Rejected, false},
		{"set transaction read only", Rejected, false},
		{"show tables", Rejected, false},
		{"commit", Commit, false},
		{"commit work", Commit, false},
		{"commit retaining", Exec, false},
		{"rollback", Rollback, false},
		{"rollback to savepoint s", Exec, false},
		{"create procedure p returns (x int) as begin x = 1; suspend; end", Exec, true},
	}
	for _, tt := range tests {
		t.Run(tt.stmt, func(t *testing.T) {
			t.Parallel()
			c := Classify(tt.stmt)
			assert.Equal(t, tt.action, c.Action)
			assert.Equal(t, tt.ddl, c.DDL)
		})
	}
}

func TestOffsets(t *testing.T) {
	t.Parallel()
	src := "ab😀в c"
	assert.Equal(t, 2, ByteOffset(src, 2))
	assert.Equal(t, 6, ByteOffset(src, 4)) // after the emoji (2 units, 4 bytes)
	assert.Equal(t, 8, ByteOffset(src, 5)) // after в
	assert.Equal(t, len(src), ByteOffset(src, 100))
	assert.Equal(t, 5, UTF16Offset(src, 8))
	assert.Equal(t, 4, UTF16Offset(src, 6))
}

func TestPositionOffset(t *testing.T) {
	t.Parallel()
	// Positions as FB 5 reports them for a UTF8 connection.
	tests := []struct {
		stmt      string
		line, col int
		utf8      bool
		want      string // text at the offset
	}{
		{"select 1 fromm rdb$database", 1, 16, true, "rdb$database"},
		{"select 'абв' as x, 1 fromm rdb$database", 1, 31, true, "rdb$database"},
		{"select 'абв'\n  , 'где' x fromm rdb$database", 2, 16, true, "fromm rdb$database"},
		{"select 1\n  from rdb$database\n  wheree 1=1", 3, 10, true, "1=1"},
		{"select 'абв' as x, 1 fromm rdb$database", 1, 28, false, "rdb$database"},
		{"select 1", 5, 1, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.stmt, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.stmt[PositionOffset(tt.stmt, tt.line, tt.col, tt.utf8):])
		})
	}
}

func TestTokenName(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		src, want string
		ok        bool
	}{
		{"customer", "CUSTOMER", true},
		{`"Mixed ""q"""`, `Mixed "q"`, true},
		{"'str'", "", false},
	} {
		got, ok := Lex(tt.src)[0].Name()
		assert.Equal(t, tt.ok, ok, tt.src)
		assert.Equal(t, tt.want, got, tt.src)
	}
}

func TestUTF16Offsets(t *testing.T) {
	t.Parallel()
	src := "aё😀b"
	offs := []int{0, 1, 3, 7, 8, 100}
	got := UTF16Offsets(src, offs)
	for i, o := range offs {
		assert.Equal(t, UTF16Offset(src, o), got[i], "offset %d", o)
	}
}
