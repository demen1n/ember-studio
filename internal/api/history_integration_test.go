//go:build integration

package api

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/history"
	"github.com/demen1n/ember-studio/internal/script"
)

func TestObjectHistory(t *testing.T) {
	t.Parallel()
	app, conn := connectCharset(t, "WIN1251")

	// Without the table of IBExpert there is no history, and no error.
	execCommit(t, app, conn.ID, "create procedure plain as begin end")
	_, err := app.RefreshMetadata(conn.ID)
	require.NoError(t, err)
	h, err := app.ObjectHistory(conn.ID, "procedure", "PLAIN")
	require.NoError(t, err)
	assert.False(t, h.Available)
	assert.Empty(t, h.Versions)

	for _, it := range script.Parse(readFile(t, "../../testdata/history/ibexpert.sql")) {
		if it.Kind == script.Exec {
			execCommit(t, app, conn.ID, it.SQL)
		}
	}
	_, err = app.RefreshMetadata(conn.ID)
	require.NoError(t, err)

	// The newest first, versions of other objects left out.
	h, err = app.ObjectHistory(conn.ID, "procedure", "TEA")
	require.NoError(t, err)
	assert.True(t, h.Available)
	require.Len(t, h.Versions, 2)
	v := h.Versions[0]
	assert.Greater(t, v.ID, h.Versions[1].ID)
	assert.Equal(t, "SYSDBA", v.User)
	assert.NotEmpty(t, v.Address)
	assert.EqualValues(t, 16, v.Size)
	_, err = time.Parse("2006-01-02 15:04:05", v.Time)
	require.NoError(t, err)
	require.Len(t, h.Current, 1)
	assert.Contains(t, h.Current[0], "/* 3 */")

	// The text is binary for the server: both encodings are read.
	text, err := app.VersionText(conn.ID, v.ID)
	require.NoError(t, err)
	assert.Equal(t, history.Text{SQL: "version 2 чай", Charset: "UTF8"}, text)
	text, err = app.VersionText(conn.ID, h.Versions[1].ID)
	require.NoError(t, err)
	assert.Equal(t, history.Text{SQL: "version 1 чай", Charset: "WIN1251"}, text)

	// A package keeps its header and body apart.
	h, err = app.ObjectHistory(conn.ID, "package", "KITCHEN")
	require.NoError(t, err)
	require.Len(t, h.Versions, 2)
	assert.Equal(t, 1, h.Versions[0].Part)
	assert.Equal(t, 0, h.Versions[1].Part)
	require.Len(t, h.Current, 2)
	assert.Contains(t, h.Current[1], "PACKAGE BODY")

	// The current source of a trigger has its header; an empty body is read.
	h, err = app.ObjectHistory(conn.ID, "trigger", "CUPS_BI")
	require.NoError(t, err)
	require.Len(t, h.Versions, 1)
	assert.Contains(t, h.Current[0], "FOR CUPS\nACTIVE BEFORE INSERT POSITION 7\nAS BEGIN /* now */")
	text, err = app.VersionText(conn.ID, h.Versions[0].ID)
	require.NoError(t, err)
	assert.Equal(t, history.Text{}, text)

	_, err = app.VersionText(conn.ID, 1000)
	require.ErrorIs(t, err, history.ErrNotFound)
}
