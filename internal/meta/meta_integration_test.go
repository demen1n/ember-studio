//go:build integration

package meta

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

// fixture returns the test schema statements for a server version.
func fixture(t *testing.T, major int) []string {
	t.Helper()

	files := []string{"schema.sql"}
	if major >= 4 {
		files = append(files, "schema_fb4.sql")
	}
	if major >= 5 {
		files = append(files, "schema_fb5.sql")
	}

	stmts := make([]string, 0, 200)
	for _, f := range files {
		data, err := os.ReadFile("../../testdata/meta/" + f) //nolint:gosec // fixed fixture names
		require.NoError(t, err)
		stmts = append(stmts, splitScript(string(data))...)
	}
	return stmts
}

func load(ctx context.Context, t *testing.T, conn *fb.Conn) *Schema {
	t.Helper()

	tx, err := conn.BeginReadOnly(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	s, err := Load(ctx, tx, conn.Info().Version)
	require.NoError(t, err)
	return s
}

// TestRoundTrip: the DDL of the test schema, run on an empty database,
// gives the same metadata.
func TestRoundTrip(t *testing.T) {
	t.Parallel()

	for _, srv := range fbtest.Servers(t) {
		for _, charset := range []string{"UTF8", "WIN1251"} {
			t.Run(srv.Name+"/"+charset, func(t *testing.T) {
				t.Parallel()

				ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
				defer cancel()

				src := fbtest.Open(ctx, t, srv, charset)
				fbtest.Exec(ctx, t, src, fixture(t, srv.Major)...)
				want := load(ctx, t, src)

				script := Render(want.Script())
				dst := fbtest.Open(ctx, t, srv, charset)
				fbtest.Exec(ctx, t, dst, splitScript(script)...)
				got := load(ctx, t, dst)

				normalize(want)
				normalize(got)
				if !assert.Equal(t, want, got) {
					t.Logf("script:\n%s", script)
				}

				// Second generation is identical text: nothing drifts.
				assert.Equal(t, script, Render(load(ctx, t, dst).Script()))
			})
		}
	}
}

// normalize drops what a re-created database names or numbers on its own:
// system objects, generated constraint and index names, identity generators.
func normalize(s *Schema) {
	s.Tables = slices.DeleteFunc(s.Tables, func(t *Table) bool { return t.System })
	s.Views = slices.DeleteFunc(s.Views, func(v *View) bool { return v.System })
	s.Procedures = slices.DeleteFunc(s.Procedures, func(p *Procedure) bool { return p.System })
	s.Functions = slices.DeleteFunc(s.Functions, func(f *Function) bool { return f.System })
	s.Packages = slices.DeleteFunc(s.Packages, func(p *Package) bool { return p.System })
	s.Triggers = slices.DeleteFunc(s.Triggers, func(t *Trigger) bool { return t.System })
	s.Generators = slices.DeleteFunc(s.Generators, func(g *Generator) bool { return g.System })
	s.Exceptions = slices.DeleteFunc(s.Exceptions, func(e *Exception) bool { return e.System })
	s.Roles = slices.DeleteFunc(s.Roles, func(r *Role) bool { return r.System })
	s.Indices = slices.DeleteFunc(s.Indices, func(ix *Index) bool { return ix.System })

	blank := func(name string) string {
		if isAutoName(name) {
			return ""
		}
		return name
	}
	for _, t := range s.Tables {
		for _, f := range t.Fields {
			if f.Identity != nil {
				f.Identity.Generator = ""
			}
		}
		for _, c := range t.Constraints {
			c.Name, c.Index = blank(c.Name), blank(c.Index)
		}
		slices.SortFunc(t.Constraints, func(a, b *Constraint) int {
			return cmp.Or(cmp.Compare(a.Kind, b.Kind), strings.Compare(strings.Join(a.Fields, ","), strings.Join(b.Fields, ",")))
		})
	}
	for _, ix := range s.Indices {
		ix.Name, ix.Constraint = blank(ix.Name), blank(ix.Constraint)
	}
	slices.SortFunc(s.Indices, func(a, b *Index) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Table, b.Table),
			strings.Compare(strings.Join(a.Fields, ","), strings.Join(b.Fields, ",")))
	})
	for _, v := range s.Views {
		slices.Sort(v.DependsOn)
	}
}

