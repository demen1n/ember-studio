package query

import (
	"context"
	"errors"

	"github.com/demen1n/ember-studio/internal/fb"
)

// isBadConn reports errors after which the driver drops the connection,
// and the transaction with it.
func isBadConn(err error) bool {
	return fb.ConnLost(err) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
