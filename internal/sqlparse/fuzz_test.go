package sqlparse

import (
	"strings"
	"testing"
)

// seeds are constructs that the splitter and the lexer treat specially.
var seeds = []string{
	"", ";", ";;\n;", "select 1 from rdb$database; select 2",
	"select 'a;b', q'{it's; }', x'0aff' from t -- c;\n; /* ; */ commit",
	"execute block (a int = ?) returns (b int) as begin b = :a; suspend; end; select 1",
	"create or alter procedure p as declare procedure s as begin end begin case when 1=1 then begin end end; end",
	"create package body p as begin function f returns int as begin return 1; end end; rollback",
	"create trigger t for x active before insert as begin new.id = next value for g; end",
	"select \"Имя \"\" x\", :п, ? from \"T\" where a = 'щ😀'", "/* open", "'open", "q'(open", "\"open", "\xff\xfe;\x00",
	"update t set a = 1 where id = 2 returning old.a", "begin end end end;", "((((;", "))));",
}

func FuzzSplit(f *testing.F) {
	for _, s := range seeds {
		f.Add(s, len(s)/2)
	}
	f.Fuzz(func(t *testing.T, src string, offset int) {
		end := 0
		for _, tok := range Lex(src) {
			if tok.Start < end || tok.End <= tok.Start || src[tok.Start:tok.End] != tok.Text {
				t.Fatalf("token %+v after %d", tok, end)
			}
			end = tok.End
		}
		end = 0
		for _, st := range Split(src) {
			if st.Start < end || st.End < st.Start || src[st.Start:st.End] != st.Text {
				t.Fatalf("statement %+v after %d", st, end)
			}
			end = st.End
			Classify(st.Text)
		}
		StatementAt(src, max(0, min(offset, len(src))))
	})
}

func FuzzPrepare(f *testing.F) {
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		p := Prepare(src)
		for _, a := range p.Args {
			if a < 0 || a >= len(p.Params) {
				t.Fatalf("argument %d of %d parameters", a, len(p.Params))
			}
		}
		// The server knows no names: nothing of them is left to replace.
		if again := Prepare(p.SQL); again.SQL != p.SQL {
			t.Fatalf("%q became %q", p.SQL, again.SQL)
		}
	})
}

func FuzzOffsets(f *testing.F) {
	for _, s := range seeds {
		f.Add(s, len(s)/2, 1, 2)
	}
	f.Fuzz(func(t *testing.T, src string, u16, line, column int) {
		b := ByteOffset(src, u16)
		if b < 0 || b > len(src) {
			t.Fatalf("offset %d of %d", b, len(src))
		}
		if one, many := UTF16Offset(src, b), UTF16Offsets(src, []int{b})[0]; one != many {
			t.Fatalf("offset %d is %d and %d", b, one, many)
		}
		line = min(line, strings.Count(src, "\n")+2)
		for _, utf8Conn := range []bool{false, true} {
			if p := PositionOffset(src, line, column, utf8Conn); p < 0 || p > len(src) {
				t.Fatalf("position %d of %d", p, len(src))
			}
		}
	})
}
