//go:build integration

package api

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/fb/fbtest"
	"github.com/demen1n/ember-studio/internal/monitor"
)

// The program connects in WIN1251, the other client in UTF8: its texts may
// hold characters that WIN1251 lacks.
func TestMonitor(t *testing.T) {
	t.Parallel()
	srv := fbtest.Servers(t)[0]
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	p := fbtest.CreateDB(ctx, t, srv, "UTF8")
	app := newTestApp(t)
	saved, err := app.SaveProfile(ProfileInput{
		Profile: Profile{
			Name: "stand", Host: p.Host, Port: p.Port, Database: p.Database, User: p.User, Charset: "WIN1251",
		},
		Password: p.Password,
	})
	require.NoError(t, err)
	conn, err := app.Connect(saved.ID, "")
	require.NoError(t, err)
	t.Cleanup(func() { _ = app.Disconnect(conn.ID) })

	other, err := fb.Open(ctx, p)
	require.NoError(t, err)
	t.Cleanup(func() { _ = other.Close() })
	att, err := other.Attach(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = att.Close() })
	tx, err := att.BeginTx(ctx)
	require.NoError(t, err)
	var otherID int64
	require.NoError(t, tx.QueryRowContext(ctx, "select current_connection from rdb$database").Scan(&otherID))

	// A statement that runs until it is stopped.
	const long = `execute block as declare i bigint = 0; begin
  /* ☕ чай */ while (i >= 0) do i = mod(i + 1, 1000); end`
	tail := strings.Repeat(" ", 3000) + "/* tail */"
	failed := make(chan error, 1)
	go func() {
		_, err := tx.ExecContext(ctx, long+tail)
		failed <- err
	}()

	var running monitor.Statement
	var snap monitor.Snapshot
	require.Eventually(t, func() bool {
		snap, err = app.Monitor(conn.ID)
		if err != nil {
			return false
		}
		for _, s := range snap.Statements {
			if s.AttachmentID == otherID && s.State == monitor.StateActive {
				running = s
				return true
			}
		}
		return false
	}, 20*time.Second, 100*time.Millisecond, "%v", err)

	assert.True(t, strings.HasPrefix(running.SQL, "execute block"), running.SQL)
	assert.Contains(t, running.SQL, "☕ чай")
	assert.NotContains(t, running.SQL, "tail")
	assert.NotEmpty(t, running.Since)
	assert.NotZero(t, running.TransactionID)
	text, err := app.MonitorStatement(conn.ID, running.ID)
	require.NoError(t, err)
	assert.Contains(t, text.SQL, "☕ чай")
	assert.Contains(t, text.SQL, "/* tail */")

	assert.NotZero(t, snap.Database.PageSize)
	assert.Greater(t, snap.Database.NextTransaction, snap.Database.OldestTransaction)
	_, err = time.Parse(time.DateTime, snap.Taken)
	require.NoError(t, err)
	byID := map[int64]monitor.Attachment{}
	own := 0
	for _, a := range snap.Attachments {
		byID[a.ID] = a
		if a.Own {
			own++
		}
	}
	assert.Positive(t, own)
	assert.Equal(t, "SYSDBA", byID[otherID].User)
	assert.Equal(t, "UTF8", byID[otherID].Charset)
	assert.NotEmpty(t, byID[otherID].Address)
	found := false
	for _, x := range snap.Transactions {
		if x.ID == running.TransactionID {
			found = true
			assert.Equal(t, otherID, x.AttachmentID)
			assert.Contains(t, x.Isolation, "READ COMMITTED")
		}
	}
	assert.True(t, found)

	// Cancelling leaves the connection alive.
	require.NoError(t, app.CancelStatement(conn.ID, running.ID))
	select {
	case err := <-failed:
		require.Error(t, err)
	case <-ctx.Done():
		t.Fatal("the statement was not cancelled")
	}
	var one int
	require.NoError(t, tx.QueryRowContext(ctx, "select 1 from rdb$database").Scan(&one))

	t.Logf("own: %d, other is own: %v", own, byID[otherID].Own)
	if byID[otherID].Own {
		// The test is one process, so the other client counts as the program.
		require.ErrorIs(t, app.DisconnectAttachment(conn.ID, otherID), monitor.ErrOwn)
	}
	require.NoError(t, app.stopOther(conn.ID, otherID, monitor.Disconnect))
	require.Error(t, tx.QueryRowContext(ctx, "select 1 from rdb$database").Scan(&one))
	require.ErrorIs(t, app.stopOther(conn.ID, otherID, monitor.Disconnect), monitor.ErrGone)
}
