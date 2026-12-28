package query

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// BlobRef stands in a row for a BLOB that is too big to send with the page,
// or binary. The full value is kept by the cursor; see Doc.Blob.
type BlobRef struct {
	Blob    string `json:"blob"` // "text" or "binary"
	Size    int    `json:"size"` // bytes
	Preview string `json:"preview,omitempty"`
	Hash    string `json:"hash,omitempty"` // of a text, to tell whether it changed
}

const (
	maxInlineText = 1000 // runes of a text BLOB sent with the page
	previewRunes  = 200
	maxSafeInt    = 1<<53 - 1 // JavaScript numbers are exact up to here
)

// TextCell returns the cell of a text BLOB: the text or a BlobRef.
func TextCell(s string) any {
	c, _ := encode(s, "BLOB")
	return c
}

// Cell returns a driver value as a cell; typ is what the driver calls its
// type. The full value of a BlobRef is not kept.
func Cell(v any, typ string) any {
	switch s, ok := v.(string); {
	case ok && slices.Contains(exactTypes, typ):
		return fixedPoint(s)
	default:
		c, _ := encode(v, typ)
		return c
	}
}

// exactTypes are the integers, which NUMERIC and DECIMAL are stored as.
var exactTypes = []string{"SHORT", "LONG", "INT64", "INT128"}

// encode turns a driver value into a JSON-friendly cell. keep reports that
// the full value must be kept for Doc.Blob.
func encode(v any, typ string) (cell any, keep bool) {
	switch v := v.(type) {
	case nil, bool:
		return v, false
	case int64:
		if v > maxSafeInt || v < -maxSafeInt {
			return strconv.FormatInt(v, 10), false
		}
		return v, false
	case float64:
		return encodeFloat(v, typ), false
	case string:
		if typ == "BLOB" && utf8.RuneCountInString(v) > maxInlineText {
			return BlobRef{Blob: "text", Size: len(v), Preview: prefix(v, previewRunes), Hash: hash(v)}, true
		}
		return v, false
	case []byte:
		if typ == "BLOB" {
			return BlobRef{Blob: "binary", Size: len(v)}, true
		}
		return "0x" + hex.EncodeToString(v), false
	case time.Time:
		return FormatTime(v, typ), false
	default:
		return fmt.Sprint(v), false
	}
}

func hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:16])
}

func encodeFloat(v float64, typ string) any {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return strconv.FormatFloat(v, 'g', -1, 64)
	}
	if typ == "FLOAT" {
		// The driver widens FLOAT to float64; print it as the float32 it is.
		v, _ = strconv.ParseFloat(strconv.FormatFloat(v, 'g', -1, 32), 64)
	}
	return v
}

// FormatTime prints a date or time value with Firebird's precision.
func FormatTime(t time.Time, typ string) string {
	switch typ {
	case "DATE":
		return t.Format(time.DateOnly)
	case "TIME":
		return t.Format("15:04:05.0000")
	case "TIME WITH TIMEZONE":
		return t.Format("15:04:05.0000 ") + t.Location().String()
	case "TIMESTAMP WITH TIMEZONE":
		return t.Format("2006-01-02 15:04:05.0000 ") + t.Location().String()
	default:
		return t.Format("2006-01-02 15:04:05.0000")
	}
}

func prefix(s string, runes int) string {
	for i := range s {
		if runes == 0 {
			return s[:i]
		}
		runes--
	}
	return s
}

// fixedPoint turns -1.25E-7 into -0.000000125; what has no negative exponent
// is returned as it is.
func fixedPoint(s string) string {
	mantissa, e, ok := strings.Cut(s, "E-")
	exp, err := strconv.Atoi(e)
	if !ok || err != nil {
		return s
	}
	digits, negative := strings.CutPrefix(mantissa, "-")
	whole, frac, _ := strings.Cut(digits, ".")
	digits = whole + frac
	zeros := exp + len(frac) - len(digits)
	if zeros < 0 {
		return s // the driver does not write such
	}
	out := "0." + strings.Repeat("0", zeros) + digits
	if negative {
		return "-" + out
	}
	return out
}