// TestLoadedSchema checks the model against the fixture, so that the
// round trip cannot pass by losing the same detail twice.
func TestLoadedSchema(t *testing.T) {
	t.Parallel()

	srv := fbtest.Servers(t)[0]
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	conn := fbtest.Open(ctx, t, srv, "UTF8")
	fbtest.Exec(ctx, t, conn, fixture(t, srv.Major)...)
	s := load(ctx, t, conn)

	cust, ok := s.Table("CUSTOMER")
	require.True(t, ok)

	var util *Package
	for _, p := range s.Packages {
		if p.Name == "PK_UTIL" {
			util = p
		}
	}
	require.NotNil(t, util)
	require.Len(t, util.Procedures, 1)
	assert.Equal(t, "LOG_IT", util.Procedures[0].Name)
	assert.Equal(t, "MSG", util.Procedures[0].Inputs[0].Name)
	require.Len(t, util.Functions, 2)
	assert.Equal(t, "ANSWER", util.Functions[0].Name)
	assert.False(t, util.Functions[0].Private)
	assert.True(t, util.Functions[1].Private, "SECRET is declared only in the body")
	assert.Equal(t, "Покупатели", cust.Description)

	fields := map[string]*Field{}
	for _, f := range cust.Fields {
		fields[f.Name] = f
	}
	assert.Equal(t, "D_NAME", fields["NAME"].Domain)
	assert.True(t, fields["NAME"].NotNull)
	assert.Equal(t, "WIN1251", fields["NAME"].Type.Charset)
	assert.Equal(t, "PXW_CYRL", fields["NAME"].Type.Collation)
	assert.Empty(t, fields["NAME"].OwnCollation)
	assert.Equal(t, "WIN1251_UA", fields["NAME_CI"].OwnCollation)
	assert.Equal(t, "UNICODE_CI", fields["EMAIL"].OwnCollation)
	assert.Equal(t, "0", fields["BALANCE"].Default)
	assert.Equal(t, "(BALANCE * QTY)", fields["TOTAL"].Computed)
	assert.NotNil(t, fields["ID"].Identity)
	assert.Equal(t, "BLOB SUB_TYPE BINARY SEGMENT SIZE 4096", fields["PHOTO"].Type.SQL())
	assert.Equal(t, `"lower"`, q(fields["lower"].Name))

	orders, _ := s.Table("ORDERS")
	var fk *Constraint
	for _, c := range orders.Constraints {
		if c.Name == "FK_ORDERS_CUSTOMER" {
			fk = c
		}
	}
	require.NotNil(t, fk)
	assert.Equal(t, "CUSTOMER", fk.RefTable)
	assert.Equal(t, []string{"ID"}, fk.RefFields)
	assert.Equal(t, "CASCADE", fk.OnDelete)
	assert.Equal(t, "SET NULL", fk.OnUpdate)

	p := s.procedure("P_LIST")
	require.NotNil(t, p)
	assert.Equal(t, ProcedureSelectable, p.Kind)
	assert.Equal(t, "10", p.Inputs[1].Default)
	assert.Equal(t, "CUSTOMER", p.Outputs[1].TypeOfTable)
	assert.True(t, p.Outputs[2].TypeOf)
	assert.Equal(t, "D_MONEY", p.Outputs[2].Domain)

	tr := s.trigger("TR_DDL")
	require.NotNil(t, tr)
	assert.Equal(t, "BEFORE CREATE TABLE OR DROP PROCEDURE", tr.Type.SQL())
	assert.Nil(t, s.trigger("CHECK_1"), "CHECK constraint triggers are hidden")

	assert.Equal(t, []string{"CUSTOMER"}, s.view("V_CUSTOMER").DependsOn)
}

// TestLoadThousandTables: metadata of 1000 tables loads in under 3 seconds.
func TestLoadThousandTables(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	t.Parallel()

	srv := fbtest.Servers(t)[0]
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()

	conn := fbtest.Open(ctx, t, srv, "UTF8")

	tx, err := conn.BeginTx(ctx)
	require.NoError(t, err)
	for i := range 1000 {
		_, err := tx.ExecContext(ctx, fmt.Sprintf(`CREATE TABLE T%04d (
  ID INTEGER NOT NULL PRIMARY KEY, NAME VARCHAR(100), AMOUNT NUMERIC(15,2), CREATED TIMESTAMP,
  NOTE BLOB SUB_TYPE TEXT, FLAG BOOLEAN, CODE CHAR(10), PARENT_ID INTEGER, QTY SMALLINT, RATE DOUBLE PRECISION)`, i))
		require.NoError(t, err)
	}
	require.NoError(t, tx.Commit())

	tx, err = conn.BeginTx(ctx)
	require.NoError(t, err)
	for i := range 1000 {
		_, err := tx.ExecContext(ctx, fmt.Sprintf(`CREATE INDEX IX_T%04d_NAME ON T%04d (NAME)`, i, i))
		require.NoError(t, err)
	}
	require.NoError(t, tx.Commit())

	start := time.Now()
	s := load(ctx, t, conn)
	elapsed := time.Since(start)

	assert.Len(t, userTables(s.Tables), 1000)
	assert.Less(t, elapsed, 3*time.Second, "metadata load took %s", elapsed)
	t.Logf("loaded 1000 tables in %s", elapsed)
}

