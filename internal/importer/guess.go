package importer

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// sniffBytes is how much of a CSV file Guess reads.
const sniffBytes = 64 << 10

// Guess gives the options of a file from its extension and, for text, its
// first line: the delimiter that occurs most, ";" by default. A .txt or
// .prn file without delimiters is read as fixed-width text.
func Guess(path string) (FileOptions, error) {
	o := FileOptions{Path: path, Encoding: EncodingAuto, Quote: true, Header: true, HeaderRow: 1}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".xlsx":
		o.Format = FormatXLSX
		return o, nil
	case ".dbf":
		o.Format = FormatDBF
		return o, nil
	}
	o.Format, o.Delimiter = FormatCSV, ";"
	f, err := os.Open(path) //nolint:gosec // a file the user picked
	if err != nil {
		return o, fmt.Errorf("open %s: %w", filepath.Base(path), err)
	}
	defer f.Close() //nolint:errcheck // read only
	buf := make([]byte, sniffBytes)
	n, err := io.ReadFull(f, buf)
	if err != nil && !isEOF(err) && n == 0 {
		return o, fmt.Errorf("read %s: %w", filepath.Base(path), err)
	}
	o.Delimiter = sniffDelimiter(buf[:n])
	if o.Delimiter == "" {
		o.Delimiter = ";"
		if ext := strings.ToLower(filepath.Ext(path)); ext == ".txt" || ext == ".prn" {
			o.Format, o.Quote = FormatFixed, false
		}
	}
	return o, nil
}

// sniffDelimiter gives the delimiter that occurs most in the first line,
// "" when there is none.
func sniffDelimiter(data []byte) string {
	for line := range bytes.Lines(data) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		best, most := "", 0
		for _, d := range []string{";", `\t`, ",", "|"} {
			c := d[0]
			if d == `\t` {
				c = '\t'
			}
			if n := bytes.Count(line, []byte{c}); n > most {
				best, most = d, n
			}
		}
		return best
	}
	return ""
}
