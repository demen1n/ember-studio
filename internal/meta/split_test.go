package meta

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// splitScript splits an isql-style script into statements. It understands
// SET TERM, quoted strings and identifiers, and -- / block comments: enough
// for test fixtures and for Render output. The real splitter is internal/script.
func splitScript(src string) []string {
	var (
		out  []string
		cur  strings.Builder
		term = ";"
	)
	flush := func() {
		st := strings.TrimSpace(cur.String())
		cur.Reset()
		if st == "" {
			return
		}
		if fields := strings.Fields(st); len(fields) == 3 && strings.EqualFold(fields[0], "SET") &&
			strings.EqualFold(fields[1], "TERM") {
			term = fields[2]
			return
		}
		out = append(out, st)
	}

	for i := 0; i < len(src); {
		if n := commentLen(src[i:]); n > 0 {
			if src[i] == '/' {
				cur.WriteString(src[i : i+n])
			}
			i += n
			continue
		}
		if src[i] == '\'' || src[i] == '"' {
			n := quotedLen(src[i:])
			cur.WriteString(src[i : i+n])
			i += n
			continue
		}
		if strings.HasPrefix(src[i:], term) {
			i += len(term)
			flush()
			continue
		}
		cur.WriteByte(src[i])
		i++
	}
	flush()
	return out
}

// commentLen returns the length of a comment at the start of s, or 0.
func commentLen(s string) int {
	switch {
	case strings.HasPrefix(s, "--"):
		if end := strings.IndexByte(s, '\n'); end >= 0 {
			return end
		}
		return len(s)
	case strings.HasPrefix(s, "/*"):
		if end := strings.Index(s[2:], "*/"); end >= 0 {
			return end + 4
		}
		return len(s)
	default:
		return 0
	}
}

// quotedLen returns the length of the quoted string or identifier at the
// start of s; a doubled quote does not end it.
func quotedLen(s string) int {
	for j := 1; j < len(s); j++ {
		if s[j] != s[0] {
			continue
		}
		if j+1 < len(s) && s[j+1] == s[0] {
			j++
			continue
		}
		return j + 1
	}
	return len(s)
}

func TestSplitScript(t *testing.T) {
	t.Parallel()

	src := `-- comment
CREATE TABLE T (A VARCHAR(5) DEFAULT 'a;b');
SET TERM ^ ;
CREATE PROCEDURE P AS BEGIN EXIT; /* ; */ END^
SET TERM ; ^
COMMENT ON TABLE T IS 'it''s';`

	assert.Equal(t, []string{
		"CREATE TABLE T (A VARCHAR(5) DEFAULT 'a;b')",
		"CREATE PROCEDURE P AS BEGIN EXIT; /* ; */ END",
		"COMMENT ON TABLE T IS 'it''s'",
	}, splitScript(src))
}

func TestRenderSplitsBack(t *testing.T) {
	t.Parallel()

	stmts := []Statement{
		{SQL: "CREATE TABLE T (A INTEGER)"},
		{SQL: "CREATE PROCEDURE P AS BEGIN EXIT; END", PSQL: true},
		{SQL: "CREATE TRIGGER X FOR T AS BEGIN END", PSQL: true},
		{SQL: "COMMENT ON TABLE T IS 'x'"},
	}
	got := splitScript(Render(stmts))

	want := make([]string, len(stmts))
	for i, st := range stmts {
		want[i] = st.SQL
	}
	assert.Equal(t, want, got)
}