// TestLoadTextLengths: text comes whole on both sides of the inline limits
// and in both modes, with Cyrillic in a single-byte connection charset.
func TestLoadTextLengths(t *testing.T) {
	t.Parallel()

	line := "  x = x + 1; -- комментарий\n"
	short := "BEGIN\n" + line + "END"
	long := "BEGIN\n" + strings.Repeat(line, sourceChars/len([]rune(line))+1) + "END"
	longDesc := strings.Repeat("описание ", shortChars/9+1)

	for _, srv := range fbtest.Servers(t) {
		for _, charset := range []string{"UTF8", "WIN1251"} {
			t.Run(srv.Name+"/"+charset, func(t *testing.T) {
				t.Parallel()

				ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
				defer cancel()

				conn := fbtest.Open(ctx, t, srv, charset)
				fbtest.Exec(ctx, t, conn,
					"CREATE PROCEDURE P_SHORT AS DECLARE x INTEGER = 0;\n"+short,
					"CREATE PROCEDURE P_LONG AS DECLARE x INTEGER = 0;\n"+long,
					"COMMENT ON PROCEDURE P_SHORT IS 'коротко'",
					"COMMENT ON PROCEDURE P_LONG IS '"+longDesc+"'",
				)

				for _, plain := range []bool{false, true} {
					tx, err := conn.BeginReadOnly(ctx)
					require.NoError(t, err)
					s, err := (&loader{q: tx, version: conn.Info().Version, plainBlobs: plain, bodies: true}).load(ctx)
					_ = tx.Rollback()
					require.NoError(t, err)

					p, l := s.procedure("P_SHORT"), s.procedure("P_LONG")
					require.NotNil(t, p)
					require.NotNil(t, l)
					assert.Equal(t, "DECLARE x INTEGER = 0;\n"+short, p.Source, "plain=%v", plain)
					assert.Equal(t, "DECLARE x INTEGER = 0;\n"+long, l.Source, "plain=%v", plain)
					assert.Equal(t, "коротко", p.Description, "plain=%v", plain)
					assert.Equal(t, longDesc, l.Description, "plain=%v", plain)
				}
			})
		}
	}
}

// TestOutline: the cache has no bodies, WithBodies reads those of one
// object into a copy, and DDL without them is refused.
func TestOutline(t *testing.T) {
	t.Parallel()

	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
			defer cancel()

			conn := fbtest.Open(ctx, t, srv, "UTF8")
			fbtest.Exec(ctx, t, conn, fixture(t, srv.Major)...)
			full := load(ctx, t, conn)
			cache := NewCache(conn, slog.New(slog.DiscardHandler))
			outline, err := cache.Schema(ctx)
			require.NoError(t, err)

			functions, _ := userFunctions(full.Functions)
			objects := []struct {
				kind Kind
				name string
			}{
				{KindProcedure, userProcedures(full.Procedures)[0].Name},
				{KindFunction, functions[0].Name},
				{KindPackage, firstUser(full.Packages, func(p *Package) bool { return p.System }).Name},
				{KindView, firstUser(full.Views, func(v *View) bool { return v.System }).Name},
				{KindTrigger, userTriggers(full.Triggers)[0].Name},
				{KindTable, userTriggers(full.Triggers)[0].Table},
			}
			for _, o := range objects {
				_, err := outline.CreateScript(o.kind, o.name)
				require.ErrorIs(t, err, ErrNoBodies, "%s %s", o.kind, o.name)

				filled, err := cache.WithBodies(ctx, o.kind, o.name)
				require.NoError(t, err)
				got, err := filled.CreateScript(o.kind, o.name)
				require.NoError(t, err)
				want, err := full.CreateScript(o.kind, o.name)
				require.NoError(t, err)
				assert.Equal(t, Render(want), Render(got), "%s %s", o.kind, o.name)
			}

			for _, p := range outline.Procedures {
				assert.Empty(t, p.Source, "the cached schema stays without bodies")
			}
		})
	}
}

func userTriggers(list []*Trigger) []*Trigger {
	return slices.DeleteFunc(slices.Clone(list), func(t *Trigger) bool { return t.System || t.Table == "" })
}

func firstUser[T any](list []*T, system func(*T) bool) *T {
	for _, x := range list {
		if !system(x) {
			return x
		}
	}
	panic("no user object in the fixture")
}
