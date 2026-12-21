// Package fbtypes knows Firebird data types: the codes of RDB$FIELDS, their
// SQL text in DDL, and quoting of identifiers.
package fbtypes

import (
	"fmt"
	"strconv"
)

// Type codes of RDB$FIELDS.RDB$FIELD_TYPE.
const (
	CodeSmallint    = 7
	CodeInteger     = 8
	CodeQuad        = 9
	CodeFloat       = 10
	CodeDate        = 12
	CodeTime        = 13
	CodeChar        = 14
	CodeInt64       = 16
	CodeBoolean     = 23
	CodeDecFloat16  = 24
	CodeDecFloat34  = 25
	CodeInt128      = 26
	CodeDouble      = 27
	CodeTimeTZ      = 28
	CodeTimestampTZ = 29
	CodeTimestamp   = 35
	CodeVarchar     = 37
	CodeCString     = 40
	CodeBlob        = 261
)

// Sub-types of exact numerics and blobs.
const (
	SubTypeNumeric = 1
	SubTypeDecimal = 2

	SubTypeBinary = 0
	SubTypeText   = 1

	// SubTypeBinaryString marks CHAR and VARCHAR declared as BINARY and
	// VARBINARY (FB4+): OCTETS strings with their own type names.
	SubTypeBinaryString = 1
)

// DefaultSegmentSize is the blob segment size DDL may omit.
const DefaultSegmentSize = 80

// Type is a data type as stored in RDB$FIELDS.
type Type struct {
	Code        int
	SubType     int
	Length      int // bytes
	CharLength  int // characters, for CHAR and VARCHAR
	Precision   int
	Scale       int // zero or negative
	SegmentSize int
}

// Canonical returns t as Firebird 4 and later store it. Firebird 3 leaves
// the subtype of a scaled integer 0 when it derives the type, as for a
// computed column declared without one; such a type is NUMERIC, and
// re-created from DDL it gets that subtype.
func (t Type) Canonical() Type {
	if t.SubType != 0 || t.Scale >= 0 {
		return t
	}
	switch t.Code {
	case CodeSmallint, CodeInteger, CodeInt64, CodeInt128:
		t.SubType = SubTypeNumeric
	}
	return t
}

// IsBinaryString reports whether the type is BINARY or VARBINARY.
func (t Type) IsBinaryString() bool {
	return (t.Code == CodeChar || t.Code == CodeVarchar) && t.SubType == SubTypeBinaryString
}

// IsText reports whether the type carries a character set. BINARY and
// VARBINARY imply OCTETS and do not.
func (t Type) IsText() bool {
	switch t.Code {
	case CodeChar, CodeVarchar:
		return !t.IsBinaryString()
	case CodeCString:
		return true
	case CodeBlob:
		return t.SubType == SubTypeText
	default:
		return false
	}
}

// fixedNames are the types whose text does not depend on length or sub-type.
var fixedNames = map[int]string{
	CodeSmallint:    "SMALLINT",
	CodeInteger:     "INTEGER",
	CodeInt64:       "BIGINT",
	CodeInt128:      "INT128",
	CodeFloat:       "FLOAT",
	CodeDouble:      "DOUBLE PRECISION",
	CodeDecFloat16:  "DECFLOAT(16)",
	CodeDecFloat34:  "DECFLOAT(34)",
	CodeBoolean:     "BOOLEAN",
	CodeDate:        "DATE",
	CodeTime:        "TIME",
	CodeTimeTZ:      "TIME WITH TIME ZONE",
	CodeTimestamp:   "TIMESTAMP",
	CodeTimestampTZ: "TIMESTAMP WITH TIME ZONE",
}

// SQL returns the type as written in DDL, without character set and
// collation, e.g. VARCHAR(40), NUMERIC(15,2), BLOB SUB_TYPE TEXT.
func (t Type) SQL() string {
	if s, ok := t.exactNumeric(); ok {
		return s
	}
	if s, ok := fixedNames[t.Code]; ok {
		return s
	}

	switch t.Code {
	case CodeChar:
		if t.IsBinaryString() {
			return "BINARY(" + strconv.Itoa(t.Length) + ")"
		}
		return "CHAR(" + strconv.Itoa(t.CharLength) + ")"
	case CodeVarchar:
		if t.IsBinaryString() {
			return "VARBINARY(" + strconv.Itoa(t.Length) + ")"
		}
		return "VARCHAR(" + strconv.Itoa(t.CharLength) + ")"
	case CodeCString:
		return "CSTRING(" + strconv.Itoa(t.CharLength) + ")"
	case CodeBlob:
		return t.blob()
	default:
		return fmt.Sprintf("UNKNOWN(%d)", t.Code)
	}
}

// exactNumeric handles NUMERIC and DECIMAL, stored as integers with a scale,
// and dialect 1 NUMERIC stored as DOUBLE PRECISION.
func (t Type) exactNumeric() (string, bool) {
	name := ""
	switch {
	case t.SubType == SubTypeNumeric:
		name = "NUMERIC"
	case t.SubType == SubTypeDecimal:
		name = "DECIMAL"
	case t.Scale < 0:
		name = "NUMERIC"
	default:
		return "", false
	}

	switch t.Code {
	case CodeSmallint, CodeInteger, CodeInt64, CodeInt128, CodeDouble:
	default:
		return "", false
	}

	precision := t.Precision
	if precision == 0 {
		precision = maxPrecision(t.Code)
	}
	return fmt.Sprintf("%s(%d,%d)", name, precision, -t.Scale), true
}

func maxPrecision(code int) int {
	switch code {
	case CodeSmallint:
		return 4
	case CodeInteger:
		return 9
	case CodeInt128:
		return 38
	default:
		return 18
	}
}

func (t Type) blob() string {
	s := "BLOB SUB_TYPE "
	switch t.SubType {
	case SubTypeBinary:
		s += "BINARY"
	case SubTypeText:
		s += "TEXT"
	default:
		s += strconv.Itoa(t.SubType)
	}
	if t.SegmentSize != 0 && t.SegmentSize != DefaultSegmentSize {
		s += " SEGMENT SIZE " + strconv.Itoa(t.SegmentSize)
	}
	return s
}
