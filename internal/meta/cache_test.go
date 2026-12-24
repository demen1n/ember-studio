package meta

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/diag"
)

// fakeCache returns a cache whose loads wait for release and count calls.
func fakeCache(release <-chan struct{}, calls *atomic.Int32) *Cache {
	c := &Cache{}
	c.read = func(context.Context) (*Schema, error) {
		calls.Add(1)
		<-release
		return &Schema{Charset: "UTF8"}, nil
	}
	return c
}

func TestCacheSharesFirstLoad(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	var calls atomic.Int32
	c := fakeCache(release, &calls)

	var wg sync.WaitGroup
	got := make([]*Schema, 10)
	for i := range got {
		wg.Go(func() {
			s, err := c.Schema(t.Context())
			assert.NoError(t, err)
			got[i] = s
		})
	}
	time.Sleep(50 * time.Millisecond) // let every caller find the load in progress
	close(release)
	wg.Wait()

	assert.Equal(t, int32(1), calls.Load())
	for _, s := range got {
		assert.Same(t, got[0], s)
	}

	_, err := c.Schema(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int32(1), calls.Load(), "the cached schema needs no load")
}

func TestCacheCallerGivesUp(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	var calls atomic.Int32
	c := fakeCache(release, &calls)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := c.Schema(ctx)
	require.ErrorIs(t, err, context.Canceled)

	// The load goes on for the next caller.
	close(release)
	s, err := c.Schema(t.Context())
	require.NoError(t, err)
	assert.NotNil(t, s)
	assert.Equal(t, int32(1), calls.Load())
}

func TestCacheReloadAfterError(t *testing.T) {
	t.Parallel()

	fail := true
	c := &Cache{}
	c.read = func(context.Context) (*Schema, error) {
		if fail {
			return nil, errors.New("network down")
		}
		return &Schema{}, nil
	}

	_, err := c.Schema(t.Context())
	require.Error(t, err)

	fail = false
	_, err = c.Schema(t.Context())
	require.NoError(t, err, "a failed load is not cached")
}

func TestCacheLoadPanics(t *testing.T) {
	t.Parallel()

	c := &Cache{read: func(context.Context) (*Schema, error) { panic("boom") }}
	_, err := c.Schema(t.Context())
	var pe *diag.PanicError
	require.ErrorAs(t, err, &pe, "the callers get an error instead of waiting")

	c.read = func(context.Context) (*Schema, error) { return &Schema{}, nil }
	_, err = c.Schema(t.Context())
	require.NoError(t, err, "the next call loads again")
}

func TestCacheCurrentDoesNotWait(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	var calls atomic.Int32
	c := fakeCache(release, &calls)
	assert.Nil(t, c.Current(t.Context()))
	assert.Nil(t, c.Current(t.Context()))
	close(release)
	s, err := c.Schema(t.Context())
	require.NoError(t, err)
	assert.Same(t, s, c.Current(t.Context()))
	assert.Equal(t, int32(1), calls.Load(), "Current starts one load")
}

func TestCacheSchemaWaitsForReload(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		err   error
		fresh bool
	}{
		{"the reload gives the new schema", nil, true},
		{"a failed reload leaves the old one", errors.New("lost"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			old, fresh := &Schema{}, &Schema{}
			release := make(chan struct{})
			c := &Cache{schema: old, read: func(context.Context) (*Schema, error) {
				<-release
				return fresh, tt.err
			}}
			wait := c.StartReload(t.Context())
			assert.Same(t, old, c.Current(t.Context()), "completion goes on with the old schema")

			got := make(chan *Schema)
			go func() {
				s, err := c.Schema(t.Context())
				assert.NoError(t, err)
				got <- s
			}()
			select {
			case <-got:
				t.Error("Schema did not wait for the reload")
			case <-time.After(50 * time.Millisecond):
			}
			close(release)
			want := old
			if tt.fresh {
				want = fresh
			}
			assert.Same(t, want, <-got)
			_, err := wait(t.Context())
			assert.Equal(t, tt.err, err)
		})
	}
}

func TestCacheCloseStopsLoads(t *testing.T) {
	t.Parallel()

	c := NewCache(nil, nil)
	c.read = func(ctx context.Context) (*Schema, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	wait := c.StartReload(t.Context())
	c.Close()
	_, err := wait(t.Context())
	require.ErrorIs(t, err, context.Canceled)
	_, err = c.Schema(t.Context())
	require.ErrorIs(t, err, context.Canceled, "no new load after Close")
	assert.Nil(t, c.Current(t.Context()))
}

func TestCacheStale(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"reloaded", nil, false},
		{"lost", fmt.Errorf("load: %w", driver.ErrBadConn), true},
		{"unreachable", &net.OpError{Op: "dial", Err: errors.New("refused")}, true},
		{"gave up", context.DeadlineExceeded, false},
		{"another error", errors.New("no permission"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var fail error
			c := &Cache{read: func(context.Context) (*Schema, error) { return &Schema{}, fail }}
			_, err := c.Schema(t.Context())
			require.NoError(t, err)
			fail = tt.err
			_, err = c.Reload(t.Context())
			require.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.want, c.Stale())

			fail = nil
			_, err = c.Reload(t.Context())
			require.NoError(t, err)
			assert.False(t, c.Stale())
		})
	}
}
