//go:build integration

package compare_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/compare"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/meta"
)

// TestScriptGrants: privileges follow the source, also around objects that
// the script drops, creates and re-creates.
func TestScriptGrants(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	srv := fbtest.Servers(t)[0]
	if srv.Major < 4 {
		t.Skip("the fixtures use default roles and system privileges")
	}
	src := schemaOf(ctx, t, srv, "grants_source.sql")
	dst, conn := dbOf(ctx, t, srv, "grants_target.sql")
	o := compare.Options{}
	major := conn.Info().Version.Major

	r, err := compare.Run(ctx, src, dst, o)
	require.NoError(t, err)
	got := statuses(r)
	assert.Equal(t, compare.OnlyTarget, got["grant USER CID"])
	assert.Equal(t, compare.OnlySource, got["grant ROLE R_NEW"])
	assert.Equal(t, compare.Differs, got["grant USER ANN"])
	assert.Equal(t, compare.Same, got["grant PROCEDURE P"])
	assert.NotContains(t, got, "grant USER SYSDBA", "the owner's own privileges are left out")

	sc := compare.BuildScript(src, dst, o, major)
	assert.Empty(t, sc.Blocked)
	text := sc.Text()
	t.Log(text)
	assert.Contains(t, text, "GRANT INSERT, UPDATE (ADDED, NOTE) ON DOC TO ROLE R_WRITE", "SELECT is there already")
	assert.Contains(t, text, "GRANT SELECT ON LOG TO USER BEN", "lost with the grant option of ANN")
	assert.NotContains(t, text, "ON GONE", "goes with its table")
	apply(ctx, t, conn, text)

	after := load(ctx, t, conn)
	r, err = compare.Run(ctx, src, after, o)
	require.NoError(t, err)
	for _, it := range r.Items {
		assert.Equal(t, compare.Same, it.Status, "%s %s\nsource:\n%s\ntarget:\n%s", it.Kind, it.Name, it.Source, it.Target)
	}
	assert.Empty(t, compare.BuildScript(src, after, o, major).Statements, "nothing left to do")
}

// TestScriptGrantsAlone: without the other kinds the script grants only on
// what the target has.
func TestScriptGrantsAlone(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	srv := fbtest.Servers(t)[0]
	if srv.Major < 4 {
		t.Skip("the fixtures use default roles and system privileges")
	}
	src := schemaOf(ctx, t, srv, "grants_source.sql")
	dst, conn := dbOf(ctx, t, srv, "grants_target.sql")
	o := compare.Options{Kinds: []meta.Kind{compare.KindGrant}}
	major := conn.Info().Version.Major

	sc := compare.BuildScript(src, dst, o, major)
	const missing = ": объекта нет в цели, и скрипт его не создаёт"
	assert.ElementsMatch(t, []string{
		"GRANT SELECT ON DOC TO ROLE R_NEW" + missing,
		"GRANT SELECT ON FRESH TO PUBLIC" + missing,
		"GRANT UPDATE (ADDED) ON DOC TO ROLE R_WRITE" + missing,
	}, sc.Blocked)
	apply(ctx, t, conn, sc.Text())

	again := compare.BuildScript(src, load(ctx, t, conn), o, major)
	assert.Empty(t, again.Statements, "nothing left to do")
	assert.Equal(t, sc.Blocked, again.Blocked)
}
