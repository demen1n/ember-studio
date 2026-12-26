//go:build integration

package compare_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/compare"
	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/script"
)

// schemaOf creates a database from a fixture and loads its schema.
func schemaOf(ctx context.Context, t *testing.T, srv fbtest.Server, fixture string) *meta.Schema {
	t.Helper()
	s, _ := dbOf(ctx, t, srv, fixture)
	return s
}

// dbOf creates a database from a fixture: its schema and connection.
func dbOf(ctx context.Context, t *testing.T, srv fbtest.Server, fixture string) (*meta.Schema, *fb.Conn) {
	t.Helper()
	data, err := os.ReadFile("../../testdata/compare/" + fixture) //nolint:gosec // fixed fixture names
	require.NoError(t, err)
	conn := fbtest.Open(ctx, t, srv, "UTF8")
	var stmts []string
	for _, it := range script.Parse(string(data)) {
		if it.Kind == script.Exec {
			stmts = append(stmts, it.SQL)
		}
	}
	fbtest.Exec(ctx, t, conn, stmts...)
	return load(ctx, t, conn), conn
}

func load(ctx context.Context, t *testing.T, conn *fb.Conn) *meta.Schema {
	t.Helper()
	tx, err := conn.BeginReadOnly(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	s, err := meta.Load(ctx, tx, conn.Info().Version)
	require.NoError(t, err)
	return s
}

func statuses(r compare.Report) map[string]compare.Status {
	out := map[string]compare.Status{}
	for _, it := range r.Items {
		out[string(it.Kind)+" "+it.Name] = it.Status
	}
	return out
}

func TestCompare(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	srv := fbtest.Servers(t)[0]
	src := schemaOf(ctx, t, srv, "source.sql")
	dst := schemaOf(ctx, t, srv, "target.sql")

	r, err := compare.Run(ctx, src, dst, compare.Options{})
	require.NoError(t, err)
	assert.Equal(t, map[string]compare.Status{
		"domain D_CODE":        compare.OnlySource,
		"domain D_NAME":        compare.Differs,
		"domain D_OLD":         compare.OnlyTarget,
		"table CLIENT":         compare.Differs,
		"table DOC":            compare.Same,
		"table ONLY_DST":       compare.OnlyTarget,
		"table ONLY_SRC":       compare.OnlySource,
		"index IX_CLIENT_NAME": compare.Differs,
		"index IX_DOC_SUM":     compare.OnlySource,
		"view V_CLIENT":        compare.Same,
		"procedure P_CHANGED":  compare.Differs,
		"procedure P_SAME":     compare.Same,
		"trigger DOC_BI":       compare.Same,
		"generator SEQ_DOC":    compare.Same,
		"exception E_BAD":      compare.Same,
	}, statuses(r), "constraint names INTEG_n and RDB$PRIMARYn differ, the tables do not")

	for _, it := range r.Items {
		switch string(it.Kind) + " " + it.Name {
		case "table CLIENT":
			assert.Equal(t, []string{"≠ столбец PHONE", "+ столбец NOTE", "− столбец OLD_CODE"}, it.Details)
			assert.Contains(t, it.Source, "NOTE VARCHAR(200)")
			assert.Contains(t, it.Target, "OLD_CODE INTEGER")
		case "procedure P_CHANGED":
			assert.Contains(t, it.Source, "B = A * 2;")
			assert.Contains(t, it.Target, "B = A * 3;")
		case "domain D_OLD":
			assert.Empty(t, it.Source)
			assert.NotEmpty(t, it.Target)
		}
	}

	// Descriptions are compared on demand only.
	r, err = compare.Run(ctx, src, dst, compare.Options{Kinds: []meta.Kind{meta.KindTable}, Descriptions: true})
	require.NoError(t, err)
	for _, it := range r.Items {
		if it.Name == "CLIENT" {
			assert.Contains(t, it.Details, "описание таблицы")
		}
	}
	assert.Len(t, r.Items, 4, "only the kinds asked for")

	// A schema compared with itself is all the same.
	r, err = compare.Run(ctx, src, src, compare.Options{Descriptions: true})
	require.NoError(t, err)
	for _, it := range r.Items {
		assert.Equal(t, compare.Same, it.Status, it.Kind, it.Name)
	}
}

// TestComparePositions: the order of columns matters unless ignored.
func TestComparePositions(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	srv := fbtest.Servers(t)[0]
	a := fbtest.Open(ctx, t, srv, "UTF8")
	fbtest.Exec(ctx, t, a, "create table t (a int, b int)")
	b := fbtest.Open(ctx, t, srv, "UTF8")
	fbtest.Exec(ctx, t, b, "create table t (b int, a int)")
	src, dst := load(ctx, t, a), load(ctx, t, b)

	r, err := compare.Run(ctx, src, dst, compare.Options{})
	require.NoError(t, err)
	require.Len(t, r.Items, 1)
	assert.Equal(t, compare.Differs, r.Items[0].Status)
	assert.Equal(t, []string{"порядок столбцов"}, r.Items[0].Details)

	r, err = compare.Run(ctx, src, dst, compare.Options{IgnorePositions: true})
	require.NoError(t, err)
	assert.Equal(t, compare.Same, r.Items[0].Status)
}

// TestScript: the script applied to the target leaves nothing to sync.
func TestScript(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	srv := fbtest.Servers(t)[0]
	src := schemaOf(ctx, t, srv, "source.sql")
	dst, conn := dbOf(ctx, t, srv, "target.sql")
	kinds := []meta.Kind{meta.KindDomain, meta.KindTable, meta.KindIndex}

	sc := compare.BuildScript(src, dst, compare.Options{Kinds: kinds}, conn.Info().Version.Major)
	assert.Empty(t, sc.Blocked)
	var dangers []string
	for _, st := range sc.Statements {
		if st.Danger != "" {
			dangers = append(dangers, st.SQL)
		}
	}
	assert.ElementsMatch(t, []string{"ALTER TABLE CLIENT DROP OLD_CODE", "DROP TABLE ONLY_DST"}, dangers)
	text := sc.Text()
	assert.Contains(t, text, "-- ОПАСНО: ")
	assert.Less(t, strings.Index(text, "DROP TABLE ONLY_DST"), strings.Index(text, "DROP DOMAIN D_OLD"), "the domain goes after its table")
	assert.Less(t, strings.Index(text, "CREATE TABLE ONLY_SRC"), strings.Index(text, "ADD FOREIGN KEY (CLIENT_ID)"))

	apply(ctx, t, conn, text)

	after := load(ctx, t, conn)
	r, err := compare.Run(ctx, src, after, compare.Options{Kinds: kinds})
	require.NoError(t, err)
	for _, it := range r.Items {
		assert.Equal(t, compare.Same, it.Status, "%s %s\nsource:\n%s\ntarget:\n%s", it.Kind, it.Name, it.Source, it.Target)
	}
	again := compare.BuildScript(src, after, compare.Options{Kinds: kinds}, conn.Info().Version.Major)
	assert.Empty(t, again.Statements, "nothing left to do")
}

// apply runs a sync script on the target.
func apply(ctx context.Context, t *testing.T, conn *fb.Conn, text string) {
	t.Helper()
	var stmts []string
	for _, it := range script.Parse(text) {
		if it.Kind == script.Exec {
			stmts = append(stmts, it.SQL)
		}
	}
	fbtest.Exec(ctx, t, conn, stmts...)
}

// TestScriptCode: views, routines, packages, triggers, sequences,
// exceptions and roles, ordered so that the target applies the script
// with every kind of dependency between them in the way.
func TestScriptCode(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	srv := fbtest.Servers(t)[0]
	src := schemaOf(ctx, t, srv, "code_source.sql")
	dst, conn := dbOf(ctx, t, srv, "code_target.sql")
	o := compare.Options{Descriptions: true}

	sc := compare.BuildScript(src, dst, o, conn.Info().Version.Major)
	assert.Empty(t, sc.Blocked)
	text := sc.Text()
	t.Log(text)
	assert.NotContains(t, text, "SEQ_START", "START WITH is not compared")
	assert.Contains(t, text, "CREATE SEQUENCE SEQ_NEW START WITH 1 INCREMENT BY 1")
	apply(ctx, t, conn, text)

	after := load(ctx, t, conn)
	r, err := compare.Run(ctx, src, after, o)
	require.NoError(t, err)
	for _, it := range r.Items {
		assert.Equal(t, compare.Same, it.Status, "%s %s\nsource:\n%s\ntarget:\n%s", it.Kind, it.Name, it.Source, it.Target)
	}
	again := compare.BuildScript(src, after, o, conn.Info().Version.Major)
	assert.Empty(t, again.Statements, "nothing left to do")
}

// TestScriptDomainKeys: the type of a domain changes under primary, unique
// and foreign keys, with data in the tables.
func TestScriptDomainKeys(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	srv := fbtest.Servers(t)[0]
	src := schemaOf(ctx, t, srv, "domains_source.sql")
	dst, conn := dbOf(ctx, t, srv, "domains_target.sql")
	major := conn.Info().Version.Major

	// Without the tables their keys stay, and so do the types.
	alone := compare.BuildScript(src, dst, compare.Options{Kinds: []meta.Kind{meta.KindDomain}}, major)
	assert.Empty(t, alone.Statements)
	assert.Len(t, alone.Blocked, 3)

	o := compare.Options{}
	sc := compare.BuildScript(src, dst, o, major)
	require.Len(t, sc.Blocked, 1)
	assert.Contains(t, sc.Blocked[0], "D_LESS", "the server does not narrow an integer")
	text := sc.Text()
	t.Log(text)
	assert.NotContains(t, text, "ALTER TABLE LESS", "its key stays: the domain does not change")
	apply(ctx, t, conn, text)

	after := load(ctx, t, conn)
	r, err := compare.Run(ctx, src, after, o)
	require.NoError(t, err)
	for _, it := range r.Items {
		want := compare.Same
		if it.Name == "D_LESS" {
			want = compare.Differs
		}
		assert.Equal(t, want, it.Status, "%s %s\nsource:\n%s\ntarget:\n%s", it.Kind, it.Name, it.Source, it.Target)
	}
	assert.Empty(t, compare.BuildScript(src, after, o, major).Statements, "nothing left to do")
}

// TestScriptSafeTypes: type changes that may lose data are left out on
// demand, the rest of the script still applies.
func TestScriptSafeTypes(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	srv := fbtest.Servers(t)[0]
	a := fbtest.Open(ctx, t, srv, "UTF8")
	fbtest.Exec(ctx, t, a, "create domain d_sum as numeric(10,1)", "create domain d_name as varchar(20)",
		"create table t (a d_sum, b numeric(10,1), c numeric(10,1), d d_name)")
	conn := fbtest.Open(ctx, t, srv, "UTF8")
	fbtest.Exec(ctx, t, conn, "create domain d_sum as numeric(10,2)", "create domain d_name as varchar(10)",
		"create domain d_old as numeric(10,2)", "create table t (a d_sum, b numeric(10,2), c d_old, d d_name)")
	src, dst := load(ctx, t, a), load(ctx, t, conn)
	major := conn.Info().Version.Major

	all := compare.BuildScript(src, dst, compare.Options{}, major)
	assert.Empty(t, all.Blocked)
	assert.Contains(t, all.Text(), "ALTER DOMAIN D_SUM TYPE NUMERIC(10,1)")

	o := compare.Options{SafeTypes: true}
	sc := compare.BuildScript(src, dst, o, major)
	blocked := strings.Join(sc.Blocked, "\n")
	for _, what := range []string{"домен D_SUM: ", "столбец T.B: ", "столбец T.C: ", "домен D_OLD не удаляется"} {
		assert.Contains(t, blocked, what)
	}
	assert.Len(t, sc.Blocked, 4)
	require.Len(t, sc.Statements, 1)
	assert.Equal(t, "ALTER DOMAIN D_NAME TYPE VARCHAR(20)", sc.Statements[0].SQL)
	apply(ctx, t, conn, sc.Text())
	assert.Empty(t, compare.BuildScript(src, load(ctx, t, conn), o, major).Statements, "nothing left to do")
}

// TestScriptSecurity: databases that differ only in SQL SECURITY are not the
// same, and the script makes them so.
func TestScriptSecurity(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	srv := fbtest.Servers(t)[0]
	if srv.Major < 4 {
		t.Skip("SQL SECURITY is of Firebird 4 and later")
	}
	src := schemaOf(ctx, t, srv, "security_source.sql")
	dst, conn := dbOf(ctx, t, srv, "security_target.sql")

	r, err := compare.Run(ctx, src, dst, compare.Options{})
	require.NoError(t, err)
	assert.Equal(t, map[string]compare.Status{
		"table T": compare.Differs, "table SAME_T": compare.Same, "procedure P": compare.Differs,
		"function F": compare.Differs, "package K": compare.Differs, "trigger TR": compare.Differs,
	}, statuses(r))

	sc := compare.BuildScript(src, dst, compare.Options{}, conn.Info().Version.Major)
	assert.Empty(t, sc.Blocked)
	apply(ctx, t, conn, sc.Text())
	after := load(ctx, t, conn)
	r, err = compare.Run(ctx, src, after, compare.Options{})
	require.NoError(t, err)
	for _, it := range r.Items {
		assert.Equal(t, compare.Same, it.Status, "%s %s\nsource:\n%s\ntarget:\n%s", it.Kind, it.Name, it.Source, it.Target)
	}
	assert.Empty(t, compare.BuildScript(src, after, compare.Options{}, conn.Info().Version.Major).Statements, "nothing left to do")
}
