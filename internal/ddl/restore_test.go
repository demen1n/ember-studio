package ddl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSteps(t *testing.T) {
	t.Parallel()
	intCol := func(name string) Column { return Column{Name: name, OrigName: name, Type: TypeSpec{Name: "INTEGER"}} }
	from := func() *Table {
		return &Table{
			Name:       "T",
			Columns:    []Column{intCol("A"), intCol("B")},
			PrimaryKey: &Key{Name: "PK", Columns: []string{"A"}},
			Checks:     []Check{{Name: "C", Condition: "b > 0"}},
			Indices:    []Index{{Name: "IX", Active: true, Expression: "b * 2"}},
		}
	}
	tests := []struct {
		name string
		edit func(t *Table)
		want bool
	}{
		{name: "check", edit: func(t *Table) { t.Checks[0].Condition = "b > 1" }},
		{name: "rename", edit: func(t *Table) { t.Columns[1].Name = "B2" }},
		{name: "rename and key", edit: func(t *Table) { t.Columns[0].Name, t.PrimaryKey.Columns = "A2", []string{"A2"} }},
		{name: "rename and check", edit: func(t *Table) { t.Columns[1].Name, t.Checks = "B2", nil }, want: true},
		{name: "rename and expression index", edit: func(t *Table) { t.Columns[1].Name, t.Indices = "B2", nil }, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			to := from()
			tt.edit(to)
			assert.Equal(t, tt.want, Diff(from(), to, 5).Steps)
		})
	}
}

func TestRestore(t *testing.T) {
	t.Parallel()
	intCol := func(name, orig string) Column {
		return Column{Name: name, OrigName: orig, Type: TypeSpec{Name: "INTEGER"}}
	}
	orig := &Table{
		Name: "T", Columns: []Column{intCol("A", "A"), intCol("B", "B")},
		PrimaryKey:  &Key{Name: "PK", Columns: []string{"A"}},
		Uniques:     []Key{{Name: "UQ", Columns: []string{"B"}}},
		Checks:      []Check{{Name: "C", Condition: "b > 0"}, {Name: "GONE", Condition: "b < 9"}},
		ForeignKeys: []ForeignKey{{Name: "FK", Columns: []string{"B"}, RefTable: "R", RefColumns: []string{"ID"}}},
		Indices:     []Index{{Name: "IX", Active: true, Columns: []string{"B"}}},
	}
	edited := clonedTable(orig)
	edited.Columns = []Column{intCol("A", "A"), intCol("B2", "B")}
	edited.Checks = []Check{{Name: "C", Condition: "b2 > 0"}} // GONE is removed on purpose
	bare := func(second string) *Table {
		return &Table{Name: "T", Columns: []Column{intCol("A", "A"), intCol(second, second)}}
	}
	sqls := func(p Plan) (out []string) {
		for _, s := range p.Statements {
			out = append(out, s.SQL)
		}
		return out
	}

	p, lost := Restore(orig, edited, bare("B"), 5)
	assert.Equal(t, []string{"PK", "UQ", "C", "FK", "IX"}, lost)
	assert.Equal(t, []string{
		"ALTER TABLE T ADD CONSTRAINT PK PRIMARY KEY (A)",
		"ALTER TABLE T ADD CONSTRAINT UQ UNIQUE (B)",
		"ALTER TABLE T ADD CONSTRAINT C CHECK (b > 0)",
		"ALTER TABLE T ADD CONSTRAINT FK FOREIGN KEY (B) REFERENCES R (ID)",
		"CREATE INDEX IX ON T (B)",
	}, sqls(p))

	// The rename was made before the failure.
	p, _ = Restore(orig, edited, bare("B2"), 5)
	assert.Contains(t, sqls(p), "ALTER TABLE T ADD CONSTRAINT UQ UNIQUE (B2)")
	assert.Contains(t, sqls(p), "ALTER TABLE T ADD CONSTRAINT C CHECK (b2 > 0)")

	p, lost = Restore(orig, edited, clonedTable(orig), 5)
	assert.Empty(t, lost)
	assert.Empty(t, p.Statements)
}
