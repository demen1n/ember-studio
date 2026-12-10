// Package ddl is the model of the table editor: a table as the person edits
// it, and the ALTER script that turns one version of it into another.
package ddl

import (
	"strconv"
	"strings"

	"github.com/demen1n/fbstudio/internal/fbtypes"
	"github.com/demen1n/fbstudio/internal/meta"
)

// TypeSpec is a column type as the editor shows it: a type name and its
// parameters, not the storage codes of Firebird.
type TypeSpec struct {
	// Name: SMALLINT, INTEGER, BIGINT, INT128, NUMERIC, DECIMAL, FLOAT,
	// DOUBLE PRECISION, DECFLOAT, BOOLEAN, DATE, TIME, TIMESTAMP, TIME WITH
	// TIME ZONE, TIMESTAMP WITH TIME ZONE, CHAR, VARCHAR, BINARY, VARBINARY,
	// BLOB.
	Name      string `json:"name"`
	Length    int    `json:"length"`    // characters of CHAR and VARCHAR, bytes of BINARY
	Precision int    `json:"precision"` // NUMERIC, DECIMAL; 16 or 34 for DECFLOAT
	Scale     int    `json:"scale"`     // digits after the point, positive
	SubType   string `json:"subType"`   // BLOB: TEXT, BINARY or a number
	Segment   int    `json:"segment"`   // BLOB segment size, 0 for the default
	Charset   string `json:"charset"`   // empty for the database default
}

// TypeInfo describes a type name for the editor.
type TypeInfo struct {
	Name      string `json:"name"`
	Length    bool   `json:"length"`    // takes a length
	Precision bool   `json:"precision"` // takes precision and scale
	Text      bool   `json:"text"`      // takes a character set
	Since     int    `json:"since"`     // first Firebird major version
}

// Types lists the type names of the editor.
var Types = []TypeInfo{
	{Name: "SMALLINT", Since: 3},
	{Name: "INTEGER", Since: 3},
	{Name: "BIGINT", Since: 3},
	{Name: "INT128", Since: 4},
	{Name: "NUMERIC", Precision: true, Since: 3},
	{Name: "DECIMAL", Precision: true, Since: 3},
	{Name: "FLOAT", Since: 3},
	{Name: "DOUBLE PRECISION", Since: 3},
	{Name: "DECFLOAT", Precision: true, Since: 4},
	{Name: "BOOLEAN", Since: 3},
	{Name: "DATE", Since: 3},
	{Name: "TIME", Since: 3},
	{Name: "TIMESTAMP", Since: 3},
	{Name: "TIME WITH TIME ZONE", Since: 4},
	{Name: "TIMESTAMP WITH TIME ZONE", Since: 4},
	{Name: "CHAR", Length: true, Text: true, Since: 3},
	{Name: "VARCHAR", Length: true, Text: true, Since: 3},
	{Name: "BINARY", Length: true, Since: 4},
	{Name: "VARBINARY", Length: true, Since: 4},
	{Name: "BLOB", Text: true, Since: 3},
}

func typeInfo(name string) (TypeInfo, bool) {
	for _, t := range Types {
		if t.Name == name {
			return t, true
		}
	}
	return TypeInfo{}, false
}

// SQL renders the type with its character set when it is not the
// database default.
func (t TypeSpec) SQL() string {
	var s string
	switch t.Name {
	case "NUMERIC", "DECIMAL":
		s = t.Name + "(" + strconv.Itoa(t.Precision) + "," + strconv.Itoa(t.Scale) + ")"
	case "DECFLOAT":
		s = "DECFLOAT(" + strconv.Itoa(t.Precision) + ")"
	case "CHAR", "VARCHAR", "BINARY", "VARBINARY":
		s = t.Name + "(" + strconv.Itoa(t.Length) + ")"
	case "BLOB":
		s = "BLOB SUB_TYPE " + cmpOr(t.SubType, "BINARY")
		if t.Segment != 0 && t.Segment != fbtypes.DefaultSegmentSize {
			s += " SEGMENT SIZE " + strconv.Itoa(t.Segment)
		}
	default:
		s = t.Name
	}
	if t.Charset != "" && t.isText() {
		s += " CHARACTER SET " + fbtypes.QuoteIdent(t.Charset)
	}
	return s
}

func (t TypeSpec) isText() bool {
	switch t.Name {
	case "CHAR", "VARCHAR":
		return true
	case "BLOB":
		return t.SubType == "TEXT"
	default:
		return false
	}
}

func cmpOr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

