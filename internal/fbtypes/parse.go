package fbtypes

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ParseFormat says how text values of a file are written.
type ParseFormat struct {
	// DateOrder is how numeric dates are ordered besides ISO and YYYYMMDD,
	// which are always read: "DMY" (31.12.2024, 31/12/2024) or "MDY"
	// (12/31/2024).
	DateOrder    string `json:"dateOrder"`
	DecimalComma bool   `json:"decimalComma"` // 1234,5 instead of 1234.5
}

// ErrValue is returned for text that does not fit a type.
var ErrValue = errors.New("value does not fit the type")

// Parse converts text to a value of the type for a statement parameter:
// int64, float64, bool, time.Time, or string for exact numbers beyond
// int64, text and types the server parses itself. Lengths and ranges are
// checked here, before the value is sent. An empty text is nil for
// every type but text ones.
func (t Type) Parse(s string, f ParseFormat) (any, error) {
	if t.IsText() || t.IsBinaryString() {
		return t.parseText(s)
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	switch t.Code {
	case CodeSmallint, CodeInteger, CodeInt64, CodeInt128:
		return t.parseExact(s, f)
	case CodeFloat, CodeDouble, CodeDecFloat16, CodeDecFloat34:
		return t.parseFloat(s, f)
	case CodeBoolean:
		return parseBool(s)
	case CodeDate, CodeTimestamp, CodeTime:
		return t.parseTime(s, f)
	default: // time zones, blobs of other sub-types: the server parses
		return s, nil
	}
}

// parseFloat reads FLOAT and DOUBLE PRECISION as float64, DECFLOAT as
// checked text the server converts without loss.
func (t Type) parseFloat(s string, f ParseFormat) (any, error) {
	n := number(s, f)
	v, err := strconv.ParseFloat(n, 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) || t.Code != CodeDecFloat16 && t.Code != CodeDecFloat34 && math.IsInf(v, 0) {
		return nil, fmt.Errorf("%q: %w %s", s, ErrValue, t.SQL())
	}
	if t.Code == CodeDecFloat16 || t.Code == CodeDecFloat34 {
		return n, nil
	}
	return v, nil
}

func (t Type) parseText(s string) (any, error) {
	switch {
	case t.Code == CodeBlob:
		return s, nil
	case t.IsBinaryString() && len(s) > t.Length:
		return nil, fmt.Errorf("%d bytes: %w %s", len(s), ErrValue, t.SQL())
	case !t.IsBinaryString() && t.CharLength > 0 && utf8.RuneCountInString(s) > t.CharLength:
		return nil, fmt.Errorf("%d characters: %w %s", utf8.RuneCountInString(s), ErrValue, t.SQL())
	}
	return s, nil
}

// number removes spaces and turns a decimal comma into a point.
func number(s string, f ParseFormat) string {
	s = strings.NewReplacer(" ", "", " ", "", " ", "").Replace(s)
	if f.DecimalComma {
		s = strings.ReplaceAll(s, ",", ".")
	}
	return s
}

// exactDigits gives the digits of the integer part and the scale of a
// fixed point type.
func (t Type) exactDigits() (whole, scale int) {
	p := t.Precision
	if p == 0 {
		p = map[int]int{CodeSmallint: 4, CodeInteger: 9, CodeInt64: 18, CodeInt128: 38}[t.Code]
	}
	return p + t.Scale, -t.Scale
}

var (
	maxInt128 = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 127), big.NewInt(1))
	minInt128 = new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 127))
)

var intLimits = map[int]int64{CodeSmallint: math.MaxInt16, CodeInteger: math.MaxInt32, CodeInt64: math.MaxInt64}

