package query

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAbort(t *testing.T) {
	t.Parallel()
	d := NewDoc(t.Context(), nil)

	// A call that does not end on a cancel.
	canceled := false
	d.mu.Lock()
	unregister := d.running(func() { canceled = true })
	require.ErrorIs(t, d.Abort(50*time.Millisecond), ErrBusy)
	assert.True(t, canceled)
	unregister()
	d.mu.Unlock()

	// One that ends meanwhile.
	d.mu.Lock()
	time.AfterFunc(50*time.Millisecond, d.mu.Unlock)
	require.NoError(t, d.Abort(10*time.Second))
}
