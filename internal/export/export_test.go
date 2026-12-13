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
	cols = []query.Column{{Name: "ID", Type: "LONG"}, {Name: "NAME", Type: "VARYING"}, {Name: "D", Type: "DATE"}, {Name: "AMOUNT", Type: "INT64"}, {Name: "B", Type: "BLOB"}}
	rows = [][]any{
		{int64(1), "Иванов; \"Пётр\"", time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC), "12.50", []byte{1, 2}},
		{int64(2), nil, nil, nil, "text blob"},
	}
)

func TestCSV(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	w, err := NewCSV(&b)
	require.NoError(t, err)
	require.NoError(t, w.Header(cols))
	for _, r := range rows {
		require.NoError(t, w.Row(r))
	}
	require.NoError(t, w.Close())

	want := "\uFEFFID;NAME;D;AMOUNT;B\r\n" +
		"1;\"Иванов; \"\"Пётр\"\"\";2024-02-29;12.50;0x0102\r\n" +
		"2;;;;text blob\r\n"
	assert.Equal(t, want, b.String())
}

func TestXLSX(t *testing.T) {
	t.Parallel()
	x, err := NewXLSX()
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
	assert.Equal(t, []string{"ID", "NAME", "D", "AMOUNT", "B"}, got[0])
	assert.Equal(t, "Иванов; \"Пётр\"", got[1][1])
	assert.Equal(t, "12.5", got[1][3])

	raw, err := f.GetCellValue("Sheet1", "C2", excelize.Options{RawCellValue: true})
	require.NoError(t, err)
	assert.Equal(t, "45351", raw, "dates are stored as Excel serial numbers")
}
