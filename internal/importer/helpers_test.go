package importer

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
	"golang.org/x/text/encoding/charmap"
)

func writeFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(p, data, 0o600))
	return p
}

func cp1251(t *testing.T, s string) []byte {
	t.Helper()
	b, err := charmap.Windows1251.NewEncoder().String(s)
	require.NoError(t, err)
	return []byte(b)
}

type dbfField struct {
	name   string
	typ    byte
	length int
	dec    int
}

// writeDBF writes a dBase III file; ldid names the code page (0xC9 for
// CP1251, 0x65 for CP866). A row starting with "*" is a deleted record.
func writeDBF(t *testing.T, ldid byte, fields []dbfField, rows [][]string, enc *charmap.Charmap) string {
	t.Helper()
	recLen := 1
	for _, f := range fields {
		recLen += f.length
	}
	var b bytes.Buffer
	head := make([]byte, 32)
	head[0], head[1], head[2], head[3] = 0x03, 124, 1, 2
	binary.LittleEndian.PutUint32(head[4:], uint32(len(rows)))           //nolint:gosec // test data
	binary.LittleEndian.PutUint16(head[8:], uint16(32+32*len(fields)+1)) //nolint:gosec // test data
	binary.LittleEndian.PutUint16(head[10:], uint16(recLen))             //nolint:gosec // test data
	head[29] = ldid
	b.Write(head)
	for _, f := range fields {
		d := make([]byte, 32)
		copy(d, f.name)
		d[11], d[16], d[17] = f.typ, byte(f.length), byte(f.dec) //nolint:gosec // test data
		b.Write(d)
	}
	b.WriteByte(0x0D)
	for _, r := range rows {
		flag := byte(' ')
		if len(r) > 0 && r[0] == "*" {
			flag, r = '*', r[1:]
		}
		b.WriteByte(flag)
		for i, f := range fields {
			v, err := enc.NewEncoder().String(r[i])
			require.NoError(t, err)
			cell := bytes.Repeat([]byte(" "), f.length)
			if f.typ == 'N' {
				copy(cell[f.length-len(v):], v)
			} else {
				copy(cell, v)
			}
			b.Write(cell)
		}
	}
	b.WriteByte(0x1A)
	return writeFile(t, "t.dbf", b.Bytes())
}

func writeXLSX(t *testing.T, rows [][]any) string {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close() //nolint:errcheck // test
	_, err := f.NewSheet("Данные")
	require.NoError(t, err)
	for i, r := range rows {
		cell, err := excelize.CoordinatesToCellName(1, i+1)
		require.NoError(t, err)
		require.NoError(t, f.SetSheetRow("Данные", cell, &r))
	}
	p := filepath.Join(t.TempDir(), "t.xlsx")
	require.NoError(t, f.SaveAs(p))
	return p
}
