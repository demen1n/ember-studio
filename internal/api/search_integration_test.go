//go:build integration

package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/search"
)

func TestSearchMetadata(t *testing.T) {
	t.Parallel()
	app, conn := connectStand(t)
	execCommit(t, app, conn.ID, `CREATE EXCEPTION E_LIMIT 'limit reached'`)
	execCommit(t, app, conn.ID, `CREATE PROCEDURE P_LIMIT AS
BEGIN
  -- the limit
  EXCEPTION E_LIMIT;
END`)

	got, err := app.SearchMetadata("s1", []string{conn.ID}, search.Options{Text: "limit", WholeWords: true, SkipComments: true})
	require.NoError(t, err)
	names := make([]string, 0, len(got))
	for _, r := range got {
		assert.Equal(t, conn.ID, r.ConnID)
		names = append(names, r.Kind+" "+r.Name+" "+r.Part)
	}
	assert.Equal(t, []string{"exception E_LIMIT message"}, names,
		"E_LIMIT is not the word limit, the comment is skipped")

	got, err = app.SearchMetadata("s2", []string{conn.ID}, search.Options{Text: "E_LIMIT"})
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "procedure", got[0].Kind)
	assert.Equal(t, 4, got[0].Lines, "the source is trimmed: BEGIN is line 1")
	assert.Equal(t, []search.Hit{{Line: 3, Column: 13, Length: 7, Text: "  EXCEPTION E_LIMIT;"}}, got[0].Hits)

	_, err = app.SearchMetadata("s3", []string{conn.ID}, search.Options{Text: "(", Regex: true})
	require.Error(t, err)
}
