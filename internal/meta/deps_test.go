package meta

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAddForeignKeys(t *testing.T) {
	t.Parallel()
	fk := func(table string, fields ...string) *Constraint {
		return &Constraint{Kind: ForeignKey, RefTable: table, RefFields: fields}
	}
	s := &Schema{Tables: []*Table{
		{Name: "ORDERS", Constraints: []*Constraint{fk("ORDERS", "ID"), fk("CUSTOMER", "ID"), fk("CUSTOMER", "CODE", "ID")}},
		{Name: "LINE", Constraints: []*Constraint{fk("ORDERS", "ID"), {Kind: PrimaryKey, Fields: []string{"ID"}}}},
		{Name: "CUSTOMER"},
	}}
	d := Dependencies{UsedBy: []Dependency{{Kind: KindTrigger, Name: "ORDERS_BI"}}}

	s.addForeignKeys(&d, "ORDERS")
	assert.Equal(t, Dependencies{
		UsedBy: []Dependency{{Kind: KindTable, Name: "LINE", Fields: []string{"ID"}}, {Kind: KindTrigger, Name: "ORDERS_BI"}},
		Uses:   []Dependency{{Kind: KindTable, Name: "CUSTOMER", Fields: []string{"CODE", "ID"}}},
	}, d)
}
