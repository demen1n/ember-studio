package stepper

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/psql"
)

func TestSites(t *testing.T) {
	t.Parallel()
	// A call the server may leave out has a ? after it.
	tests := []struct{ expr, want string }{
		{"f(1) + g(2)", "f(1) g(2)"},
		{"f(g(1), h())", "g(1) h() f(g(1), h())"},
		{"pk.f(a) * (b + f(1))", "pk.f(a) f(1)"},
		{"f(1) > 0 and g(2) = 1", "f(1) g(2)?"},
		{"(f(1) = 1 or f(2) = 1) = h(3)", "f(1) f(2)? h(3)"},
		{"f(a or g(1), g(2))", "g(1)? g(2) f(a or g(1), g(2))"},
		{"coalesce(f(1), f(2)) + f(3)", "f(1) f(2)? coalesce(f(1), f(2)) f(3)"},
		{"case f(1) when 1 then f(2) end + f(3)", "f(1)? f(2)? f(3)"},
		{"f(case when a then 1 end)", "f(case when a then 1 end)"},
		{"a in (f(1), f(2))", "f(1)? f(2)?"},
		{"f(1) = 1 and f(g(2)) + 1 in (1, 2)", "f(1) g(2)? f(g(2))?"},
		{"f(1) = 0 = (f(2) in (1))", "f(1) f(2)?"},
		{"nullif(f(1), 0)", "f(1)? nullif(f(1), 0)"},
		{"(select f(id) from t) + f(1)", "f(id)? f(1)"},
		{"'f(1)' || \"F\"(:x) -- g(1)", "\"F\"(:x)"},
	}
	for _, tt := range tests {
		t.Run(tt.expr, func(t *testing.T) {
			t.Parallel()
			const before = "x = "
			src := before + tt.expr
			var got []string
			for _, s := range sites(src, psql.Span{Start: len(before), End: len(src)}) {
				text := s.Of(src)
				if s.name.Name == "IN" {
					continue
				}
				if s.maybe {
					text += "?"
				}
				got = append(got, text)
			}
			assert.Equal(t, tt.want, strings.Join(got, " "))
		})
	}
}

func TestSiteArguments(t *testing.T) {
	t.Parallel()
	src := "f(a, g(b, c), (d), case when e then 1, 2 end)"
	all := sites(src, psql.Span{End: len(src)})
	args := all[len(all)-1].args
	got := make([]string, 0, len(args))
	for _, a := range args {
		got = append(got, a.Of(src))
	}
	assert.Equal(t, []string{"a", "g(b, c)", "(d)", "case when e then 1, 2 end"}, got)
}

func packageOf(t *testing.T, header, body string) *pack {
	t.Helper()
	h, _, err := parseUnit("", "create package pk as begin "+header+" end")
	require.NoError(t, err)
	b, _, err := parseUnit("b", "create package body pk as begin "+body+" end")
	require.NoError(t, err)
	b.pack = &pack{name: "PK", sql: "pk", header: h, body: b, table: func(n string) bool { return n == "T" }}
	return b.pack
}

func TestAdapt(t *testing.T) {
	t.Parallel()
	p := packageOf(t, "function pub() returns integer; procedure rows_ returns (i integer); procedure t; function log_() returns integer;",
		"function priv() returns integer as begin return 1; end procedure own as begin end")
	tests := []struct {
		code, want string
		need       int
	}{
		{"x = pub() + upper(pub);", "x = pk.pub() + upper(pub);", 0},
		{"x = priv() + pk.priv();", "x = priv() + priv();", 2},
		{"x = pk.pub() + other.priv();", "x = pk.pub() + other.priv();", 0},
		{"execute procedure own;", "execute procedure own;", 1},
		{"select i from rows_ join rows_ on 1 = 1", "select i from pk.rows_ join pk.rows_ on 1 = 1", 0},
		{"select * from t, rows_()", "select * from t, pk.rows_()", 0},
		{"insert into log_ (id) values (log_())", "insert into log_ (id) values (pk.log_())", 0},
		{"x = hidden(1) || 'pub()';", "x = hidden(1) || 'pub()';", 0},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			t.Parallel()
			got, need := p.adapt(tt.code, func(psql.Kind, string) bool { return false })
			assert.Equal(t, tt.want, got)
			assert.Len(t, need, tt.need)
		})
	}
}

func TestEmbed(t *testing.T) {
	t.Parallel()
	p := packageOf(t, "function pub() returns integer;", `
function a(x integer = 1, y varchar(5) default 'as') returns integer as begin return b(x) + pub(); end
function b(x integer = 2) returns integer;
function b(x integer) returns integer as begin return a(x); end
function d(x integer = 5) returns integer;
function e() returns integer as begin return d(); end
function d(x integer) returns integer as begin return d(x - 1); end
function c() returns integer as declare procedure s as begin end begin return 1; end`)
	_, _, err := p.embed([]member{{psql.Function, "A"}})
	require.ErrorContains(t, err, "по кругу")
	p.ahead = true
	headers, bodies, err := p.embed([]member{{psql.Function, "A"}})
	require.NoError(t, err)
	assert.Equal(t, []string{
		"DECLARE function b(x integer = 2) returns integer;",
		"DECLARE function a(x integer = 1, y varchar(5) default 'as') returns integer;",
	}, headers)
	assert.Equal(t, []string{
		"DECLARE function b(x integer) returns integer as begin return a(x); end",
		"DECLARE function a(x integer , y varchar(5) ) returns integer as begin return b(x) + pk.pub(); end",
	}, bodies)

	headers, bodies, err = p.embed([]member{{psql.Function, "E"}})
	require.NoError(t, err)
	assert.Empty(t, headers)
	assert.Equal(t, []string{
		"DECLARE function d(x integer = 5) returns integer as begin return d(x - 1); end",
		"DECLARE function e() returns integer as begin return d(); end",
	}, bodies)
	_, _, err = p.embed([]member{{psql.Function, "C"}})
	require.ErrorContains(t, err, "свои подпрограммы")
}
