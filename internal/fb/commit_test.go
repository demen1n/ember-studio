package fb_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"testing"

	"github.com/nakagami/firebirdsql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/fb"
)

type committer struct{ err error }

func (c committer) Commit() error { return c.err }

func TestCommit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		err     error
		unknown bool
	}{
		{"committed", nil, false},
		{"no answer", &net.OpError{Op: "read", Err: errors.New("reset")}, true},
		{"closed", io.EOF, true},
		{"given up waiting", fmt.Errorf("%w: %w", context.Canceled, driver.ErrBadConn), true},
		{"not sent", &net.OpError{Op: "write", Err: errors.New("broken pipe")}, false},
		{"canceled before", context.Canceled, false},
		{"already over", sql.ErrTxDone, false},
		{"refused", &firebirdsql.FbError{GDSCodes: []int{335544856}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := fb.Commit(committer{tt.err})
			var unknown *fb.CommitUnknownError
			assert.Equal(t, tt.unknown, errors.As(err, &unknown))
			require.ErrorIs(t, err, tt.err)
		})
	}
}
