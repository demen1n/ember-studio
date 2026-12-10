package script

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var update = flag.Bool("update", false, "rewrite the .golden files of testdata/scripts")

var kindNames = map[Kind]string{
	Exec: "exec", Commit: "commit", Rollback: "rollback", SetTerm: "set-term",
	AutoDDL: "autoddl", Ignored: "ignored", Unsupported: "unsupported",
}

// render prints items for a golden file.
func render(src string, items []Item) string {
	var b strings.Builder
	for _, it := range items {
		head := kindNames[it.Kind]
		if it.Kind == AutoDDL {
			head += fmt.Sprintf(" on=%v", it.On)
		}
		if it.DDL {
			head += " ddl " + strings.TrimSpace(it.Op+" "+it.Object)
		}
		if it.Note != "" {
			head += " (" + it.Note + ")"
		}
		if src[it.Start:it.End] != it.SQL {
			head += " BAD OFFSETS"
		}
		fmt.Fprintf(&b, "--- %s\n%s\n", head, it.SQL)
	}
	return b.String()
}

// TestCorpus splits the scripts of testdata/scripts and compares the
// result with the .golden files next to them.
func TestCorpus(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("../../testdata/scripts/*.sql")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, f := range files {
		t.Run(filepath.Base(f), func(t *testing.T) {
			t.Parallel()
			src, err := os.ReadFile(f) //nolint:gosec // a file of testdata/scripts
			require.NoError(t, err)
			got := render(string(src), Parse(string(src)))
			golden := strings.TrimSuffix(f, ".sql") + ".golden"
			if *update {
				require.NoError(t, os.WriteFile(golden, []byte(got), 0o600))
			}
			want, err := os.ReadFile(golden) //nolint:gosec // a file of testdata/scripts
			require.NoError(t, err)
			assert.Equal(t, string(want), got)
		})
	}
}

func TestParseTerm(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{"empty", "", nil},
		{"only comments", "-- x\n/* y */", nil},
		{"empty statements", ";;select 1 from t;;", []string{"select 1 from t"}},
		{"no final terminator", "a;\nb", []string{"a", "b"}},
		{"term of two chars", "set term !! ;\nselect 1 from t!!select 2 from t !!", []string{"set term !!", "select 1 from t", "select 2 from t"}},
		{"term inside a string", "set term ^ ;\nselect '^' from t^", []string{"set term ^", "select '^' from t"}},
		{"not-equal is not the term", "set term ^ ;\nselect 1 from t where a ^= b^", []string{"set term ^", "select 1 from t where a ^= b"}},
		{"semicolon kept in term mode", "set term ^ ;\nexecute block as begin exit; end^", []string{"set term ^", "execute block as begin exit; end"}},
		{"back to semicolon", "set term ^ ;\nset term ; ^\na;b", []string{"set term ^", "set term ;", "a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, it := range Parse(tt.src) {
				got = append(got, it.SQL)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSummarize(t *testing.T) {
	t.Parallel()
	src, err := os.ReadFile("../../testdata/scripts/extract.sql")
	require.NoError(t, err)
	s := Summarize(Parse(string(src)))
	assert.Equal(t, Summary{
		Statements: 12,
		DDL: []DDLCount{
			{Op: "DROP", Object: "INDEX", Count: 1},
			{Op: "ALTER", Object: "TABLE", Count: 1},
			{Op: "RECREATE", Object: "PACKAGE", Count: 1},
			{Op: "COMMENT", Object: "COLUMN", Count: 1},
			{Op: "COMMENT", Object: "TABLE", Count: 1},
			{Op: "CREATE", Object: "DOMAIN", Count: 1},
			{Op: "CREATE", Object: "GENERATOR", Count: 1},
			{Op: "CREATE", Object: "INDEX", Count: 1},
			{Op: "CREATE", Object: "PACKAGE", Count: 1},
			{Op: "CREATE", Object: "TABLE", Count: 2},
			{Op: "GRANT", Count: 1},
		},
		Commits: 2,
		Ignored: 1,
	}, s)
}
