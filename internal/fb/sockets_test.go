package fb

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSockets(t *testing.T) {
	t.Parallel()
	addr := silentServer(t).Addr()

	t.Run("wait ends with the last close", func(t *testing.T) {
		t.Parallel()
		s := newSockets()
		conn, err := s.dial(t.Context(), "tcp", addr)
		require.NoError(t, err)
		time.AfterFunc(20*time.Millisecond, func() { _ = conn.Close() })
		assert.Zero(t, s.wait())
	})
	t.Run("drop ends a read and refuses new ones", func(t *testing.T) {
		t.Parallel()
		s := newSockets()
		conn, err := s.dial(t.Context(), "tcp", addr)
		require.NoError(t, err)
		time.AfterFunc(20*time.Millisecond, s.drop)
		_, err = conn.Read(make([]byte, 1)) // the server is silent
		require.Error(t, err)
		assert.Equal(t, 1, s.wait())
		_ = conn.Close() // the driver closes it too
		_, err = s.dial(t.Context(), "tcp", addr)
		require.ErrorIs(t, err, errShutdown)
	})
}

// TestShutdownUnused: a pool that never connected has nothing to wait for.
func TestShutdownUnused(t *testing.T) {
	t.Parallel()
	db, socks, err := openDB(silentServer(t))
	require.NoError(t, err)
	c := &Conn{db: db, socks: socks}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	dropped, err := c.Shutdown(ctx)
	require.NoError(t, err)
	assert.Zero(t, dropped)
}
