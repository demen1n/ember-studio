package query

import (
	"context"
	"database/sql/driver"
	"errors"
)

// isBadConn reports errors after which the driver drops the connection,
// and the transaction with it.
func isBadConn(err error) bool {
	return errors.Is(err, driver.ErrBadConn) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
