package api

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
)

// octetsCharset is the character set of columns that hold bytes, not text:
// UUIDs, hashes.
const octetsCharset = "OCTETS"

var errNotBytes = errors.New("ожидаются байты: 0x и чётное число шестнадцатеричных цифр либо UUID")

func isOctets(f *meta.Field) bool { return f.Type.Charset == octetsCharset && !isBinaryBlob(f) }

// octetColumns are the columns of a table that hold bytes.
type octetColumns map[string]bool

func octetsOf(t *meta.Table) octetColumns {
	out := octetColumns{}
	for _, f := range t.Fields {
		if isOctets(f) {
			out[f.Name] = true
		}
	}
	return out
}

// param is the value of a column as the server takes it. Results show bytes as
// 0x...: sent like that they would be stored as this text.
func (o octetColumns) param(c ColumnValue) (any, error) {
	if c.Value == nil {
		return nil, nil
	}
	if !o[c.Column] {
		return *c.Value, nil
	}
	b, err := parseBytes(*c.Value)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", c.Column, err)
	}
	return b, nil
}

type setValue struct {
	column string
	value  any
}

// set lists what an edit writes: typed values, then files.
func (o octetColumns) set(e RowEdit) ([]setValue, error) {
	out := make([]setValue, 0, len(e.Values)+len(e.Files))
	for _, c := range e.Values {
		v, err := o.param(c)
		if err != nil {
			return nil, err
		}
		out = append(out, setValue{c.Column, v})
	}
	for _, f := range e.Files {
		out = append(out, setValue{f.Column, f.data})
	}
	return out, nil
}

// parseBytes reads bytes as results show them, 0x and hexadecimal digits, or
// a UUID with dashes.
func parseBytes(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	digits, ok := strings.CutPrefix(strings.ToLower(s), "0x")
	if p := strings.Split(s, "-"); !ok && len(s) == 36 && len(p) == 5 &&
		len(p[0]) == 8 && len(p[1]) == 4 && len(p[2]) == 4 && len(p[3]) == 4 {
		digits, ok = strings.Join(p, ""), true
	}
	b, err := hex.DecodeString(digits)
	if !ok || err != nil {
		return nil, errNotBytes
	}
	return b, nil
}
