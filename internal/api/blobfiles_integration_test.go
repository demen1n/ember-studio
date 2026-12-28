//go:build integration

package api

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestBlobFiles puts files into binary BLOBs and gets them back.
func TestBlobFiles(t *testing.T) {
	t.Parallel()
	everywhere(t, "WIN1251", func(t *testing.T, app testApp, conn Connection) {
		// Set once: a reload of metadata after a commit reads app.ui in the background.
		ui := &recordUI{}
		app.ui = ui
		execCommit(t, app, conn.ID, "create table pics (id integer not null primary key, pic blob, note varchar(10))")
		execCommit(t, app, conn.ID, "insert into pics (id) values (1)")
		src, err := app.TableData(conn.ID, "PICS", "", nil, []SortKey{{Column: "ID"}})
		require.NoError(t, err)
		assert.False(t, src.Columns[1].Editable)
		assert.True(t, src.Columns[1].Binary)

		pick := func(data []byte) string {
			ui.path = filepath.Join(t.TempDir(), "pic")
			require.NoError(t, os.WriteFile(ui.path, data, 0o600))
			f, err := app.PickBlobFile(conn.ID)
			require.NoError(t, err)
			assert.Equal(t, "pic", f.Name)
			assert.EqualValues(t, len(data), f.Size)
			return f.Token
		}
		png := append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{0, 0xFF, 'a'}, 50_000)...)
		big, empty := pick(png), pick(nil)
		res, err := app.SaveRows(conn.ID, "data", "PICS", []RowEdit{
			{
				Op: "update", Key: []ColumnValue{{"ID", ptr("1")}}, Values: []ColumnValue{{"NOTE", ptr("чай")}},
				Files: []FileValue{{Column: "PIC", Token: big}},
			},
			{Op: "insert", Values: []ColumnValue{{"ID", ptr("2")}}, Files: []FileValue{{Column: "PIC", Token: empty}}},
		}, true)
		require.NoError(t, err)
		require.Nil(t, res.Error)

		rows := selectAll(t, app, conn.ID, "data", "select octet_length(pic), note from pics order by id")
		assert.Equal(t, [][]any{{int64(len(png)), "чай"}, {int64(0), nil}}, rows)
		selectAll(t, app, conn.ID, "data", src.SQL)
		url, err := app.BlobImage(conn.ID, "data", 0, 1)
		require.NoError(t, err)
		assert.True(t, strings.HasPrefix(url, "data:image/png;base64,"))
		ui.path = filepath.Join(t.TempDir(), "out")
		_, err = app.SaveBlob(conn.ID, "data", 0, 1)
		require.NoError(t, err)
		got, err := os.ReadFile(ui.path)
		require.NoError(t, err)
		assert.Equal(t, png, got)

		res, err = app.SaveRows(conn.ID, "data", "PICS", []RowEdit{
			{Op: "update", Key: []ColumnValue{{"ID", ptr("1")}}, Files: []FileValue{{Column: "PIC", Token: "f99"}}},
		}, true)
		require.NoError(t, err)
		require.NotNil(t, res.Error)
	})
}
