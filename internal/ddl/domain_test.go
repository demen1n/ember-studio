package ddl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiffDomain(t *testing.T) {
	t.Parallel()
	base := Domain{Name: "D_NAME", Type: TypeSpec{Name: "VARCHAR", Length: 40}}
	with := func(f func(*Domain)) *Domain {
		d := base
		f(&d)
		return &d
	}
	tests := []struct {
		name     string
		from, to *Domain
		sql      []string
		danger   bool
		blocked  bool
	}{
		{
			name: "create",
			to: with(func(d *Domain) {
				d.Default, d.NotNull, d.Check, d.Description = "''", true, "VALUE <> ''", "имя"
			}),
			sql: []string{
				"CREATE DOMAIN D_NAME AS VARCHAR(40) DEFAULT '' NOT NULL CHECK (VALUE <> '')",
				"COMMENT ON DOMAIN D_NAME IS 'имя'",
			},
		},
		{name: "same", from: &base, to: &base},
		{
			name: "longer", from: &base,
			to:  with(func(d *Domain) { d.Type.Length = 60 }),
			sql: []string{"ALTER DOMAIN D_NAME TYPE VARCHAR(60)"},
		},
		{name: "shorter", from: &base, to: with(func(d *Domain) { d.Type.Length = 20 }), blocked: true},
		{name: "collation", from: &base, to: with(func(d *Domain) { d.Collation = "UNICODE_CI" }), blocked: true},
		{
			name: "numeric scale", from: &Domain{Name: "D_SUM", Type: TypeSpec{Name: "NUMERIC", Precision: 15, Scale: 4}},
			to:     &Domain{Name: "D_SUM", Type: TypeSpec{Name: "NUMERIC", Precision: 18, Scale: 2}},
			sql:    []string{"ALTER DOMAIN D_SUM TYPE NUMERIC(18,2)"},
			danger: true,
		},
		{
			name: "default, not null, check",
			from: with(func(d *Domain) { d.Default, d.Check = "'x'", "VALUE <> ''" }),
			to:   with(func(d *Domain) { d.NotNull, d.Check = true, "VALUE > ''" }),
			sql: []string{
				"ALTER DOMAIN D_NAME DROP DEFAULT",
				"ALTER DOMAIN D_NAME SET NOT NULL",
				"ALTER DOMAIN D_NAME DROP CONSTRAINT",
				"ALTER DOMAIN D_NAME ADD CHECK (VALUE > '')",
			},
		},
		{
			name: "drop check",
			from: with(func(d *Domain) { d.Check = "VALUE <> ''" }), to: &base,
			sql: []string{"ALTER DOMAIN D_NAME DROP CONSTRAINT"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := DiffDomain(tt.from, tt.to, 5)
			var sql []string
			for _, s := range p.Statements {
				sql = append(sql, s.SQL)
			}
			assert.Equal(t, tt.blocked, len(p.Blocked) > 0, "%v", p.Blocked)
			assert.Equal(t, tt.danger, p.Dangerous())
			if !tt.blocked {
				assert.Equal(t, tt.sql, sql)
			}
		})
	}
}
