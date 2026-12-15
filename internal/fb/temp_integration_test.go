//go:build integration

package fb_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
)

func TestCreateTemp(t *testing.T) {
	t.Parallel()
	for _, srv := range fbtest.Servers(t) {
		t.Run(srv.Name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			p := fbtest.CreateDB(ctx, t, srv, "WIN1251")
			p.ReadOnly = true // of the profile, not of the temporary database
			conn, err := fb.Open(ctx, p)
			require.NoError(t, err)
			defer conn.Close() //nolint:errcheck // the end of the test

			tmp, err := conn.CreateTemp(ctx, "")
			require.NoError(t, err)
			assert.Equal(t, "WIN1251", tmp.Info().Charset)
			fbtest.Exec(ctx, t, tmp, "create table t (a int)",
				"create exception e 'no'",
				"create trigger no_entry on connect as begin exception e; end")

			// Dropped in spite of the trigger and of a canceled context.
			cancel()
			require.NoError(t, tmp.Drop(ctx))

			ctx, cancel = context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			utf, err := conn.CreateTemp(ctx, "UTF8")
			require.NoError(t, err)
			assert.Equal(t, "UTF8", utf.Info().Charset)
			require.NoError(t, utf.Drop(ctx))
		})
	}
}
