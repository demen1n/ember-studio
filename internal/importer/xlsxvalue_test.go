package importer

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestXLSXValues(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		value  any
		format string
		want   string
	}{
		{"two decimals shown", 1234.5678, "0.00", "1234.5678"},
		{"none shown", 12.7, "0", "12.7"},
		{"percent", 0.126, "0%", "0.126"},
		{"thousands", 1234567.891, "#,##0.00", "1234567.891"},
		{"currency", -1500.5, `#,##0.00" ₽";[Red]-#,##0.00" ₽"`, "-1500.5"},
		{"float noise", 0.1 + 0.2, "0.0", "0.3"},
		{"16 digits", 1234567890123456, "0", "1234567890123456"},
		{"19 digits", 1234567890123456789, "General", "1234567890123456789"},
		{"a long fraction", 100.0 / 3, "0.00", "33.3333333333333"},
		{"a tiny one", 1.0 / 3e10, "0.00", "0.0000000000333333333333333"},
		{"an article number", "1E5", "0", "1E5"},
		{"scientific", 12345678, "0.00E+00", "12345678"},
		{"date", 45293, "dd.mm.yyyy", "2024-01-02"},
		{"date with a locale and text", 45293, `[$-419]d mmmm yyyy" г.";@`, "2024-01-02"},
		{"time behind a date format", 45293.75, "dd.mm.yyyy", "2024-01-02 18:00:00"},
		{"date and time", 45293.430902778, "dd.mm.yyyy hh:mm", "2024-01-02 10:20:30"},
		{"milliseconds", 45293.4309041667, "hh:mm:ss.000", "2024-01-02 10:20:30.12"},
		{"time", 0.4309027778, "h:mm", "10:20:30"},
		{"the first day", 1, "dd.mm.yyyy", "1900-01-01"},
		{"before the false leap day", 59, "dd.mm.yyyy", "1900-02-28"},
		{"after it", 61, "dd.mm.yyyy", "1900-03-01"},
		{"duration", 1.5, "[h]:mm", "36:00:00"},
		{"negative date", -5, "dd.mm.yyyy", "-5"},
		{"text with zeros", "00123", "0.00", "00123"},
		{"text in a date format", "нет", "dd.mm.yyyy", "нет"},
		{"digits as text in a date format", "45293", "dd.mm.yyyy", "45293"},
		{"boolean", true, "0", "TRUE"},
	}
	f := excelize.NewFile()
	defer f.Close() //nolint:errcheck // test
	require.NoError(t, f.SetSheetRow("Sheet1", "A1", &[]string{"V"}))
	for i, tt := range tests {
		cell, err := excelize.CoordinatesToCellName(1, i+2)
		require.NoError(t, err)
		style, err := f.NewStyle(&excelize.Style{CustomNumFmt: &tt.format})
		require.NoError(t, err)
		require.NoError(t, f.SetCellValue("Sheet1", cell, tt.value))
		require.NoError(t, f.SetCellStyle("Sheet1", cell, cell, style))
	}
	path := filepath.Join(t.TempDir(), "v.xlsx")
	require.NoError(t, f.SaveAs(path))

	_, rows, _ := readAll(t, FileOptions{Path: path, Format: FormatXLSX, HeaderRow: 1})
	require.Len(t, rows, len(tests))
	for i, tt := range tests {
		assert.Equal(t, tt.want, rows[i][0], tt.name)
	}
}

func TestXLSX1904(t *testing.T) {
	t.Parallel()
	f := excelize.NewFile()
	defer f.Close() //nolint:errcheck // test
	yes, builtIn := true, 14
	require.NoError(t, f.SetWorkbookProps(&excelize.WorkbookPropsOptions{Date1904: &yes}))
	style, err := f.NewStyle(&excelize.Style{NumFmt: builtIn})
	require.NoError(t, err)
	require.NoError(t, f.SetCellValue("Sheet1", "A1", 43831))
	require.NoError(t, f.SetCellStyle("Sheet1", "A1", "A1", style))
	path := filepath.Join(t.TempDir(), "v.xlsx")
	require.NoError(t, f.SaveAs(path))
	_, rows, _ := readAll(t, FileOptions{Path: path, Format: FormatXLSX})
	assert.Equal(t, [][]string{{"2024-01-02"}}, rows)
}

func TestCodeKind(t *testing.T) {
	t.Parallel()
	for code, want := range map[string]int{
		"General": fmtPlain, `0.00" days"`: fmtPlain, `0.00\d`: fmtPlain, "_d0_)": fmtPlain, "[Red]0": fmtPlain, "0;[Red]d": fmtPlain,
		"yyyy": fmtDate, "[Red]DD/MM": fmtDate, `"до "h:mm AM/PM`: fmtDate, "[hh]:mm": fmtElapsed, "[ss]": fmtElapsed, `0"`: fmtPlain,
	} {
		assert.Equal(t, want, codeKind(code), code)
	}
}
