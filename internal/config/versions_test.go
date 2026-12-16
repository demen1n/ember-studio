package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersions(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "versions")
	s := NewVersions(dir)

	list, err := s.List("ab", "procedure", "TEA")
	require.NoError(t, err)
	assert.Empty(t, list)

	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	v := func(name, sql string) Version {
		return Version{Time: at, User: "ANN", Kind: "procedure", Name: name, SQL: sql}
	}
	require.NoError(t, s.Add("ab", v("TEA", "one\nчай"), v("CUP", "x")))

	// A torn line is skipped and the IDs after it stay.
	path := filepath.Join(dir, "ab.jsonl")
	data, err := os.ReadFile(path) //nolint:gosec // test temp dir
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, append(data, "{\"time\n"...), 0o600)) //nolint:gosec // test temp dir
	require.NoError(t, s.Add("ab", v("TEA", "two")))

	list, err = NewVersions(dir).List("ab", "procedure", "TEA")
	require.NoError(t, err)
	require.Len(t, list, 2)
	assert.Equal(t, []int{1, 4}, []int{list[0].ID, list[1].ID})
	assert.Equal(t, "one\nчай", list[0].SQL)

	got, err := s.Get("ab", 4)
	require.NoError(t, err)
	assert.Equal(t, "two", got.SQL)
	_, err = s.Get("ab", 3)
	require.ErrorIs(t, err, ErrNoVersion)
	require.ErrorIs(t, s.Add("../x", v("TEA", "")), ErrBadProfileID)
}
