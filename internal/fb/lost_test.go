package fb_test

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"testing"

	"github.com/nakagami/firebirdsql"
	"github.com/stretchr/testify/assert"

	"github.com/demen1n/ember-studio/internal/fb"
)

func TestConnLost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "none"},
		{name: "bad connection", err: fmt.Errorf("counters: %w", driver.ErrBadConn), want: true},
		{name: "closed by the server", err: fmt.Errorf("begin: %w", io.EOF), want: true},
		{name: "reset", err: &net.OpError{Op: "read", Err: errors.New("reset")}, want: true},
		{name: "server error", err: &firebirdsql.FbError{Message: "token unknown"}},
		{name: "canceled", err: context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, fb.ConnLost(tt.err))
		})
	}
}
