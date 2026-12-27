package psql

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/sqlparse"
)

const samplesDir = "../../testdata/psql"

var update = flag.Bool("update", false, "rewrite the .golden files of testdata/psql")

func samples(t testing.TB) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(samplesDir, "*.sql"))
	require.NoError(t, err)
	require.NotEmpty(t, files)
	return files
}

func read(t testing.TB, file string) string {
	t.Helper()
	b, err := os.ReadFile(file) //nolint:gosec // a file of the tests
	require.NoError(t, err)
	return string(b)
}

// TestTree compares the trees of the samples with the .golden files.
func TestTree(t *testing.T) {
	t.Parallel()
	for _, f := range samples(t) {
		t.Run(filepath.Base(f), func(t *testing.T) {
			t.Parallel()
			src := read(t, f)
			u, err := Parse(src)
			require.NoError(t, err)
			require.NoError(t, complete(src, u))

			got := render(src, u)
			golden := strings.TrimSuffix(f, ".sql") + ".golden"
			if *update {
				require.NoError(t, os.WriteFile(golden, []byte(got), 0o600))
			}
			assert.Equal(t, read(t, golden), got)
		})
	}
}

func TestErrors(t *testing.T) {
	t.Parallel()
	block := func(body string) string { return "execute block as begin " + body + " end" }
	tests := []struct {
		name, src string
		at        string // the text at the place of the error, empty for the end
		msg       string
	}{
		{"not PSQL", "select 1 from t", "select", "CREATE"},
		{"empty", "", "", "конец текста"},
		{"table", "create table t (id int)", "table", "триггер"},
		{"no verb", "function f returns int as begin end", "function", "CREATE"},
		{"trigger without body", "alter trigger t inactive", "", "тело"},
		{"unknown statement", block("frobnicate x;"), "frobnicate", "оператор PSQL"},
		{"commit", block("commit;"), "commit", "оператор PSQL"},
		{"FB6 table", "execute block as declare local temporary table t (id int); begin end", "local", "переменная"},
		{"FB6 for", block("for insert into t values (1) returning id into :i do x = 1;"), "insert", "SELECT"},
		{"no semicolon", block("x = 1"), "end", "не сходятся"},
		{"no semicolon before block", block("x = 1 begin end"), "begin", "не видно конца"},
		{"no value", block("x = ;"), ";", "выражение"},
		{"open parenthesis", block("x = (1;"), ";", "не видно конца"},
		{"no parentheses", block("if x = 1 then y = 1;"), "x", "("},
		{"no DO", block("while (1 = 1) x = 1;"), "x", "DO"},
		{"unknown error kind", block("when nothing do x = 1;"), "nothing", "SQLCODE"},
		{"statement after WHEN", block("when any do x = 1; y = 2;"), "y", "END"},
		{"unknown option", block("execute statement 'x' with magic;"), "with", "EXECUTE STATEMENT"},
		{"no END", "execute block as begin x = 1;", "", "оператор PSQL"},
		{"tail", block("") + " end", "end", "конец"},
		{"body in header", "create package p as begin procedure a as begin end end", "procedure", "заголовке"},
		{"label of a block", block("a: begin end"), "a", "оператор PSQL"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := Parse(tt.src)
			var e *Error
			require.ErrorAs(t, err, &e)
			assert.Contains(t, e.Msg, tt.msg)
			if tt.at == "" {
				assert.Equal(t, len(tt.src), e.Offset)
			} else {
				assert.Truef(t, strings.HasPrefix(tt.src[e.Offset:], tt.at), "error at %q", tt.src[e.Offset:])
			}
		})
	}
}

func TestDeepNesting(t *testing.T) {
	t.Parallel()
	chain := "execute block as begin " + strings.Repeat("if (a = 1) then b = 1; else ", 1000) + "b = 2; end"
	_, err := Parse(chain)
	require.NoError(t, err)

	_, err = Parse("execute block as " + strings.Repeat("begin ", maxDepth+1))
	require.ErrorContains(t, err, "вложенность")
}

func FuzzParse(f *testing.F) {
	for _, file := range samples(f) {
		f.Add(read(f, file))
	}
	f.Add("execute block as begin a:for select 1 from t into b do begin end end")
	f.Fuzz(func(t *testing.T, src string) {
		u, err := Parse(src)
		if err != nil {
			var e *Error
			require.ErrorAs(t, err, &e)
			require.True(t, e.Offset >= 0 && e.Offset <= len(src))
			return
		}
		require.NoError(t, complete(src, u))
	})
}

