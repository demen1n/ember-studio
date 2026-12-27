package importer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type gotRow struct {
	line   int
	values []string
	bad    string
}

func TestCSVRows(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, data, delim string
		noHeader          bool
		want              []gotRow
	}{
		{"text after a quoted value", "n;v\n\"Ромашка\" ООО;1\nЛютик;2\n\"Мак\";3\n", ";", false, []gotRow{
			{2, []string{`"Ромашка" ООО`, "1"}, "text after a closing quote"}, {3, []string{"Лютик", "2"}, ""}, {4, []string{"Мак", "3"}, ""},
		}},
		{"a quote open to the end", "n;v\na;1\nb;\"2\nc;3\nd;4", ";", false, []gotRow{
			{2, []string{"a", "1"}, ""}, {3, []string{"b", `"2`}, "a quote is not closed"}, {4, []string{"c", "3"}, ""}, {5, []string{"d", "4"}, ""},
		}},
		{"a quote open to the next one", "n;v\n\"a;1\n\"b\";2\n", ";", false, []gotRow{
			{2, []string{`"a`, "1"}, "text after a closing quote"}, {3, []string{"b", "2"}, ""},
		}},
		{"line breaks, lines are counted", "n;v\r\n\"a\r\n\r\nb\";\"\"\"x\"\"\"\r\n\r\nc;2\r\n", ";", false, []gotRow{
			{2, []string{"a\n\nb", `"x"`}, ""}, {6, []string{"c", "2"}, ""},
		}},
		{"quotes inside a value", "n;v\nООО \"Ромашка\";5\"\n", ";", false, []gotRow{{2, []string{`ООО "Ромашка"`, `5"`}, ""}}},
		{"field count", "n;v\na\nb;1;2\nc;3;\n;\n", ";", false, []gotRow{
			{2, []string{"a"}, "1 fields instead of 2"},
			{3, []string{"b", "1", "2"}, "3 fields instead of 2"},
			{4, []string{"c", "3", ""}, ""},
			{5, []string{"", ""}, ""},
		}},
		{"a broken first row without a header", "\"a\" b;1\nc;2\n", ";", true, []gotRow{
			{1, []string{`"a" b`, "1"}, "text after a closing quote"}, {2, []string{"c", "2"}, ""},
		}},
		{"copied from Excel", "n\tv\n\"Ромашка\" ООО\t1\n\"a\nb\"\t2\n\"open\t3\n", "\t", false, []gotRow{
			{2, []string{`"Ромашка" ООО`, "1"}, ""}, {3, []string{"a\nb", "2"}, ""}, {5, []string{`"open`, "3"}, ""},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			src, err := Open(FileOptions{
				Path: writeFile(t, "t.csv", []byte(tt.data)), Format: FormatCSV, Delimiter: tt.delim, Quote: true, Header: !tt.noHeader,
			})
			require.NoError(t, err)
			defer src.Close() //nolint:errcheck // test
			var got []gotRow
			for {
				row, err := src.Next()
				if isEOF(err) {
					break
				}
				g := gotRow{line: src.Line(), values: row}
				if err != nil {
					var bad *BadRow
					require.ErrorAs(t, err, &bad)
					g.bad = bad.Error()
				}
				got = append(got, g)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPreviewShowsProblem(t *testing.T) {
	t.Parallel()
	p, err := ReadPreview(FileOptions{
		Path: writeFile(t, "t.csv", []byte("n;v\na;1\nb\nc;1;2\n")), Format: FormatCSV, Delimiter: ";", Header: true,
	}, 10)
	require.NoError(t, err)
	assert.Equal(t, "line 3: 1 fields instead of 2", p.Problem)
	assert.Len(t, p.Rows, 3)
}
