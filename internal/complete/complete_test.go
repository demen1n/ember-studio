package complete

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// run completes src at the | mark.
func run(t *testing.T, x *Index, src, trigger string) Result {
	t.Helper()
	at := strings.Index(src, "|")
	require.GreaterOrEqual(t, at, 0, "no cursor mark")
	return x.Complete(src[:at]+src[at+1:], at, trigger)
}

func labels(r Result) []string {
	out := make([]string, len(r.Items))
	for i, it := range r.Items {
		out[i] = it.Label
	}
	return out
}

func TestComplete(t *testing.T) {
	t.Parallel()
	x := NewIndex(testSchema(), 5)

	tests := []struct {
		name    string
		src     string
		trigger string
		first   string   // expected first label, if set
		has     []string // labels that must be offered
		not     []string // labels that must not be offered
		empty   bool
	}{
		{name: "statement start", src: "|", has: []string{"SELECT", "INSERT INTO", "EXECUTE PROCEDURE"}, not: []string{"CUSTOMER", "COALESCE"}},
		{name: "keyword prefix", src: "sel|", first: "select"},
		{name: "keyword prefix upper", src: "SEL|", first: "SELECT"},
		{name: "from relations", src: "select * from |", has: []string{"customer", "v_customer", "orders", "p_orders", "pk_util"}, not: []string{"p_log", "SELECT"}},
		{name: "from prefix lower", src: "select * from cus|", first: "customer"},
		{name: "from prefix upper", src: "SELECT * FROM CUS|", first: "CUSTOMER"},
		{name: "join relations", src: "select * from customer c join |", has: []string{"orders"}},
		{name: "from list comma", src: "select * from customer c, |", has: []string{"orders", "p_orders"}},
		{name: "after relation alias", src: "select * from customer c |", has: []string{"where", "join", "left join"}, not: []string{"orders", "id"}},
		{name: "alias below cursor", src: "select c.| from customer c", has: []string{"id", "name", "city"}, not: []string{"customer_id", "select"}},
		{name: "alias field prefix", src: "select c.na| from customer c", first: "name"},
		{name: "two aliases", src: "select | from customer c join orders o on o.customer_id = c.id", has: []string{"c", "o", "customer_id", "city", "coalesce"}},
		{name: "aliases first", src: "select | from customer c join orders o on o.customer_id = c.id", first: "c"},
		{name: "second alias fields", src: "select o.| from customer c join orders o on 1 = 1", has: []string{"total", "created"}, not: []string{"city"}},
		{name: "where alias dot", src: "select * from customer c where c.|", has: []string{"id", "city"}},
		{name: "where columns", src: "select * from customer c where |", has: []string{"c", "city", "not", "f_tax"}},
		{name: "relation name qualifier", src: "select * from customer where customer.|", has: []string{"city"}},
		{name: "unknown qualifier", src: "select x.| from (select 1 a from rdb$database) x", empty: true},
		{name: "order by alias", src: "select * from orders o order by o.|", has: []string{"total"}},
		{name: "group by fields", src: "select * from orders group by |", has: []string{"total", "orders"}},
		{name: "update set fields", src: "update customer set |", has: []string{"city", "name"}},
		{name: "update tables", src: "update |", has: []string{"customer", "v_customer"}, not: []string{"p_orders"}},
		{name: "insert into tables", src: "insert into |", has: []string{"orders"}},
		{name: "insert column list", src: "insert into customer (|", has: []string{"id", "name", "city"}, not: []string{"total"}},
		{name: "insert column list after comma", src: "insert into customer (id, |) values (1, 2)", has: []string{"city"}, not: []string{"coalesce"}},
		{name: "values expression", src: "insert into customer (id, name) values (|", has: []string{"coalesce", "f_tax"}, not: []string{"city"}},
		{name: "delete from", src: "delete from |", has: []string{"orders"}},
		{name: "execute procedure", src: "execute procedure |", has: []string{"p_log", "p_orders", "pk_util"}},
		{name: "package procedures", src: "execute procedure pk_util.|", has: []string{"log_it", "answer"}, not: []string{"secret"}},
		{name: "package functions", src: "select pk_util.| from rdb$database", has: []string{"answer"}, not: []string{"secret"}},
		{name: "gen_id generators", src: "select gen_id(|", has: []string{"gen_orders"}, not: []string{"rdb$1"}},
		{name: "next value for", src: "select next value for |", has: []string{"gen_orders"}},
		{name: "exception", src: "create procedure p as begin exception |", has: []string{"e_bad_order"}},
		{name: "inside string", src: "select 'from |' from rdb$database", empty: true},
		{name: "inside line comment", src: "select 1 from t -- from |", empty: true},
		{name: "inside block comment", src: "select /* from | */ 1 from t", empty: true},
		{name: "unterminated string", src: "select 'abc|", empty: true},
		{name: "after string is fine", src: "select 'a' |", has: []string{"from"}},
		{name: "named parameter", src: "select * from t where id = :i|", empty: true},
		{name: "trigger new", src: "create trigger t1 for customer before insert as begin new.| end", has: []string{"city"}},
		{name: "trigger on old", src: "create trigger t1 active after update on customer as begin if (old.| end", has: []string{"name"}},
		{name: "drop view", src: "drop view |", has: []string{"v_customer"}, not: []string{"customer"}},
		{name: "alter procedure", src: "alter procedure |", has: []string{"p_log"}},
		{name: "quoted relation", src: `select * from "Mix|`, first: `"Mixed Case"`},
		{name: "after a value keywords first", src: "select * from customer c where c.id = 1 |", first: "and"},
		{name: "alias prefix", src: "select c| from customer c", first: "c"},
		{name: "second statement", src: "select * from customer;\nselect * from orders o where o.|", has: []string{"total"}, not: []string{"city"}},
		{name: "new statement after semicolon", src: "select * from customer c;\n|", has: []string{"SELECT"}, not: []string{"c", "city"}},
		{name: "after parameter", src: "select * from orders o where o.id = :id and o.|", has: []string{"total"}},
		{name: "space after from", src: "select * from |", trigger: " ", has: []string{"customer"}},
		{name: "space in columns", src: "select * from customer where |", trigger: " ", empty: true},
		{name: "word start match", src: "select * from line|", first: "order_line"},
		{name: "substring match", src: "select * from stom|", has: []string{"customer", "v_customer"}},
		{name: "system relations", src: "select * from rdb$rel|", first: "rdb$relations"},
		{name: "select list before from", src: "select c.id, | from customer c where c.id > 0", has: []string{"city"}},
		{name: "cte", src: "with x as (select id from customer) select x.| from x", empty: true},
		{name: "procedure outputs", src: "select p.| from p_orders(1) p", has: []string{"order_id", "total"}},
		{name: "subquery sees outer alias", src: "select * from customer c where exists (select 1 from orders o where o.customer_id = c.|)", has: []string{"id"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := labels(run(t, x, tt.src, tt.trigger))
			if tt.empty {
				assert.Empty(t, got)
				return
			}
			require.NotEmpty(t, got)
			if tt.first != "" {
				assert.Equal(t, tt.first, got[0], "%v", got)
			}
			for _, h := range tt.has {
				assert.Contains(t, got, h)
			}
			for _, n := range tt.not {
				assert.NotContains(t, got, n)
			}
		})
	}
}