// words are what the parser may take without a trace in the tree, besides
// labels and the words the tree keeps as strings.
var words = strings.Fields(`CREATE OR ALTER RECREATE EXECUTE BLOCK PROCEDURE FUNCTION TRIGGER PACKAGE
	BODY SQL SECURITY RETURNS AS BEGIN END DECLARE VARIABLE NOT NULL COLLATE DEFAULT DETERMINISTIC
	EXTERNAL FOR ON NO SCROLL CURSOR IF THEN ELSE WHILE DO INTO STATEMENT DATA SOURCE USER PASSWORD
	ROLE WITH AUTONOMOUS COMMON TRANSACTION CALLER PRIVILEGES EXCESS IN RETURNING_VALUES EXCEPTION
	USING OPEN CLOSE FETCH FROM LEAVE BREAK CONTINUE SUSPEND EXIT RETURN POST_EVENT WHEN
	( ) , ; : . =`)

// complete checks that nodes lie inside their parents, in order, and that
// every token of the source is in a leaf of the tree or a known word.
func complete(src string, u *Unit) error {
	known := map[string]bool{}
	for _, w := range words {
		known[w] = true
	}
	covered := make([]bool, len(src)+1)
	var bad error
	walk(reflect.ValueOf(u), Span{0, len(src)}, func(leaf Span) {
		for i := leaf.Start; i < leaf.End; i++ {
			covered[i] = true
		}
	}, func(s string) { known[s] = true }, func(err error) { bad = err })
	if bad != nil {
		return bad
	}
	for _, t := range sqlparse.Lex(src) {
		if t.Kind == sqlparse.Space || t.Kind == sqlparse.Comment || covered[t.Start] {
			continue
		}
		name, ok := t.Name()
		if !ok {
			name = strings.ToUpper(strings.TrimPrefix(t.Text, ":"))
			if t.Text == ":" {
				name = ":"
			}
		}
		if !known[name] {
			return fmt.Errorf("token %q at %d is not in the tree", t.Text, t.Start)
		}
	}
	return nil
}

var (
	spanType = reflect.TypeFor[Span]()
	nameType = reflect.TypeFor[Name]()
)

// walk visits the leaves (spans and names) and strings of a tree.
func walk(v reflect.Value, parent Span, leaf func(Span), word func(string), fail func(error)) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			walk(v.Elem(), parent, leaf, word, fail)
		}
	case reflect.Slice:
		end := parent.Start
		for i := range v.Len() {
			if n, ok := v.Index(i).Interface().(interface{ Range() Span }); ok {
				if n.Range().Start < end {
					fail(fmt.Errorf("%v starts before %d", n.Range(), end))
				}
				end = n.Range().End
			}
			walk(v.Index(i), parent, leaf, word, fail)
		}
	case reflect.String:
		word(v.String())
	case reflect.Struct:
		walkStruct(v, parent, leaf, word, fail)
	}
}

func walkStruct(v reflect.Value, parent Span, leaf func(Span), word func(string), fail func(error)) {
	if n, ok := v.Interface().(interface{ Range() Span }); ok && n.Range() != (Span{}) {
		own := n.Range()
		if own.Start < parent.Start || own.End > parent.End || own.End < own.Start {
			fail(fmt.Errorf("%v is outside %v", own, parent))
		}
		parent = own
	}
	if v.Type() == spanType || v.Type() == nameType {
		if !v.IsZero() {
			leaf(parent)
		}
		return
	}
	for i := range v.NumField() {
		if !v.Type().Field(i).Anonymous {
			walk(v.Field(i), parent, leaf, word, fail)
		}
	}
}

// render prints a tree for a golden file: a node per line, its parts inside.
func render(src string, u *Unit) string {
	var b strings.Builder
	dump(&b, src, "", reflect.ValueOf(u), 0)
	return b.String()
}

func dump(b *strings.Builder, src, label string, v reflect.Value, depth int) {
	line := func(text string) {
		fmt.Fprintf(b, "%s%s%s\n", strings.Repeat("  ", depth), label, text)
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			dump(b, src, label, v.Elem(), depth)
		}
	case reflect.Slice:
		for i := range v.Len() {
			dump(b, src, label, v.Index(i), depth)
		}
	case reflect.Struct:
		switch n := v.Interface().(type) {
		case Span:
			if !n.Empty() {
				line(strings.Join(strings.Fields(n.Of(src)), " "))
			}
			return
		case Name:
			if n.Name != "" {
				line(strings.TrimPrefix(n.Qualifier+"."+n.Name, "."))
			}
			return
		}
		line(v.Type().Name())
		for i := range v.NumField() {
			if f := v.Type().Field(i); !f.Anonymous {
				dump(b, src, f.Name+": ", v.Field(i), depth+1)
			}
		}
	default:
		if !v.IsZero() {
			line(fmt.Sprint(v.Interface()))
		}
	}
}
