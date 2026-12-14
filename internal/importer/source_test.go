package importer

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/encoding/charmap"
)

func readAll(t *testing.T, o FileOptions) ([]string, [][]string, []int) {
	t.Helper()
	src, err := Open(o)
	require.NoError(t, err)
	defer src.Close() //nolint:errcheck // test
	var rows [][]string
	var lines []int
	for {
		r, err := src.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)
		rows = append(rows, append([]string(nil), r...))
		lines = append(lines, src.Line())
	}
	return src.Columns(), rows, lines
}

func TestDetectEncoding(t *testing.T) {
	t.Parallel()
	text := "Иванов Пётр Сергеевич;улица Ленина, дом 5;ёлка"
	cp866, err := charmap.CodePage866.NewEncoder().String(text)
	require.NoError(t, err)
	assert.Equal(t, EncodingUTF8, DetectEncoding([]byte(text)))
	assert.Equal(t, EncodingUTF8, DetectEncoding([]byte(text)[:len(text)-1]), "cut in a character")
	assert.Equal(t, EncodingUTF8, DetectEncoding([]byte("plain ascii")))
	assert.Equal(t, EncodingCP1251, DetectEncoding(cp1251(t, text)))
	assert.Equal(t, EncodingCP866, DetectEncoding([]byte(cp866)))
}

func TestCSV(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		data  []byte
		o     FileOptions
		cols  []string
		rows  [][]string
		lines []int
	}{
		{
			name: "header, quotes, CP1251 detected",
			data: cp1251(t, "ID;Имя;Примечание\r\n1;Пётр;\"с ; точкой\"\r\n\r\n2;Анна;\"в \"\"кавычках\"\"\"\r\n"),
			o:    FileOptions{Encoding: EncodingAuto, Delimiter: ";", Quote: true, Header: true},
			cols: []string{"ID", "Имя", "Примечание"},
			rows: [][]string{{"1", "Пётр", "с ; точкой"}, {"2", "Анна", `в "кавычках"`}},
		},
		{
			name:  "no header, UTF-8 BOM, TSV",
			data:  append([]byte{0xEF, 0xBB, 0xBF}, []byte("a\tб\n\nc\tд\n")...),
			o:     FileOptions{Encoding: EncodingAuto, Delimiter: `\t`},
			cols:  []string{"#1", "#2"},
			rows:  [][]string{{"a", "б"}, {"c", "д"}},
			lines: []int{1, 3},
		},
		{
			name: "no quoting",
			data: []byte("x|\"y\n1|\"2\r\n"),
			o:    FileOptions{Encoding: EncodingUTF8, Delimiter: "|", Header: true},
			cols: []string{"x", `"y`},
			rows: [][]string{{"1", `"2`}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.o.Path, tt.o.Format = writeFile(t, "t.csv", tt.data), FormatCSV
			cols, rows, lines := readAll(t, tt.o)
			assert.Equal(t, tt.cols, cols)
			assert.Equal(t, tt.rows, rows)
			if tt.lines != nil {
				assert.Equal(t, tt.lines, lines)
			}
		})
	}

	_, err := Open(FileOptions{Format: FormatCSV, Path: writeFile(t, "t.csv", nil), Delimiter: ";;"})
	require.ErrorIs(t, err, ErrFormat)
}

func TestPreview(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	b.WriteString("n;name\n")
	for i := range 30 {
		b.WriteString(strings.Repeat("x", i) + ";Имя\n")
	}
	p, err := ReadPreview(FileOptions{
		Path: writeFile(t, "t.csv", cp1251(t, b.String())), Format: FormatCSV, Encoding: EncodingAuto, Delimiter: ";", Header: true,
	}, 20)
	require.NoError(t, err)
	assert.Equal(t, EncodingCP1251, p.Encoding)
	assert.Len(t, p.Rows, 20)
	assert.Equal(t, "Имя", p.Rows[0][1])
}

func TestXLSX(t *testing.T) {
	t.Parallel()
	path := writeXLSX(t, [][]any{
		{"Отчёт"},
		{"ID", "Имя", "Дата", "Сумма"},
		{1, "Пётр", time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), 10.5},
		{},
		{2, "Анна", "05.03.2024", 7},
	})
	p, err := ReadPreview(FileOptions{Path: path, Format: FormatXLSX, HeaderRow: 2}, 10)
	require.NoError(t, err)
	assert.Equal(t, []string{"Sheet1", "Данные"}, p.Sheets)
	assert.Empty(t, p.Columns, "the first sheet is empty")

	cols, rows, lines := readAll(t, FileOptions{Path: path, Format: FormatXLSX, Sheet: "Данные", HeaderRow: 2})
	assert.Equal(t, []string{"ID", "Имя", "Дата", "Сумма"}, cols)
	assert.Equal(t, [][]string{{"1", "Пётр", "2024-01-02", "10.5"}, {"2", "Анна", "05.03.2024", "7"}}, rows)
	assert.Equal(t, []int{3, 5}, lines)

	cols, rows, _ = readAll(t, FileOptions{Path: path, Format: FormatXLSX, Sheet: "Данные"})
	assert.Equal(t, []string{"#1", "#2", "#3", "#4"}, cols)
	assert.Len(t, rows, 4)
}

func TestDBF(t *testing.T) {
	t.Parallel()
	fields := []dbfField{{"ID", 'N', 5, 0}, {"NAME", 'C', 10, 0}, {"BORN", 'D', 8, 0}, {"SUM", 'N', 8, 2}}
	rows := [][]string{{"1", "Пётр", "20240102", "10.50"}, {"*", "2", "Удалён", "", ""}, {"3", "Анна", "", "7.00"}}
	for _, enc := range []struct {
		ldid byte
		cm   *charmap.Charmap
		name string
	}{{0xC9, charmap.Windows1251, EncodingAuto}, {0x65, charmap.CodePage866, EncodingAuto}, {0, charmap.CodePage866, EncodingCP866}} {
		cols, got, _ := readAll(t, FileOptions{Path: writeDBF(t, enc.ldid, fields, rows, enc.cm), Format: FormatDBF, Encoding: enc.name})
		assert.Equal(t, []string{"ID", "NAME", "BORN", "SUM"}, cols)
		assert.Equal(t, [][]string{{"1", "Пётр", "20240102", "10.50"}, {"3", "Анна", "", "7.00"}}, got)
	}
}

func TestGuess(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, data, delim string
	}{
		{"semicolon", "\na;b;c\n1,5;2;3\n", ";"},
		{"tab", "a\tb\tc,d\n", `\t`},
		{"comma", "a,b,c\n", ","},
		{"pipe", "a|b\n", "|"},
		{"empty", "", ";"},
	}
	for _, tt := range tests {
		o, err := Guess(writeFile(t, "x.csv", []byte(tt.data)))
		require.NoError(t, err, tt.name)
		assert.Equal(t, FormatCSV, o.Format, tt.name)
		assert.Equal(t, tt.delim, o.Delimiter, tt.name)
	}
	o, err := Guess("/nowhere/x.XLSX")
	require.NoError(t, err)
	assert.Equal(t, FormatXLSX, o.Format)

	o, err = Guess(writeFile(t, "x.txt", []byte("Москва    13000000\n")))
	require.NoError(t, err)
	assert.Equal(t, FormatFixed, o.Format, "a .txt without delimiters")
	assert.Nil(t, o.Bounds, "guessed in the preview")
	o, err = Guess(writeFile(t, "x.txt", []byte("a;b\n")))
	require.NoError(t, err)
	assert.Equal(t, FormatCSV, o.Format)
}