var fixedTypes = map[int]string{
	fbtypes.CodeSmallint: "SMALLINT", fbtypes.CodeInteger: "INTEGER", fbtypes.CodeInt64: "BIGINT",
	fbtypes.CodeInt128: "INT128", fbtypes.CodeFloat: "FLOAT", fbtypes.CodeDouble: "DOUBLE PRECISION",
	fbtypes.CodeBoolean: "BOOLEAN", fbtypes.CodeDate: "DATE", fbtypes.CodeTime: "TIME",
	fbtypes.CodeTimestamp: "TIMESTAMP", fbtypes.CodeTimeTZ: "TIME WITH TIME ZONE",
	fbtypes.CodeTimestampTZ: "TIMESTAMP WITH TIME ZONE",
}

// specOf converts a stored type. The character set is kept only when it
// differs from the database default.
func specOf(dt meta.DataType, dbCharset string) TypeSpec {
	t := dt.Type
	var s TypeSpec
	switch {
	case isExact(t):
		s.Name = "NUMERIC"
		if t.SubType == fbtypes.SubTypeDecimal {
			s.Name = "DECIMAL"
		}
		s.Precision, s.Scale = t.Precision, -t.Scale
		if s.Precision == 0 {
			s.Precision = maxPrecision(t.Code)
		}
	case t.Code == fbtypes.CodeDecFloat16 || t.Code == fbtypes.CodeDecFloat34:
		s.Name, s.Precision = "DECFLOAT", 16
		if t.Code == fbtypes.CodeDecFloat34 {
			s.Precision = 34
		}
	case t.Code == fbtypes.CodeChar || t.Code == fbtypes.CodeVarchar:
		s = stringSpec(t)
	case t.Code == fbtypes.CodeBlob:
		s = blobSpec(t)
	default:
		s.Name = fixedTypes[t.Code]
	}
	if t.IsText() && !strings.EqualFold(dt.Charset, dbCharset) {
		s.Charset = dt.Charset
	}
	return s
}

func stringSpec(t fbtypes.Type) TypeSpec {
	s := TypeSpec{Name: "CHAR", Length: t.CharLength}
	if t.Code == fbtypes.CodeVarchar {
		s.Name = "VARCHAR"
	}
	if t.IsBinaryString() {
		s.Name, s.Length = "BINARY", t.Length
		if t.Code == fbtypes.CodeVarchar {
			s.Name = "VARBINARY"
		}
	}
	return s
}

func blobSpec(t fbtypes.Type) TypeSpec {
	s := TypeSpec{Name: "BLOB", Segment: t.SegmentSize}
	if s.Segment == fbtypes.DefaultSegmentSize {
		s.Segment = 0
	}
	switch t.SubType {
	case fbtypes.SubTypeBinary:
		s.SubType = "BINARY"
	case fbtypes.SubTypeText:
		s.SubType = "TEXT"
	default:
		s.SubType = strconv.Itoa(t.SubType)
	}
	return s
}

func isExact(t fbtypes.Type) bool {
	switch t.Code {
	case fbtypes.CodeSmallint, fbtypes.CodeInteger, fbtypes.CodeInt64, fbtypes.CodeInt128:
		return t.SubType != 0 || t.Scale < 0
	default:
		return false
	}
}

func maxPrecision(code int) int {
	switch code {
	case fbtypes.CodeSmallint:
		return 4
	case fbtypes.CodeInteger:
		return 9
	case fbtypes.CodeInt128:
		return 38
	default:
		return 18
	}
}

// intRank orders the integer types by size.
var intRank = map[string]int{"SMALLINT": 1, "INTEGER": 2, "BIGINT": 3, "INT128": 4}

// narrowing tells why a type change may lose data, "" if it does not.
func narrowing(from, to TypeSpec) string {
	switch {
	case from.Name == to.Name && from.Length > to.Length:
		return "длина уменьшается с " + strconv.Itoa(from.Length) + " до " + strconv.Itoa(to.Length)
	case from.Name == to.Name && (from.Precision > to.Precision || from.Scale != to.Scale):
		return "точность или масштаб меняются: " + from.SQL() + " → " + to.SQL()
	case from.Name == to.Name:
		return ""
	case intRank[from.Name] > 0 && intRank[to.Name] > intRank[from.Name]:
		return ""
	case from.Name == "CHAR" && to.Name == "VARCHAR" && to.Length >= from.Length:
		return ""
	default:
		return "тип меняется: " + from.SQL() + " → " + to.SQL()
	}
}
