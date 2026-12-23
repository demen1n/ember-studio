package sqlformat

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFormat(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, in, want string }{
		{"clauses", "select a,b from t where a=1 and b>-2 order by a desc", `select a, b
from t
where a = 1 and b > -2
order by a desc`},
		{"case of letters stays", "Select A From \"My Table\" Where x='a  b'", `Select A
From "My Table"
Where x = 'a  b'`},
		{"joins", "select * from a left outer join b on b.id=a.id cross join c join d using(x)", `select *
from a
left outer join b on b.id = a.id
cross join c
join d using (x)`},
		{
			"a long list",
			"select first 10 distinct customer.identifier_long, customer.name_of_customer_long, coalesce(customer.discount, 0) as disc, customer.city from customer",
			`select first 10 distinct
  customer.identifier_long,
  customer.name_of_customer_long,
  coalesce(customer.discount, 0) as disc,
  customer.city
from customer`,
		},
		{
			"long conditions, AND of BETWEEN",
			"select 1 from orders where order_date between date '2026-01-01' and date '2026-12-31' and (status = 1 or status = 2) or customer_name like '%x%'",
			`select 1
from orders
where order_date between date '2026-01-01' and date '2026-12-31'
  and (status = 1 or status = 2)
  or customer_name like '%x%'`,
		},
		{"a short subquery", "select * from t where id in(select id from x)", `select *
from t
where id in (select id from x)`},
		{
			"a long subquery",
			"select * from t where exists(select 1 from very_long_table_name x where x.first_column = t.first_column and x.second_column = t.second_column)",
			`select *
from t
where exists (
  select 1
  from very_long_table_name x
  where x.first_column = t.first_column and x.second_column = t.second_column
)`,
		},
		{"FROM that is no clause", "select extract(year from d), trim(both from s) from t where a is distinct from b", `select extract(year from d), trim(both from s)
from t
where a is distinct from b`},
		{"functions named as joins", "select left(a,2), right (b, 3) from t", `select left(a, 2), right (b, 3)
from t`},
		{"insert", "insert into t(a,b) values(1,:b) returning id", `insert into t(a, b)
values (1, :b)
returning id`},
		{"update", "update t set a=a-1,b=- 1 where id=?", `update t
set a = a - 1, b = -1
where id = ?`},
		{"delete", "delete from t where id=1", `delete from t
where id = 1`},
		{"merge", "merge into t using s on t.id=s.id when matched then update set a=1 when not matched then insert(a) values(2)", `merge into t
using s on t.id = s.id
when matched then update
set a = 1
when not matched then insert(a)
values (2)`},
		{"union", "select 1 from a union all select 2 from b", `select 1
from a
union all
select 2
from b`},
		{"line comments", "select a, -- first\nb -- second\nfrom t -- all\nwhere a=1", `select
  a, -- first
  b -- second
from t -- all
where a = 1`},
		{"comments of their own lines", "select a\n-- from what\nfrom t", `select a
-- from what
from t`},
		{"two signs are not a comment", "select a - -1, - -b from t", `select a - -1, - -b
from t`},
		{"count of all", "select count( * ),t.* from t", `select count(*), t.*
from t`},
		{"a column named as a keyword", "select t.end, t.from from t", `select t.end, t.from
from t`},

		{"a common table", "with recursive x as (select 1 from a) select * from x for update with lock", `with recursive x as (select 1 from a)
select *
from x
for update with lock`},
		{"DDL stays", "create table  t(a int)", "create table  t(a int)"},
		{"a block stays", "execute block as begin  end", "execute block as begin  end"},
		{"an open parenthesis stays", "select  (1", "select  (1"},
		{"an extra one stays", "select  1)", "select  1)"},
		{"an open CASE stays", "select  case when 1 then (2 end)", "select  case when 1 then (2 end)"},
		{"nothing", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := Format(tt.in)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, got, Format(got), "formatted twice")
		})
	}
}

func TestFormatLongCase(t *testing.T) {
	t.Parallel()
	in := "select id, case when status_of_order = 1 then 'the order is new' when status_of_order = 2 then 'paid' else 'unknown' end as status from t"
	assert.Equal(t, `select
  id,
  case
    when status_of_order = 1 then 'the order is new'
    when status_of_order = 2 then 'paid'
    else 'unknown'
  end as status
from t`, Format(in))
}

func FuzzFormat(f *testing.F) {
	for _, s := range []string{
		"select a, -- c\r\n b /* x\n */ from (select 1 from t) where a - -1 = - -2", "with a as (select 1 from b) select * from a",
		"select case a when 1 then 2 end from t for update with lock", "merge into a using b on 1=1 when matched then delete",
		"select a[1:2], t . x, 1 . 5 from t", "select 1 --", "with", "select ,,, from from", "update set set = = 1", "select\x00(\xff)",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		out := Format(src)
		if !sameTokens(src, out) {
			t.Fatalf("tokens of %q changed: %q", src, out)
		}
		if again := Format(out); again != out {
			t.Fatalf("%q became %q, then %q", src, out, again)
		}
	})
}
