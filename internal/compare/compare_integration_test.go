//go:build integration

package compare_test

import (
	"context"
	"os"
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
	return load(ctx, t, conn)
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
		"domain D_CODE":       compare.OnlySource,
		"domain D_NAME":       compare.Same,
		"domain D_OLD":        compare.OnlyTarget,
		"table CLIENT":        compare.Differs,
		"table DOC":           compare.Same,
		"index IX_DOC_SUM":    compare.OnlySource,
		"view V_CLIENT":       compare.Same,
		"procedure P_CHANGED": compare.Differs,
		"procedure P_SAME":    compare.Same,
		"trigger DOC_BI":      compare.Same,
		"generator SEQ_DOC":   compare.Same,
		"exception E_BAD":     compare.Same,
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
	assert.Len(t, r.Items, 2, "only the kinds asked for")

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
