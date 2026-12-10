package fbtypes

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	t.Parallel()
	var (
		smallint = Type{Code: CodeSmallint}
		integer  = Type{Code: CodeInteger}
		bigint   = Type{Code: CodeInt64}
		int128   = Type{Code: CodeInt128}
		num92    = Type{Code: CodeInteger, SubType: SubTypeNumeric, Precision: 9, Scale: -2}
		num150   = Type{Code: CodeInt64, SubType: SubTypeNumeric, Precision: 15, Scale: 0}
		varchar5 = Type{Code: CodeVarchar, Length: 20, CharLength: 5}
		binary4  = Type{Code: CodeChar, SubType: SubTypeBinaryString, Length: 4}
		date     = Type{Code: CodeDate}
		ts       = Type{Code: CodeTimestamp}
		tm       = Type{Code: CodeTime}
		double   = Type{Code: CodeDouble}
		decfloat = Type{Code: CodeDecFloat34}
		boolean  = Type{Code: CodeBoolean}
		textBlob = Type{Code: CodeBlob, SubType: SubTypeText}
		dmy      = ParseFormat{DateOrder: "DMY"}
		comma    = ParseFormat{DecimalComma: true}
		mdy      = ParseFormat{DateOrder: "MDY"}
	)
	day := func(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC) }
	tests := []struct {
		name string
		t    Type
		in   string
		f    ParseFormat
		want any
		bad  bool
	}{
		{name: "smallint", t: smallint, in: "32767", want: int64(32767)},
		{name: "smallint overflow", t: smallint, in: "32768", bad: true},
		{name: "integer negative", t: integer, in: " -2147483648 ", want: int64(-2147483648)},
		{name: "integer overflow", t: integer, in: "2147483648", bad: true},
		{name: "integer with spaces", t: integer, in: "1 000 000", want: int64(1000000)},
		{name: "integer fraction", t: integer, in: "1.5", bad: true},
		{name: "integer zero fraction", t: integer, in: "15.00", want: int64(15)},
		{name: "integer text", t: integer, in: "abc", bad: true},
		{name: "bigint", t: bigint, in: "9223372036854775807", want: int64(9223372036854775807)},
		{name: "int128", t: int128, in: "170141183460469231731687303715884105727", want: "170141183460469231731687303715884105727"},
		{name: "int128 min", t: int128, in: "-170141183460469231731687303715884105728", want: "-170141183460469231731687303715884105728"},
		{name: "int128 overflow", t: int128, in: "170141183460469231731687303715884105728", bad: true},
		{name: "numeric", t: num92, in: "1234567.89", want: "1234567.89"},
		{name: "numeric comma", t: num92, in: "1 234,5", f: comma, want: "1234.5"},
		{name: "numeric too big", t: num92, in: "12345678", bad: true},
		{name: "numeric too precise", t: num92, in: "1.234", bad: true},
		{name: "numeric trailing zeros", t: num92, in: "1.2300", want: "1.23"},
		{name: "numeric scale 0", t: num150, in: "-007", want: "-7"},
		{name: "numeric empty", t: num92, in: "  ", want: nil},
		{name: "varchar", t: varchar5, in: "ёжики", want: "ёжики"},
		{name: "varchar too long", t: varchar5, in: "ёжики!", bad: true},
		{name: "varchar keeps spaces and empty", t: varchar5, in: "", want: ""},
		{name: "binary too long", t: binary4, in: "12345", bad: true},
		{name: "blob", t: textBlob, in: "длинный текст", want: "длинный текст"},
		{name: "double", t: double, in: "1,5", f: comma, want: 1.5},
		{name: "double bad", t: double, in: "1,5", bad: true},
		{name: "decfloat", t: decfloat, in: "1e400", want: "1e400"},
		{name: "boolean", t: boolean, in: "Да", want: true},
		{name: "boolean 0", t: boolean, in: "0", want: false},
		{name: "boolean bad", t: boolean, in: "maybe", bad: true},
		{name: "date iso", t: date, in: "2024-02-29", want: day(2024, 2, 29)},
		{name: "date dmy", t: date, in: "1.2.2024", f: dmy, want: day(2024, 2, 1)},
		{name: "date dmy slash", t: date, in: "01/02/2024", f: dmy, want: day(2024, 2, 1)},
		{name: "date mdy", t: date, in: "01/02/2024", f: mdy, want: day(2024, 1, 2)},
		{name: "date in a historic zone gap", t: date, in: "15.11.1922", f: dmy, want: day(1922, 11, 15)},
		{name: "date dbf", t: date, in: "20240102", want: day(2024, 1, 2)},
		{name: "date bad", t: date, in: "2024-02-30", bad: true},
		{name: "date with time", t: date, in: "2024-01-02 10:00:00", bad: true},
		{name: "timestamp", t: ts, in: "02.01.2024 10:20:30", f: dmy, want: time.Date(2024, 1, 2, 10, 20, 30, 0, time.UTC)},
		{name: "timestamp fraction", t: ts, in: "2024-01-02 10:20:30.125", want: time.Date(2024, 1, 2, 10, 20, 30, 125e6, time.UTC)},
		{name: "time", t: tm, in: "10:20", want: time.Date(2000, 1, 1, 10, 20, 0, 0, time.UTC)},
	}
	for _, tt := range tests {
		got, err := tt.t.Parse(tt.in, tt.f)
		if tt.bad {
			require.ErrorIs(t, err, ErrValue, tt.name)
			continue
		}
		require.NoError(t, err, tt.name)
		assert.Equal(t, tt.want, got, tt.name)
	}
}