func TestCompleteFromAndSnippets(t *testing.T) {
	t.Parallel()
	x := NewIndex(testSchema(), 5)

	r := run(t, x, "select * from cus|", "")
	assert.Equal(t, len("select * from "), r.From)

	r = run(t, x, `select * from "Mix|`, "")
	assert.Equal(t, len("select * from "), r.From, "the quote is replaced too")

	r = run(t, x, "execute procedure p_l|", "")
	require.NotEmpty(t, r.Items)
	assert.Equal(t, Item{Label: "p_log", Kind: KindProcedure, Detail: "(MSG VARCHAR(0))", Insert: "p_log(${1:msg})", Snippet: true}, r.Items[0])

	r = run(t, x, "select rdb$get_con|", "")
	require.NotEmpty(t, r.Items)
	assert.Equal(t, `rdb\$get_context($0)`, r.Items[0].Insert)
}

func TestCompleteVersions(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		major int
		has   bool
	}{{3, false}, {4, true}, {5, true}} {
		got := labels(run(t, NewIndex(testSchema(), tt.major), "select cast(1 as int1|", ""))
		assert.Equal(t, tt.has, contains(got, "int128"), "FB%d", tt.major)
		got = labels(run(t, NewIndex(testSchema(), tt.major), "select crypt_h|", ""))
		assert.Equal(t, tt.has, contains(got, "crypt_hash"), "FB%d", tt.major)
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
