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
)

// TestScriptUDF: legacy UDFs are declared, repointed and dropped; those
// that would have to be dropped first are named and left alone.
func TestScriptUDF(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	srv := fbtest.Servers(t)[0]
	src := schemaOf(ctx, t, srv, "udf_source.sql")
	dst, conn := dbOf(ctx, t, srv, "udf_target.sql")
	o := compare.Options{Descriptions: true}

	sc := compare.BuildScript(src, dst, o, conn.Info().Version.Major)
	require.Len(t, sc.Blocked, 2)
	assert.Contains(t, sc.Blocked[0], "F_BOTH")
	assert.Contains(t, sc.Blocked[1], "U_ARGS")
	assert.Len(t, sc.Warnings, 2, "U_MOVED and U_NEW need their library")
	assert.Contains(t, sc.Text(), "ALTER EXTERNAL FUNCTION U_MOVED ENTRY_POINT 'moved2' MODULE_NAME 'ember_new'")
	apply(ctx, t, conn, sc.Text())

	after := load(ctx, t, conn)
	r, err := compare.Run(ctx, src, after, o)
	require.NoError(t, err)
	for _, it := range r.Items {
		want := compare.Same
		if it.Name == "F_BOTH" || it.Name == "U_ARGS" {
			want = compare.Differs
		}
		assert.Equal(t, want, it.Status, "%s %s\nsource:\n%s\ntarget:\n%s", it.Kind, it.Name, it.Source, it.Target)
	}
	f, ok := after.Function("F_BOTH")
	require.True(t, ok)
	assert.Contains(t, f.Source, "A * 42", "the body of the target is kept")
}
