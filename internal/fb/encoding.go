package fb

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
)

// ErrUnencodable is returned for text that the connection character set
// cannot hold.
var ErrUnencodable = errors.New("not in the connection character set")

// encodings are the character sets the driver converts text to; the
// others (UTF8, NONE, OCTETS...) take the bytes as they are.
var encodings = map[string]encoding.Encoding{
	"SJIS_0208": japanese.ShiftJIS, "EUCJ_0208": japanese.EUCJP,
	"ISO8859_1": charmap.ISO8859_1, "ISO8859_2": charmap.ISO8859_2, "ISO8859_3": charmap.ISO8859_3,
	"ISO8859_4": charmap.ISO8859_4, "ISO8859_5": charmap.ISO8859_5, "ISO8859_6": charmap.ISO8859_6,
	"ISO8859_7": charmap.ISO8859_7, "ISO8859_8": charmap.ISO8859_8, "ISO8859_9": charmap.ISO8859_9,
	"ISO8859_13": charmap.ISO8859_13, "KSC_5601": korean.EUCKR,
	"WIN1250": charmap.Windows1250, "WIN1251": charmap.Windows1251, "WIN1252": charmap.Windows1252,
	"WIN1253": charmap.Windows1253, "WIN1254": charmap.Windows1254, "WIN1255": charmap.Windows1255,
	"WIN1256": charmap.Windows1256, "WIN1257": charmap.Windows1257, "WIN1258": charmap.Windows1258,
	"KOI8R": charmap.KOI8R, "KOI8U": charmap.KOI8U,
	"BIG_5": traditionalchinese.Big5, "GB_2312": simplifiedchinese.HZGB2312,
}

// CheckText reports text that the driver would not convert to a
// character set. The driver refuses such text too, but only when the
// statement runs and without naming the character.
func CheckText(charset, s string) error {
	enc := encodings[strings.ToUpper(charset)]
	if enc == nil {
		return nil
	}
	e := enc.NewEncoder()
	if _, err := e.String(s); err == nil {
		return nil
	}
	for _, r := range s {
		e.Reset()
		if _, err := e.String(string(r)); err != nil {
			return fmt.Errorf("character «%c» (U+%04X) is %w %s", r, r, ErrUnencodable, charset)
		}
	}
	return fmt.Errorf("%s: %w", charset, ErrUnencodable)
}

// DecodeText converts bytes of an unknown character set, such as text in a
// binary BLOB, and returns the character set it took: UTF8 when the bytes
// are valid UTF-8, otherwise the first of charsets that has a conversion.
// Text in a one-byte character set is hardly ever valid UTF-8. For plain
// ASCII, and when nothing fits, the returned character set is empty.
func DecodeText(b []byte, charsets ...string) (text, charset string) {
	if utf8.Valid(b) {
		if utf8.RuneCount(b) != len(b) {
			charset = "UTF8"
		}
		return string(b), charset
	}
	for _, cs := range charsets {
		cs = strings.ToUpper(cs)
		enc := encodings[cs]
		if enc == nil {
			continue
		}
		if out, err := enc.NewDecoder().Bytes(b); err == nil {
			return string(out), cs
		}
	}
	return strings.ToValidUTF8(string(b), "\uFFFD"), ""
}

// EncodeText is the reverse of DecodeText, for text kept in a binary BLOB:
// it converts s to the first of charsets that has a conversion. Text that
// this character set cannot hold stays in UTF-8, which DecodeText tells by
// itself, rather than lose characters.
func EncodeText(s string, charsets ...string) []byte {
	for _, cs := range charsets {
		cs = strings.ToUpper(cs)
		if cs == "UTF8" {
			break
		}
		enc := encodings[cs]
		if enc == nil {
			continue
		}
		if out, err := enc.NewEncoder().Bytes([]byte(s)); err == nil {
			return out
		}
		break
	}
	return []byte(s)
}
