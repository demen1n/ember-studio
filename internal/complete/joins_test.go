package complete

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
)

func fk(name, field, table, refField string) *meta.Constraint {
	return &meta.Constraint{Name: name, Kind: meta.ForeignKey, Fields: []string{field}, RefTable: table, RefFields: []string{refField}}
}

// joinSchema has names with $, a self reference and a composite key.
func joinSchema() *meta.Schema {
	i := func(name string) *meta.Field { return fld(name, fbtypes.CodeInteger, 4) }
	return &meta.Schema{Tables: []*meta.Table{
		{
			Name: "DIR$PERSON$PERSON", Fields: []*meta.Field{i("ID"), i("ID_HOUSE"), i("ID_PARENT")},
			Constraints: []*meta.Constraint{
				fk("FK_HOUSE", "ID_HOUSE", "DIR$HOUSE$HOUSE", "ID"),
				fk("FK_PARENT", "ID_PARENT", "DIR$PERSON$PERSON", "ID"),
			},
		},
		{Name: "DIR$HOUSE$HOUSE", Fields: []*meta.Field{i("ID"), i("NUM")}},
		{Name: "OTHER", Fields: []*meta.Field{i("ID")}},
		{Name: "DOC", Fields: []*meta.Field{i("YEAR_NO"), i("NUM")}},
		{Name: "DOC_LINE", Fields: []*meta.Field{i("YEAR_NO"), i("DOC_NUM")}, Constraints: []*meta.Constraint{{
			Name: "FK_DOC", Kind: meta.ForeignKey, Fields: []string{"YEAR_NO", "DOC_NUM"}, RefTable: "DOC", RefFields: []string{"YEAR_NO", "NUM"},
		}}},
	}}
}

func TestCompleteJoins(t *testing.T) {
	t.Parallel()
	x := NewIndex(joinSchema(), 5)
	const from = "select * from dir$person$person a "

	tests := []struct {
		name    string
		src     string
		trigger string
		want    []string // labels of the join items, in order
	}{
		{name: "table to join", src: from + "join dir$h|", want: []string{"dir$house$house h on h.id = a.id_house"}},
		{name: "alias is taken", src: "select * from dir$person$person h join dir$h|", want: []string{"dir$house$house h2 on h2.id = h.id_house"}},
		{name: "upper case", src: "SELECT * FROM DIR$PERSON$PERSON A JOIN DIR$H|", want: []string{"DIR$HOUSE$HOUSE H ON H.ID = A.ID_HOUSE"}},
		{name: "referencing table", src: "select * from dir$house$house h left join dir$p|", want: []string{"dir$person$person p on p.id_house = h.id"}},
		{name: "table after space", src: "select * from doc d join |", trigger: " ", want: []string{"doc_line dl on dl.year_no = d.year_no and dl.doc_num = d.num"}},
		{name: "cross join", src: from + "cross join dir$h|"},
		{name: "table of an existing join", src: from + "join dir$h| h on h.id = a.id_house"},
		{name: "condition after the alias", src: from + "inner join dir$house$house h |", want: []string{"on h.id = a.id_house"}},
		{name: "condition after the alias and space", src: from + "inner join dir$house$house h |", trigger: " ", want: []string{"on h.id = a.id_house"}},
		{name: "typed on", src: from + "join dir$house$house h o|", want: []string{"on h.id = a.id_house"}},
		{name: "no alias yet, space", src: from + "join dir$house$house |", trigger: " "},
		{name: "alias being typed", src: from + "join dir$house$house h|"},
		{name: "condition", src: from + "join dir$house$house h on |", trigger: " ", want: []string{"h.id = a.id_house"}},
		{name: "condition before where", src: from + "join dir$house$house h on | where a.id = 1", want: []string{"h.id = a.id_house"}},
		{name: "condition in parentheses", src: from + "join dir$house$house h on (|", want: []string{"h.id = a.id_house"}},
		{name: "without aliases", src: "select * from doc join doc_line on |", want: []string{"doc_line.year_no = doc.year_no and doc_line.doc_num = doc.num"}},
		{name: "self reference", src: from + "join dir$person$person p on |", want: []string{"p.id = a.id_parent", "p.id_parent = a.id"}},
		{name: "after the qualifier", src: from + "join dir$house$house h on h.|", trigger: ".", want: []string{"id = a.id_house"}},
		{name: "other qualifier", src: from + "join dir$house$house h on a.|", want: []string{"id_house = h.id"}},
		{name: "value", src: from + "join dir$house$house h on h.id = |", trigger: " ", want: []string{"a.id_house"}},
		{name: "value after the qualifier", src: from + "join dir$house$house h on h.id = a.|", want: []string{"id_house"}},
		{name: "value in where", src: "select * from dir$person$person a, dir$house$house h where a.id_house = |", want: []string{"h.id"}},
		{name: "second join", src: from + "join other o on o.id = a.id join dir$house$house h on |", want: []string{"h.id = a.id_house"}},
		{name: "no key", src: from + "join other o on |"},
		{name: "space without a key", src: from + "join other o on |", trigger: " "},
		{name: "tables of a subquery do not count", src: "select * from (select * from dir$person$person a) q join dir$house$house h on |"},
		{name: "other query of a union", src: from + "union all select * from other o join dir$house$house h on |"},
		{name: "inside exists", src: "select * from other where exists (select 1 from dir$person$person a join dir$house$house h on |)", want: []string{"h.id = a.id_house"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			res := run(t, x, tt.src, tt.trigger)
			for i, it := range res.Items {
				if it.Kind == KindJoin {
					assert.Len(t, got, i, "joins come first")
					got = append(got, it.Label)
				}
			}
			assert.Equal(t, tt.want, got)
			if tt.trigger == " " && tt.want == nil {
				assert.Empty(t, res.Items, "the list stays closed")
			}
		})
	}
}

