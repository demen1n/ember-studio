package fbtypes

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTypeSQL(t *testing.T) {
	t.Parallel()

	// Rows mirror what Firebird 5.0 stores in RDB$FIELDS for each declaration.
	tests := []struct {
		name string
		typ  Type
		want string
	}{
		{name: "smallint", typ: Type{Code: CodeSmallint}, want: "SMALLINT"},
		{name: "integer", typ: Type{Code: CodeInteger}, want: "INTEGER"},
		{name: "bigint", typ: Type{Code: CodeInt64}, want: "BIGINT"},
		{name: "int128", typ: Type{Code: CodeInt128}, want: "INT128"},
		{name: "numeric(15,2)", typ: Type{Code: CodeInt64, SubType: SubTypeNumeric, Precision: 15, Scale: -2}, want: "NUMERIC(15,2)"},
		{name: "decimal(9,3)", typ: Type{Code: CodeInteger, SubType: SubTypeDecimal, Precision: 9, Scale: -3}, want: "DECIMAL(9,3)"},
		{name: "numeric(38,2)", typ: Type{Code: CodeInt128, SubType: SubTypeNumeric, Precision: 38, Scale: -2}, want: "NUMERIC(38,2)"},
		{name: "numeric(4,0)", typ: Type{Code: CodeSmallint, SubType: SubTypeNumeric, Precision: 4}, want: "NUMERIC(4,0)"},
		{name: "dialect 1 numeric", typ: Type{Code: CodeDouble, Scale: -2}, want: "NUMERIC(18,2)"},
		{name: "scaled int without precision", typ: Type{Code: CodeInteger, Scale: -1}, want: "NUMERIC(9,1)"},
		{name: "float", typ: Type{Code: CodeFloat}, want: "FLOAT"},
		{name: "double", typ: Type{Code: CodeDouble}, want: "DOUBLE PRECISION"},
		{name: "decfloat16", typ: Type{Code: CodeDecFloat16, Precision: 16}, want: "DECFLOAT(16)"},
		{name: "decfloat34", typ: Type{Code: CodeDecFloat34, Precision: 34}, want: "DECFLOAT(34)"},
		{name: "boolean", typ: Type{Code: CodeBoolean}, want: "BOOLEAN"},
		{name: "date", typ: Type{Code: CodeDate}, want: "DATE"},
		{name: "time", typ: Type{Code: CodeTime}, want: "TIME"},
		{name: "timestamp", typ: Type{Code: CodeTimestamp}, want: "TIMESTAMP"},
		{name: "time tz", typ: Type{Code: CodeTimeTZ}, want: "TIME WITH TIME ZONE"},
		{name: "timestamp tz", typ: Type{Code: CodeTimestampTZ}, want: "TIMESTAMP WITH TIME ZONE"},
		{name: "char", typ: Type{Code: CodeChar, Length: 40, CharLength: 10}, want: "CHAR(10)"},
		{name: "varchar", typ: Type{Code: CodeVarchar, Length: 40, CharLength: 40}, want: "VARCHAR(40)"},
		{name: "binary", typ: Type{Code: CodeChar, SubType: SubTypeBinaryString, Length: 8, CharLength: 8}, want: "BINARY(8)"},
		{name: "varbinary", typ: Type{Code: CodeVarchar, SubType: SubTypeBinaryString, Length: 20, CharLength: 20}, want: "VARBINARY(20)"},
		{name: "blob text", typ: Type{Code: CodeBlob, SubType: SubTypeText, SegmentSize: 80}, want: "BLOB SUB_TYPE TEXT"},
		{name: "blob binary", typ: Type{Code: CodeBlob, SegmentSize: 80}, want: "BLOB SUB_TYPE BINARY"},
		{name: "blob segment", typ: Type{Code: CodeBlob, SubType: SubTypeText, SegmentSize: 4096}, want: "BLOB SUB_TYPE TEXT SEGMENT SIZE 4096"},
		{name: "blob user subtype", typ: Type{Code: CodeBlob, SubType: -5}, want: "BLOB SUB_TYPE -5"},
		{name: "unknown", typ: Type{Code: 999}, want: "UNKNOWN(999)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.typ.SQL())
		})
	}
}

func TestTypeIsText(t *testing.T) {
	t.Parallel()

	assert.True(t, Type{Code: CodeVarchar}.IsText())
	assert.True(t, Type{Code: CodeChar}.IsText())
	assert.True(t, Type{Code: CodeBlob, SubType: SubTypeText}.IsText())
	assert.False(t, Type{Code: CodeBlob}.IsText())
	assert.False(t, Type{Code: CodeInteger}.IsText())
	assert.False(t, Type{Code: CodeChar, SubType: SubTypeBinaryString}.IsText())
}

func TestTypeCanonical(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		typ  Type
		want Type
	}{
		{
			name: "scaled bigint of a computed column, Firebird 3",
			typ:  Type{Code: CodeInt64, Precision: 18, Scale: -2},
			want: Type{Code: CodeInt64, SubType: SubTypeNumeric, Precision: 18, Scale: -2},
		},
		{
			name: "scaled integer",
			typ:  Type{Code: CodeInteger, Scale: -1},
			want: Type{Code: CodeInteger, SubType: SubTypeNumeric, Scale: -1},
		},
		{
			name: "decimal stays",
			typ:  Type{Code: CodeInteger, SubType: SubTypeDecimal, Precision: 9, Scale: -3},
			want: Type{Code: CodeInteger, SubType: SubTypeDecimal, Precision: 9, Scale: -3},
		},
		{name: "bigint stays", typ: Type{Code: CodeInt64}, want: Type{Code: CodeInt64}},
		{name: "dialect 1 numeric stays", typ: Type{Code: CodeDouble, Scale: -2}, want: Type{Code: CodeDouble, Scale: -2}},
		{name: "text blob stays", typ: Type{Code: CodeBlob, SubType: SubTypeText}, want: Type{Code: CodeBlob, SubType: SubTypeText}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, tt.typ.Canonical())
			assert.Equal(t, tt.typ.SQL(), tt.typ.Canonical().SQL(), "the DDL does not change")
		})
	}
}
