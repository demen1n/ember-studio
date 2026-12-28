package complete

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/meta"
)

// domainIndex has a domain named as a table and a parameter are.
func domainIndex() *Index {
	s := testSchema()
	s.Domains = append(s.Domains, &meta.Domain{Name: "AMOUNT"}, &meta.Domain{Name: "ORDERS"}, &meta.Domain{Name: "my type"})
	return NewIndex(s, 5)
}

func TestDomainNames(t *testing.T) {
	t.Parallel()
	x := domainIndex()
	tests := []struct {
		name, src string
		want      []string
	}{
		{"parameters", "create procedure p (a dom$key, b int = 5, c dom$amount not null) returns (d dom$key, e numeric(9, 2), f amount) as begin end", []string{"dom$key", "dom$amount", "dom$key", "amount"}},
		{"result of a function", "create function f (a dom$key = 1) returns dom$amount as begin end", []string{"dom$key", "dom$amount"}},
		{"package", "create package pk as begin procedure a (x dom$key) returns (y dom$amount); function b (z dom$key) returns amount; end", []string{"dom$key", "dom$amount", "dom$key", "amount"}},
		{"variables", "create procedure p as declare variable a dom$key; declare b dom$amount = 0; begin end", []string{"dom$key", "dom$amount"}},
		{"trigger body", "as declare a dom$key; begin end", []string{"dom$key"}},
		{"subroutine", "create procedure p as declare function f (a dom$key) returns amount as begin end begin end", []string{"dom$key", "amount"}},
		{"block", "execute block (a dom$key = ?) returns (b dom$amount) as begin end", []string{"dom$key", "dom$amount"}},
		{"type of", "create procedure p (a type of dom$key) as declare b type of amount; begin end", []string{"dom$key", "amount"}},
		{"cast", "select cast(a as dom$key), cast(coalesce(b, (c)) as amount) from customer", []string{"dom$key", "amount"}},
		{"table", "create global temporary table t (id dom$key not null, s dom$amount check (s in (1, 2)), k amount)", []string{"dom$key", "dom$amount", "amount"}},
		{"alter table", "alter table customer add x dom$key, alter column y type dom$amount, alter z type amount", []string{"dom$key", "dom$amount", "amount"}},
		{"domain itself", "alter domain dom$key set default 0; drop domain amount", []string{"dom$key", "amount"}},
		{"quoted", `create procedure p (a "my type") as begin end`, []string{`"my type"`}},
		{"a parameter named as its domain", "create procedure p (amount amount) as begin amount = :amount + 1; end", []string{"amount"}},
		{"not a type", "select amount, x amount, cast(amount as int) as amount from orders amount where f_tax(x, amount) = amount", nil},
		{"columns of a view", "create view v (id, amount) as select id, amount from orders", nil},
		{"values", "insert into customer (id, amount) values (1, amount)", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, o := range x.Objects(tt.src) {
				if o.Domain {
					got = append(got, tt.src[o.Start:o.End])
				}
			}
			assert.Equal(t, tt.want, got, tt.src)
		})
	}
}

// TestDomainGoesFirst: in the place of a type a click opens the domain, not
// a table or a parameter of that name.
func TestDomainGoesFirst(t *testing.T) {
	t.Parallel()
	x := domainIndex()
	const src = "create procedure p (amount amount, o orders) as begin insert into orders values (:amount); end"
	for at, want := range map[int]Definition{
		len("create procedure p (amount am"):           {Kind: KindDomain, Name: "AMOUNT"},
		len("create procedure p (amount amount, o or"): {Kind: KindDomain, Name: "ORDERS"},
		len("create procedure p (am"):                  {Kind: KindLocal, Name: "AMOUNT", Offset: len("create procedure p (")},
		len(src) - len("ders values (:amount); end"):   {Kind: KindTable, Name: "ORDERS"},
	} {
		got, ok := x.Definition(src, at)
		require.True(t, ok, src[at:])
		assert.Equal(t, want, got, src[at:])
	}
}
