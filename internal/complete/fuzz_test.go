package complete

import "testing"

func FuzzComplete(f *testing.F) {
	for _, s := range []string{
		"", "select | from customer c", "select c. from customer c join orders o on ", "select * from (select id from customer) x where x.",
		"execute block returns (a int) as declare v type of column customer.name; begin select id from orders into :", "with r as (select 1 a from rdb$database) select r. from r",
		"create procedure p (a int) as declare function f(b int) returns int as begin return b; end begin a = f(", "update customer set ", "insert into orders (", "execute procedure pk_util.",
		"\xff\"", "((((", "'", "q'{", "/*", "end end end", "case case when", "select \"Имя\".",
	} {
		f.Add(s, len(s))
		f.Add(s, len(s)/2)
	}
	x := NewIndex(testSchema(), 5)
	f.Fuzz(func(t *testing.T, text string, offset int) {
		offset = max(0, min(offset, len(text)))
		for _, trigger := range []string{"", ".", " ", ":"} {
			if r := x.Complete(text, offset, trigger); r.From < 0 || r.From > offset {
				t.Fatalf("replaces from %d at %d", r.From, offset)
			}
		}
		x.Hover(text, offset)
		x.Definition(text, offset)
		end := 0
		for _, o := range x.Objects(text) {
			if o.Start < end || o.End <= o.Start || o.End > len(text) {
				t.Fatalf("object %+v after %d", o, end)
			}
			end = o.End
		}
	})
}
