package importer

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// BadRow is an error of one row of a source: Next returns it with the values
// it could read, and the rows after it can still be read.
type BadRow struct{ reason string }

func (e *BadRow) Error() string { return e.reason }

var (
	errAfterQuote = &BadRow{"text after a closing quote"}
	errOpenQuote  = &BadRow{"a quote is not closed"}
)

// csvReader splits delimited text into rows. Unlike encoding/csv it survives
// a broken quote: the row is reported and reading goes on from the next line,
// so one quote does not swallow the rest of the file.
type csvReader struct {
	r     *bufio.Reader
	delim string
	quote bool // values may be in double quotes
	// literal takes a field with a broken quote as it is written. A range
	// copied from Excel is so: only cells with line breaks are quoted there.
	literal bool

	returned []string // lines to read again
	next     int      // number of the last line read
	row      int      // number of the first line of the last row
}

// line reads a line without its end.
func (c *csvReader) line() (string, error) {
	if len(c.returned) > 0 {
		l := c.returned[0]
		c.returned = c.returned[1:]
		c.next++
		return l, nil
	}
	l, err := c.r.ReadString('\n')
	if err != nil && (!isEOF(err) || l == "") {
		return "", err
	}
	c.next++
	return strings.TrimSuffix(strings.TrimSuffix(l, "\n"), "\r"), nil
}

func (c *csvReader) giveBack(lines []string) {
	c.returned = append(append([]string(nil), lines...), c.returned...)
	c.next -= len(lines)
}

// read returns the next row; blank lines are skipped.
func (c *csvReader) read() ([]string, error) {
	first := ""
	for {
		var err error
		if first, err = c.line(); err != nil {
			return nil, err
		}
		if strings.TrimSpace(first) != "" || strings.Contains(first, c.delim) {
			break
		}
	}
	c.row = c.next
	if !c.quote {
		return strings.Split(first, c.delim), nil
	}

	var row, taken []string // taken are the lines of the row after the first
	rest := first
	for {
		var value string
		more := false
		quoted := strings.HasPrefix(rest, `"`)
		if quoted {
			v, after, lines, err := c.quoted(rest)
			var bad *BadRow
			switch {
			case err == nil:
				value, taken = v, append(taken, lines...)
				rest, more = strings.CutPrefix(after, c.delim)
			case !errors.As(err, &bad):
				return nil, err
			case c.literal:
				c.giveBack(lines)
				quoted = false
			default:
				c.giveBack(append(taken, lines...))
				return strings.Split(first, c.delim), bad
			}
		}
		if !quoted {
			value, rest, more = strings.Cut(rest, c.delim)
		}
		row = append(row, value)
		if !more {
			return row, nil
		}
	}
}

// quoted reads a value in quotes at the start of s. after is what follows it
// in its last line, lines are those read on the way.
func (c *csvReader) quoted(s string) (value, after string, lines []string, err error) {
	var b strings.Builder
	s = s[1:]
	for {
		text, tail, found := strings.Cut(s, `"`)
		b.WriteString(text)
		switch {
		case !found:
			l, err := c.line()
			if isEOF(err) {
				return "", "", lines, errOpenQuote
			}
			if err != nil {
				return "", "", lines, err
			}
			b.WriteByte('\n')
			lines, s = append(lines, l), l
		case strings.HasPrefix(tail, `"`):
			b.WriteByte('"')
			s = tail[1:]
		case tail == "" || strings.HasPrefix(tail, c.delim):
			return b.String(), tail, lines, nil
		default:
			return "", "", lines, errAfterQuote
		}
	}
}

// checkWidth finds a row with fewer or more fields than there are columns.
// Empty fields past the last column lose nothing.
func checkWidth(row []string, columns int) error {
	if len(row) < columns || len(row) > columns && !blank(row[columns:]) {
		return &BadRow{fmt.Sprintf("%d fields instead of %d", len(row), columns)}
	}
	return nil
}

func newCSVReader(r io.Reader, delim string, quote bool) *csvReader {
	return &csvReader{r: bufio.NewReaderSize(r, 64<<10), delim: delim, quote: quote, literal: delim == "\t"}
}
