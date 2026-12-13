package complete

import (
	"fmt"
	"strings"
	"testing"

	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
)

// bigText is an editor text of about 5000 lines with the cursor in the
// middle of a statement in its middle.
func bigText() (string, int) {
	stmt := "select c.id, c.name, o.total\n  from customer c\n  join orders o on o.customer_id = c.id\n  where c.city = 'x' and o.total > 10;\n\n"
	var b strings.Builder
	for strings.Count(b.String(), "\n") < 2500 {
		b.WriteString(stmt)
	}
	b.WriteString("select o.")
	cursor := b.Len()
	b.WriteString(" from orders o where o.id = 1;\n\n")
	for strings.Count(b.String(), "\n") < 5000 {
		b.WriteString(stmt)
	}
	return b.String(), cursor
}

func BenchmarkComplete5000Lines(b *testing.B) {
	x := NewIndex(testSchema(), 5)
	text, cursor := bigText()
	b.ReportAllocs()
	for b.Loop() {
		x.Complete(text, cursor, ".")
	}
}

func BenchmarkCompleteEnd5000Lines(b *testing.B) {
	x := NewIndex(testSchema(), 5)
	text, _ := bigText()
	text += "select * from cus"
	b.ReportAllocs()
	for b.Loop() {
		x.Complete(text, len(text), "")
	}
}

func bigSchemaIndex() *Index {
	s := testSchema()
	for i := range 2000 {
		t := &meta.Table{Name: fmt.Sprintf("TABLE_%04d", i)}
		for j := range 30 {
			t.Fields = append(t.Fields, fld(fmt.Sprintf("FIELD_%02d", j), fbtypes.CodeInteger, 4))
		}
		s.Tables = append(s.Tables, t)
	}
	return NewIndex(s, 5)
}

func BenchmarkCompleteRelationsBigSchema(b *testing.B) {
	x := bigSchemaIndex()
	text, _ := bigText()
	text += "select * from tab"
	b.ReportAllocs()
	for b.Loop() {
		x.Complete(text, len(text), "")
	}
}

func BenchmarkCompleteColumnsBigSchema(b *testing.B) {
	x := bigSchemaIndex()
	text, _ := bigText()
	text += "select | from table_0001 a join table_0002 b on a.field_01 = b.field_01 join table_0003 c on 1 = 1"
	at := strings.Index(text, "|")
	text = text[:at] + text[at+1:]
	b.ReportAllocs()
	for b.Loop() {
		x.Complete(text, at, "")
	}
}
