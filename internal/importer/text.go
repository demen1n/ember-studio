package importer

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/transform"
)

// Encodings of text sources.
const (
	EncodingAuto   = "auto"
	EncodingUTF8   = "UTF-8"
	EncodingCP1251 = "CP1251"
	EncodingCP866  = "CP866"
)

const sampleSize = 64 << 10

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

func isEOF(err error) bool { return errors.Is(err, io.EOF) }

func charmapOf(name string) (encoding.Encoding, error) {
	switch strings.ToUpper(name) {
	case EncodingUTF8, "UTF8", "":
		return nil, nil
	case EncodingCP1251, "WINDOWS-1251", "WIN1251":
		return charmap.Windows1251, nil
	case EncodingCP866, "DOS866", "IBM866":
		return charmap.CodePage866, nil
	default:
		return nil, fmt.Errorf("encoding %q: %w", name, ErrFormat)
	}
}

// DetectEncoding guesses the encoding of a text sample: UTF-8 when it is
// valid UTF-8, else CP1251 or CP866 by where the Cyrillic letters fall.
func DetectEncoding(sample []byte) string {
	if bytes.HasPrefix(sample, utf8BOM) || validUTF8(sample) {
		return EncodingUTF8
	}
	var cp1251, cp866 int
	for _, b := range sample {
		switch {
		case b >= 0xE0 && b <= 0xEF: // lower case in both
			cp1251++
			cp866++
		case b >= 0xC0: // А-Я, р-я in CP1251; box drawing, Ёё in CP866
			cp1251++
			if b == 0xF0 || b == 0xF1 {
				cp866++
			}
		case b >= 0x80 && b <= 0xAF: // А-п in CP866; symbols in CP1251
			cp866++
		}
	}
	if cp866 > cp1251 {
		return EncodingCP866
	}
	return EncodingCP1251
}

// validUTF8 accepts a sample cut in the middle of a character.
func validUTF8(b []byte) bool {
	for i := 0; i < utf8.UTFMax && len(b) > 0; i++ {
		if utf8.Valid(b) {
			return true
		}
		b = b[:len(b)-1]
	}
	return utf8.Valid(b)
}

// resolveEncoding turns "auto" into the detected encoding of a file.
func resolveEncoding(path, enc string) (string, error) {
	if enc != "" && enc != EncodingAuto {
		return enc, nil
	}
	f, err := os.Open(path) //nolint:gosec // a file the person picked
	if err != nil {
		return "", fmt.Errorf("open source: %w", err)
	}
	defer f.Close() //nolint:errcheck // read only
	buf := make([]byte, sampleSize)
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !isEOF(err) {
		return "", fmt.Errorf("read source: %w", err)
	}
	return DetectEncoding(buf[:n]), nil
}

// textReader opens a text file decoded to UTF-8, without a BOM.
func textReader(path, enc string) (io.Reader, *os.File, error) {
	cm, err := charmapOf(enc)
	if err != nil {
		return nil, nil, err
	}
	f, err := os.Open(path) //nolint:gosec // a file the person picked
	if err != nil {
		return nil, nil, fmt.Errorf("open source: %w", err)
	}
	br := bufio.NewReaderSize(f, 256<<10)
	if head, _ := br.Peek(3); bytes.Equal(head, utf8BOM) {
		_, _ = br.Discard(3)
	}
	if cm == nil {
		return br, f, nil
	}
	return transform.NewReader(br, cm.NewDecoder()), f, nil
}
