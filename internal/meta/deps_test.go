package meta

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAddForeignKeys(t *testing.T) {
	t.Parallel()
	fk := func(table string, fields ...string) *Constraint {
		return &Constraint{Name: "FK_" + fields[0], Kind: ForeignKey, RefTable: table, RefFields: fields}
	}
	s := &Schema{Tables: []*Table{
		{Name: "ORDERS", Constraints: []*Constraint{fk("ORDERS", "ID"), fk("CUSTOMER", "ID"), fk("CUSTOMER", "CODE", "ID")}},
		{Name: "LINE", Constraints: []*Constraint{fk("ORDERS", "ID"), {Kind: PrimaryKey, Fields: []string{"ID"}}}},
		{Name: "CUSTOMER"},
	}}
	d := Dependencies{UsedBy: []Dependency{{Kind: KindTrigger, Name: "ORDERS_BI"}}}

	s.addForeignKeys(&d, "ORDERS")
	assert.Equal(t, Dependencies{
		UsedBy: []Dependency{{Kind: KindTable, Name: "LINE", Fields: []string{"ID"}, Via: []DepVia{{ViaForeignKey, "FK_ID"}}, Known: true}, {Kind: KindTrigger, Name: "ORDERS_BI"}},
		Uses: []Dependency{{
			Kind: KindTable, Name: "CUSTOMER", Fields: []string{"CODE", "ID"},
			Via: []DepVia{{ViaForeignKey, "FK_CODE"}, {ViaForeignKey, "FK_ID"}}, Known: true,
		}},
	}, d)
}

// What has no kind of its own is shown, not left out.
func TestDependencyKinds(t *testing.T) {
	t.Parallel()
	s := &Schema{
		Tables:   []*Table{{Name: "T"}},
		Views:    []*View{{Name: "V"}},
		Indices:  []*Index{{Name: "IX", Table: "T"}},
		Triggers: []*Trigger{{Name: "CHECK_1", Table: "V", System: true}, {Name: "T", Table: "T"}},
	}
	parts := map[partKey]tablePart{
		{objComputed, "RDB$1"}:  {"T", DepVia{ViaColumn, "SUMMA"}},
		{objTrigger, "CHECK_9"}: {"T", DepVia{ViaCheck, "CK"}},
	}
	for _, tt := range []struct {
		row  depRow
		want Dependency
	}{
		{depRow{name: "RDB$1", typ: objComputed}, Dependency{Kind: KindTable, Name: "T", Via: []DepVia{{ViaColumn, "SUMMA"}}, Known: true}},
		{depRow{name: "RDB$2", typ: objComputed}, Dependency{Kind: "type 3", Name: "RDB$2"}},
		{depRow{name: "CHECK_9", typ: objTrigger}, Dependency{Kind: KindTable, Name: "T", Via: []DepVia{{ViaCheck, "CK"}}, Known: true}},
		{depRow{name: "CHECK_1", typ: objTrigger}, Dependency{Kind: KindView, Name: "V", Known: true}},
		{depRow{name: "IX", typ: objIndexCondition}, Dependency{Kind: KindTable, Name: "T", Via: []DepVia{{ViaIndex, "IX"}}, Known: true}},
		{depRow{name: "NEW_IX", typ: objExpressionIdx}, Dependency{Kind: KindIndex, Name: "NEW_IX"}},
		{depRow{name: "D", typ: objValidation}, Dependency{Kind: KindDomain, Name: "D", Via: []DepVia{{Kind: ViaCheck}}}},
		{depRow{name: "COLL", typ: objCollation}, Dependency{Kind: KindCollation, Name: "COLL"}},
		{depRow{name: "X", typ: 99}, Dependency{Kind: "type 99", Name: "X"}},
	} {
		assert.Equal(t, tt.want, s.dependency(tt.row, parts), tt.row.name)
	}

	// A trigger may have the name of its table.
	got := s.mergeDeps([]depRow{{name: "T", typ: objTrigger}, {name: "T", typ: objRelation}}, nil, objectRef{KindTable, "T"})
	assert.Equal(t, []Dependency{{Kind: KindTrigger, Name: "T", Known: true}}, got)
}