func (t Type) parseExact(s string, f ParseFormat) (any, error) {
	bad := fmt.Errorf("%q: %w %s", s, ErrValue, t.SQL())
	sign, intPart, frac, ok := splitNumber(number(s, f))
	if !ok {
		return nil, bad
	}
	intPart, frac = strings.TrimLeft(intPart, "0"), strings.TrimRight(frac, "0")
	if t.Scale == 0 && t.SubType == 0 { // SMALLINT, INTEGER, BIGINT, INT128
		if frac != "" {
			return nil, bad
		}
		return t.integer(sign, intPart, bad)
	}
	whole, scale := t.exactDigits()
	if len(intPart) > whole || len(frac) > scale {
		return nil, bad
	}
	if frac == "" {
		return sign + or0(intPart), nil
	}
	return sign + or0(intPart) + "." + frac, nil
}

func (t Type) integer(sign, intPart string, bad error) (any, error) {
	limit, ok := intLimits[t.Code]
	if !ok { // INT128
		v, _ := new(big.Int).SetString(sign+or0(intPart), 10)
		if v.CmpAbs(maxInt128) > 0 && (sign == "" || v.Cmp(minInt128) != 0) {
			return nil, bad
		}
		return v.String(), nil
	}
	v, err := strconv.ParseInt(sign+or0(intPart), 10, 64)
	if err != nil || v > limit || v < -limit-1 {
		return nil, bad
	}
	return v, nil
}

// splitNumber splits [+-]digits[.digits].
func splitNumber(s string) (sign, intPart, frac string, ok bool) {
	if s != "" && (s[0] == '-' || s[0] == '+') {
		if s[0] == '-' {
			sign = "-"
		}
		s = s[1:]
	}
	intPart, frac, _ = strings.Cut(s, ".")
	if intPart == "" && frac == "" || !digits(intPart) || !digits(frac) {
		return "", "", "", false
	}
	return sign, intPart, frac, true
}

func digits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func or0(s string) string {
	if s == "" {
		return "0"
	}
	return s
}

func parseBool(s string) (any, error) {
	switch strings.ToLower(s) {
	case "1", "true", "t", "yes", "y", "да", "д", "истина":
		return true, nil
	case "0", "false", "f", "no", "n", "нет", "н", "ложь":
		return false, nil
	default:
		return nil, fmt.Errorf("%q: %w BOOLEAN", s, ErrValue)
	}
}

var (
	isoLayouts = []string{"2006-01-02", "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02 15:04", "20060102", "20060102150405"}
	dmyLayouts = []string{"2.1.2006", "2.1.2006 15:04:05", "2.1.2006 15:04", "2/1/2006", "2/1/2006 15:04:05", "2/1/2006 15:04", "2-1-2006", "2.1.06"}
	mdyLayouts = []string{"1/2/2006", "1/2/2006 15:04:05", "1/2/2006 15:04", "1/2/2006 3:04:05 PM", "1-2-2006"}
	timeLayout = []string{"15:04:05", "15:04"}
)

func (t Type) parseTime(s string, f ParseFormat) (any, error) {
	layouts := timeLayout
	if t.Code != CodeTime {
		layouts = isoLayouts
		if f.DateOrder == "MDY" {
			layouts = append(layouts[:len(layouts):len(layouts)], mdyLayouts...)
		} else {
			layouts = append(layouts[:len(layouts):len(layouts)], dmyLayouts...)
		}
	}
	for _, l := range layouts {
		// UTC keeps the clock as written: the driver sends the clock
		// of the value, and local zones have gaps at historic midnights.
		v, err := time.Parse(l, s)
		if err != nil {
			continue
		}
		if t.Code == CodeDate && (v.Hour() != 0 || v.Minute() != 0 || v.Second() != 0 || v.Nanosecond() != 0) {
			return nil, fmt.Errorf("%q: time in a DATE: %w", s, ErrValue)
		}
		if t.Code == CodeTime {
			// A time of day; the driver sends the clock of the value.
			return time.Date(2000, 1, 1, v.Hour(), v.Minute(), v.Second(), v.Nanosecond(), time.UTC), nil
		}
		return v, nil
	}
	return nil, fmt.Errorf("%q: %w %s", s, ErrValue, t.SQL())
}
