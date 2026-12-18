package export

import (
	"bytes"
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
		name string
		df   DateFormat
		row  string
	}{
		{"dmy", DMY, "1;\"Иванов; \"\"Пётр\"\"\";29.02.2024;12.50;0x0102;01.03.2024 10:11:12.0000 UTC;10:11:12.0000\r\n"},
		{"iso", ISO, "1;\"Иванов; \"\"Пётр\"\"\";2024-02-29;12.50;0x0102;2024-03-01 10:11:12.0000 UTC;10:11:12.0000\r\n"},
		{"unset is dmy", "", "1;\"Иванов; \"\"Пётр\"\"\";29.02.2024;12.50;0x0102;01.03.2024 10:11:12.0000 UTC;10:11:12.0000\r\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var b bytes.Buffer
			w, err := NewCSV(&b, tt.df)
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
