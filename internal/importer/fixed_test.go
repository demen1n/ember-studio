package importer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCutFixed(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		line   string
		bounds []int
		want   []string
	}{
		{"fields", "ab  cd  ef", []int{4, 8}, []string{"ab", "cd", "ef"}},
		{"spaces trimmed", "  a   b  ", []int{4}, []string{"a", "b"}},
		{"short line", "ab", []int{4, 8}, []string{"ab", "", ""}},
		{"cut in a field", "abcdef", []int{3}, []string{"abc", "def"}},
		{"runes, not bytes", "Ёж  Кот", []int{4}, []string{"Ёж", "Кот"}},
		{"no bounds", " целиком ", nil, []string{"целиком"}},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, cutFixed([]rune(tt.line), tt.bounds), tt.name)
	}
}

func TestFixedSource(t *testing.T) {
	t.Parallel()
	data := cp1251(t, "Город     Население Основан\r\n"+
		"Москва    13000000  1147-04-04\r\n"+
		"\r\n"+
		"Тверь     400000    1135-01-01\r\n")
	path := writeFile(t, "cities.txt", data)

	cols, rows, lines := readAll(t, FileOptions{Path: path, Format: FormatFixed, Encoding: EncodingAuto, Header: true, Bounds: []int{10, 20}})
	assert.Equal(t, []string{"Город", "Население", "Основан"}, cols)
	assert.Equal(t, [][]string{{"Москва", "13000000", "1147-04-04"}, {"Тверь", "400000", "1135-01-01"}}, rows)
	assert.Equal(t, []int{2, 4}, lines, "the blank line counts")

	cols, rows, lines = readAll(t, FileOptions{Path: path, Format: FormatFixed, Encoding: EncodingCP1251, Bounds: []int{10, 20}})
	assert.Equal(t, []string{"#1", "#2", "#3"}, cols)
	assert.Equal(t, []string{"Город", "Население", "Основан"}, rows[0])
	assert.Equal(t, []int{1, 2, 4}, lines)

	for _, bad := range [][]int{{0, 5}, {5, 3}, {5, 5}} {
		_, err := Open(FileOptions{Path: path, Format: FormatFixed, Encoding: EncodingCP1251, Bounds: bad})
		require.ErrorIs(t, err, ErrFormat, bad)
	}
}

func TestFixedPreviewGuessesBounds(t *testing.T) {
	t.Parallel()
	path := writeFile(t, "x.txt", cp1251(t, "Москва    13000000  1147\nТверь     400000    1135\n"))
	p, err := ReadPreview(FileOptions{Path: path, Format: FormatFixed, Encoding: EncodingAuto}, 10)
	require.NoError(t, err)
	assert.Equal(t, EncodingCP1251, p.Encoding)
	assert.Equal(t, []int{10, 20}, p.Bounds)
	assert.Equal(t, "Москва    13000000  1147", p.Lines[0])
	assert.Equal(t, [][]string{{"Москва", "13000000", "1147"}, {"Тверь", "400000", "1135"}}, p.Rows)

	p, err = ReadPreview(FileOptions{Path: path, Format: FormatFixed, Encoding: EncodingAuto, Bounds: []int{}}, 10)
	require.NoError(t, err)
	assert.Empty(t, p.Bounds, "no bounds asked: one column")
	assert.Len(t, p.Columns, 1)
}

func TestGuessBounds(t *testing.T) {
	t.Parallel()
	assert.Equal(t, []int{6, 12}, GuessBounds([]string{"ab    cd    ef", "abc   c     e", ""}))
	assert.Equal(t, []int{}, GuessBounds([]string{"a b", "ab "}), "no space column in every line")
	assert.Equal(t, []int{}, GuessBounds(nil))
}

// TestExcelPaste: a range copied from Excel is tab-separated text with
// quoted cells for line breaks; numbers keep their format.
func TestExcelPaste(t *testing.T) {
	t.Parallel()
	paste := "Название\tСумма\tДата\r\n" +
		"\"Ромашка,\r\nфилиал\"\t1\u00a0234,56\t31.12.2024\r\n" +
		"Ёлка\t-7,5\t01.02.2025\r\n"
	path := writeFile(t, "paste.tsv", []byte(paste))
	cols, rows, _ := readAll(t, FileOptions{Path: path, Format: FormatCSV, Encoding: EncodingUTF8, Delimiter: `\t`, Quote: true, Header: true})
	assert.Equal(t, []string{"Название", "Сумма", "Дата"}, cols)
	assert.Equal(t, [][]string{
		{"Ромашка,\nфилиал", "1\u00a0234,56", "31.12.2024"},
		{"Ёлка", "-7,5", "01.02.2025"},
	}, rows)
}
