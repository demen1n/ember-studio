package fb_test

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"syscall"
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
		{name: "cannot connect", err: &net.OpError{Op: "dial", Err: errors.New("refused")}},
		{name: "ended by the server", err: &firebirdsql.FbError{GDSCodes: []int{335544856, 335545131}}, want: true},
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

func TestLostKind(t *testing.T) {
	t.Parallel()

	reset := &net.OpError{Op: "read", Addr: &net.TCPAddr{Port: 3050}, Err: os.NewSyscallError("read", syscall.Errno(54))}
	for _, tt := range []struct {
		want string
		err  error
	}{
		{"gds 335544856", fmt.Errorf("ping: %w: %w", &firebirdsql.FbError{GDSCodes: []int{335544856}}, driver.ErrBadConn)},
		{"read errno 54", fmt.Errorf("ping: %w: %w", reset, driver.ErrBadConn)},
		{"closed by the other side", fmt.Errorf("ping: %w", io.EOF)},
		{"no answer", fmt.Errorf("%w: %w", context.DeadlineExceeded, driver.ErrBadConn)},
		{"bad connection", driver.ErrBadConn},
	} {
		assert.Equal(t, tt.want, fb.LostKind(tt.err))
	}
}