func TestCompleteJoinSnippet(t *testing.T) {
	t.Parallel()
	r := run(t, NewIndex(joinSchema(), 5), "select * from dir$person$person a join dir$h|", "")
	require.NotEmpty(t, r.Items)
	assert.Equal(t, Item{
		Label: "dir$house$house h on h.id = a.id_house", Kind: KindJoin, Detail: "FK_HOUSE",
		Insert: `dir\$house\$house ${1:h} on $1.id = a.id_house`, Snippet: true,
	}, r.Items[0])
}

func TestNewAlias(t *testing.T) {
	t.Parallel()
	for table, want := range map[string]string{
		"DIR$HOUSE$HOUSE": "H", "ORDER_LINE": "OL", "ORDER_RULE": "OR2", "Клиенты": "T", "Mixed Case": "MC", "X$": "X",
	} {
		assert.Equal(t, want, newAlias(table, nil), table)
	}
	assert.Equal(t, "H3", newAlias("HOUSE", []ref{{relation: "A", alias: "H"}, {relation: "H2"}}))
}

func TestCompleteNextWords(t *testing.T) {
	t.Parallel()
	x := NewIndex(testSchema(), 5)
	const from = "select * from orders o "

	tests := []struct {
		src     string
		trigger string
		first   []string
		only    bool
	}{
		{src: from + "group |", trigger: " ", first: []string{"by"}, only: true},
		{src: from + "where o.id = 1 group b|", first: []string{"by"}, only: true},
		{src: from + "order |", trigger: " ", first: []string{"by"}, only: true},
		{src: from + "left |", trigger: " ", first: []string{"join", "outer join"}, only: true},
		{src: from + "where o.id is |", trigger: " ", first: []string{"null", "not null"}},
		{src: "insert |", trigger: " ", first: []string{"into"}, only: true},
		{src: "execute |", trigger: " ", first: []string{"procedure", "block", "statement"}, only: true},
		{src: "select left| from orders", first: []string{"left"}},
		{src: from + "|", first: []string{"join", "left join", "inner join", "where", "group by", "order by"}},
		{src: from + "g|", first: []string{"group by"}},
		{src: from + "where o.id g|", first: []string{"group by"}},
		{src: from + "join customer c |", first: []string{"on"}},
		{src: from + "cross join customer c |", first: []string{"join"}},
		{src: from + "where o.id |", first: []string{"is null", "is not null", "in"}},
		{src: from + "where o.id = 1 |", first: []string{"and", "or", "group by", "order by"}},
		{src: from + "where o.id between 1 and 5 |", first: []string{"and", "or"}},
		{src: from + "join customer c on c.id = o.customer_id |", first: []string{"and", "join", "left join"}},
		{src: from + "group by o.id |", first: []string{"having", "order by"}},
		{src: from + "order by o.id |", first: []string{"desc", "asc"}},
		{src: "update orders o set o.total = 1 |", first: []string{"where"}},
		{src: "select o.id |", first: []string{"from", "as"}},
		{src: "|", first: []string{"SELECT", "INSERT INTO", "UPDATE"}},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			t.Parallel()
			got := labels(run(t, x, tt.src, tt.trigger))
			require.GreaterOrEqual(t, len(got), len(tt.first))
			if !tt.only {
				got = got[:len(tt.first)]
			}
			assert.Equal(t, tt.first, got)
		})
	}
}

func TestObjects(t *testing.T) {
	t.Parallel()
	s := testSchema()
	s.Tables = append(s.Tables, &meta.Table{Name: "CITY", Fields: []*meta.Field{fld("ID", fbtypes.CodeInteger, 4)}})
	x := NewIndex(s, 5)

	tests := []struct {
		name, src string
		want      []string
	}{
		{"tables, not aliases or fields", "select c.id, name from customer c join orders o on o.customer_id = c.id", []string{"customer", "orders"}},
		{"a table as a qualifier", "select customer.id from customer", []string{"customer", "customer"}},
		{"a field named as a table", "select city from customer", []string{"customer"}},
		{"a table named as a field", "select customer.city from customer, city", []string{"customer", "customer", "city"}},
		{"alias named as a table", "select orders.id from customer orders", []string{"customer"}},
		{"a result column named as a table", "select name as orders from customer", []string{"customer"}},
		{"quoted, unknown", `select * from "Mixed Case", nothing`, []string{`"Mixed Case"`}},
		{"routines", "select f_tax(1), pk_util.answer(), upper('x') from p_orders(1)", []string{"f_tax", "pk_util", "answer", "p_orders"}},
		{"generator, exception", "select gen_id(gen_orders, 1) from rdb$relations; drop exception e_bad_order", []string{"gen_orders", "rdb$relations", "e_bad_order"}},
		{"strings and comments", "select 'customer' /* orders */ from rdb$database -- orders", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, o := range x.Objects(tt.src) {
				got = append(got, tt.src[o.Start:o.End])
			}
			assert.Equal(t, tt.want, got, strings.TrimSpace(tt.src))
		})
	}
}
