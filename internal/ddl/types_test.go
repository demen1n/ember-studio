package ddl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTypeChange(t *testing.T) {
	t.Parallel()
	num := func(p, s int) TypeSpec { return TypeSpec{Name: "NUMERIC", Precision: p, Scale: s} }
	named := func(n string) TypeSpec { return TypeSpec{Name: n} }
	tests := []struct {
		from, to      TypeSpec
		block, danger bool
	}{
		{from: num(9, 2), to: num(18, 2)},
		{from: num(9, 2), to: num(18, 4)},
		{from: num(9, 2), to: num(18, 1), danger: true},
		{from: num(9, 2), to: num(5, 2), block: true},
		{from: num(9, 2), to: named("INTEGER"), danger: true},
		{from: named("INTEGER"), to: num(18, 2)},
		{from: named("BIGINT"), to: named("INTEGER"), block: true},
		{from: named("INTEGER"), to: named("DOUBLE PRECISION"), danger: true},
		{from: named("DATE"), to: named("TIMESTAMP")},
		{from: named("TIMESTAMP"), to: named("DATE"), danger: true},
		{from: named("BOOLEAN"), to: named("INTEGER"), block: true},
		{from: TypeSpec{Name: "BLOB", SubType: "TEXT"}, to: TypeSpec{Name: "VARCHAR", Length: 100}, block: true},
		{from: TypeSpec{Name: "VARCHAR", Length: 10}, to: TypeSpec{Name: "BLOB", SubType: "TEXT"}, block: true},
		{from: TypeSpec{Name: "VARCHAR", Length: 10}, to: TypeSpec{Name: "CHAR", Length: 30}},
	}
	for _, tt := range tests {
		block, danger := typeChange(tt.from, tt.to)
		name := tt.from.SQL() + " → " + tt.to.SQL()
		assert.Equal(t, tt.block, block != "", name+": block %q", block)
		assert.Equal(t, tt.danger, danger != "", name+": danger %q", danger)
	}
}
