package export

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"

	"github.com/demen1n/ember-studio/internal/query"
)

var (
	cols = []query.Column{{Name: "ID", Type: "LONG"}, {Name: "NAME", Type: "VARYING"}, {Name: "D", Type: "DATE"}, {Name: "AMOUNT", Type: "INT64"}, {Name: "B", Type: "BLOB"}, {Name: "TS", Type: "TIMESTAMP WITH TIMEZONE"}, {Name: "T", Type: "TIME"}}
	rows = [][]any{
		{int64(1), "Иванов; \"Пётр\"", time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC), "12.50", []byte{1, 2}, time.Date(2024, 3, 1, 10, 11, 12, 0, time.UTC), time.Date(2000, 1, 1, 10, 11, 12, 0, time.UTC)},
		{int64(2), nil, nil, nil, "text blob", nil, nil},
	}
)

func TestCSV(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		df    DateFormat
		row   string
		comma bool
	}{
		{"dmy", DMY, "1;\"Иванов; \"\"Пётр\"\"\";29.02.2024;12.50;0x0102;01.03.2024 10:11:12.0000 UTC;10:11:12.0000\r\n", false},
		{"iso", ISO, "1;\"Иванов; \"\"Пётр\"\"\";2024-02-29;12.50;0x0102;2024-03-01 10:11:12.0000 UTC;10:11:12.0000\r\n", false},
		{"unset is dmy", "", "1;\"Иванов; \"\"Пётр\"\"\";29.02.2024;12.50;0x0102;01.03.2024 10:11:12.0000 UTC;10:11:12.0000\r\n", false},
		{"comma", ISO, "1;\"Иванов; \"\"Пётр\"\"\";2024-02-29;12,50;0x0102;2024-03-01 10:11:12.0000 UTC;10:11:12.0000\r\n", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var b bytes.Buffer
			w, err := NewCSV(&b, tt.df, tt.comma)
			require.NoError(t, err)
			require.NoError(t, w.Header(cols))
			for _, r := range rows {
				require.NoError(t, w.Row(r))
			}
			require.NoError(t, w.Close())

			want := "\uFEFFID;NAME;D;AMOUNT;B;TS;T\r\n" + tt.row + "2;;;;text blob;;\r\n"
			assert.Equal(t, want, b.String())
		})
	}
}

func TestXLSXDateFormat(t *testing.T) {
	t.Parallel()
	tests := []struct {
		df   DateFormat
		want string
	}{
		{DMY, "dd.mm.yyyy"},
		{ISO, "yyyy-mm-dd"},
	}
	for _, tt := range tests {
		t.Run(string(tt.df), func(t *testing.T) {
			t.Parallel()
			x, err := NewXLSX(tt.df)
			require.NoError(t, err)
			defer x.Close() //nolint:errcheck // test
			st, err := x.f.GetStyle(x.date)
			require.NoError(t, err)
			require.NotNil(t, st.CustomNumFmt)
			assert.Equal(t, tt.want, *st.CustomNumFmt)
		})
	}
}

func TestXLSX(t *testing.T) {
	t.Parallel()
	x, err := NewXLSX(DMY)
	require.NoError(t, err)
	require.NoError(t, x.Header(cols))
	for _, r := range rows {
		require.NoError(t, x.Row(r))
	}
	var b bytes.Buffer
	_, err = x.WriteTo(&b)
	require.NoError(t, err)
	require.NoError(t, x.Close())

	f, err := excelize.OpenReader(&b)
	require.NoError(t, err)
	defer f.Close() //nolint:errcheck // test
	got, err := f.GetRows("Sheet1")
	require.NoError(t, err)
	assert.Equal(t, []string{"ID", "NAME", "D", "AMOUNT", "B", "TS", "T"}, got[0])
	assert.Equal(t, "29.02.2024", got[1][2])
	assert.Equal(t, "01.03.2024 10:11:12.0000 UTC", got[1][5], "with a time zone, text")
	assert.Equal(t, "Иванов; \"Пётр\"", got[1][1])
	assert.Equal(t, "12.5", got[1][3])

	raw, err := f.GetCellValue("Sheet1", "C2", excelize.Options{RawCellValue: true})
	require.NoError(t, err)
	assert.Equal(t, "45351", raw, "dates are stored as Excel serial numbers")
}

func TestNumber(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want any
	}{
		{"12.50", 12.5},
		{"-7", -7.0},
		{"123456789012345", 123456789012345.0},
		{"1234567890123456", "1234567890123456"},
		{"-12345678901234567890123456", "-12345678901234567890123456"},
		{"0.00012345678901234567", "0.00012345678901234567"},
		{"1000000000000000000.00", 1e18},
		{"0.00", 0.0},
		{"1.5E+10", 1.5e10},
		{"1E+400", "1E+400"},
		{"1E-400", "1E-400"},
		{"NaN", "NaN"},
		{"Infinity", "Infinity"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, number(tt.in))
		})
	}
}

func TestXLSXCell(t *testing.T) {
	t.Parallel()
	x, err := NewXLSX(DMY)
	require.NoError(t, err)
	defer x.Close() //nolint:errcheck // test

	old := time.Date(1899, 12, 31, 10, 11, 12, 0, time.UTC)
	assert.Equal(t, "31.12.1899", x.cell(old, "DATE"))
	assert.Equal(t, "31.12.1899 10:11:12.0000", x.cell(old, "TIMESTAMP"))
	first := time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, excelize.Cell{StyleID: x.date, Value: first}, x.cell(first, "DATE"))
	assert.InDelta(t, 0.1, x.cell(float64(float32(0.1)), "FLOAT"), 0, "as the grid shows it")

	fits := strings.Repeat("я", excelize.TotalCellChars)
	assert.Equal(t, fits, x.cell(fits, "BLOB"))
	assert.Zero(t, x.Shortened())
	assert.Equal(t, fits, x.cell(fits+"ю", "BLOB"))
	assert.Equal(t, "я"+strings.Repeat("😀", (excelize.TotalCellChars-1)/2), x.cell("я"+strings.Repeat("😀", excelize.TotalCellChars), "VARYING"))
	assert.Equal(t, int64(2), x.Shortened())
}
