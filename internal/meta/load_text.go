package meta

import (
	"database/sql"
	"fmt"
	"strings"
)

// The driver reads every BLOB with at least two round trips of its own
// (open, get segment, close), unless the server sends BLOBs inline
// (Firebird 5.0.3+). Thousands of procedure sources then take minutes over
// a slow network. So text up to a length comes cast to VARCHAR, inside the
// row, and only longer text comes as a BLOB.
//
// A VARCHAR is at most 32765 bytes, a row at most 64 KB, and UTF8 takes up
// to 4 bytes a character.
const (
	sourceChars  = 8191 // routine, trigger and view bodies: the longest UTF8 VARCHAR
	packageChars = 6000 // package header and body, two in a row
	shortChars   = 2000 // descriptions, DEFAULT, CHECK, COMPUTED BY
)

// blobText is a text BLOB column read as two: the text cast to VARCHAR
// when short enough, the BLOB otherwise.
type blobText struct {
	short, long sql.NullString
}

func (t *blobText) String() string {
	if t.short.Valid {
		return t.short.String
	}
	return t.long.String
}

func (t *blobText) Valid() bool { return t.short.Valid || t.long.Valid }

func (t *blobText) trimmed() string { return strings.TrimSpace(t.String()) }

// body is text for a routine, trigger or view body: nulls without bodies.
func (l *loader) body(col string, chars int) string {
	if !l.bodies {
		return "null, null"
	}
	return l.text(col, chars)
}

// text returns the two select expressions of a text BLOB column for
// blobText. With plainBlobs, it reads the BLOB as is: the fallback for a
// database whose metadata text does not convert to UTF8.
func (l *loader) text(col string, chars int) string {
	if l.plainBlobs {
		return col + ", null"
	}
	return fmt.Sprintf(
		"iif(char_length(%[1]s) <= %[2]d, cast(%[1]s as varchar(%[2]d) character set utf8), null), "+
			"iif(char_length(%[1]s) > %[2]d, %[1]s, null)", col, chars)
}
