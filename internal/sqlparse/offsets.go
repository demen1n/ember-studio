package sqlparse

import (
	"strings"
	"unicode/utf8"
)

// ByteOffset converts an offset in UTF-16 code units, as editors count, to a
// byte offset in src. Offsets past the end clamp to len(src).
func ByteOffset(src string, u16 int) int {
	n := 0
	for i, r := range src {
		if n >= u16 {
			return i
		}
		n += utf16Len(r)
	}
	return len(src)
}

// UTF16Offset converts a byte offset in src to UTF-16 code units.
func UTF16Offset(src string, byteOffset int) int {
	n := 0
	for _, r := range src[:min(byteOffset, len(src))] {
		n += utf16Len(r)
	}
	return n
}

func utf16Len(r rune) int {
	if r >= 0x10000 {
		return 2
	}
	return 1
}

// PositionOffset converts a server error position (1-based line and column)
// to a byte offset in stmt. Firebird counts columns in bytes of the
// connection charset: in UTF8 that is bytes of stmt, in single-byte
// charsets characters.
func PositionOffset(stmt string, line, column int, utf8Conn bool) int {
	start := 0
	for l := 1; l < line; l++ {
		i := strings.IndexByte(stmt[start:], '\n')
		if i < 0 {
			return len(stmt)
		}
		start += i + 1
	}

	rest := stmt[start:]
	if end := strings.IndexByte(rest, '\n'); end >= 0 {
		rest = rest[:end]
	}
	if utf8Conn {
		return start + min(max(column-1, 0), len(rest))
	}
	off := 0
	for c := 1; c < column && off < len(rest); c++ {
		_, size := utf8.DecodeRuneInString(rest[off:])
		off += size
	}
	return start + off
}

// UTF16Offsets converts ascending byte offsets of src to UTF-16 code units
// in one pass.
func UTF16Offsets(src string, byteOffsets []int) []int {
	out := make([]int, len(byteOffsets))
	n, k := 0, 0
	for i, r := range src {
		for k < len(byteOffsets) && byteOffsets[k] <= i {
			out[k] = n
			k++
		}
		n += utf16Len(r)
	}
	for ; k < len(byteOffsets); k++ {
		out[k] = n
	}
	return out
}
