package fb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/nakagami/firebirdsql"
)

// connectLimit bounds every attempt to connect. The driver waits as long as
// its context lets it, and the context of an editor has no time limit: a
// server, or a firewall before it, that takes the connection and says nothing
// would hold the editor and the check of the connection for ever.
const connectLimit = 15 * time.Second

// NoAnswerError tells that the server did not answer an attempt to connect.
// It is not a lost connection: there was none, and database/sql must not
// multiply the attempts.
type NoAnswerError struct{ After time.Duration }

func (e *NoAnswerError) Error() string {
	return fmt.Sprintf("Сервер не ответил на подключение за %d с", seconds(e.After))
}

// Is makes it a timeout for errors.Is.
func (e *NoAnswerError) Is(target error) bool { return target == context.DeadlineExceeded }

// NotEncryptedError tells that the connection had to be encrypted and the
// server does not do so.
type NotEncryptedError struct{ err error }

func (e *NotEncryptedError) Error() string {
	return "Сервер не шифрует соединение, а в подключении включено «Требовать шифрование»"
}

func (e *NotEncryptedError) Unwrap() error { return e.err }

// incompatibleCrypt is isc_wirecrypt_incompatible: the server refused what
// the client asks for.
const incompatibleCrypt = 335545064

// notEncrypted recognizes a refusal of wire_crypt=required. That of the
// driver has a text only.
func notEncrypted(err error) bool {
	if fe, ok := errors.AsType[*firebirdsql.FbError](err); ok {
		return slices.Contains(fe.GDSCodes, incompatibleCrypt)
	}
	return strings.Contains(err.Error(), "wire_crypt=required")
}

// limitedConnector bounds each attempt to connect.
type limitedConnector struct {
	driver.Connector
	limit time.Duration
}

// openDB returns a pool for the parameters, and its sockets; it connects on
// the first use.
func openDB(p Params) (*sql.DB, *sockets, error) {
	socks := newSockets()
	c, err := firebirdsql.NewConnector(p.dsn(), firebirdsql.WithDialer(socks.dial))
	if err != nil {
		return nil, nil, fmt.Errorf("open %s: %w", p.Target(), err)
	}
	return sql.OpenDB(limitedConnector{Connector: c, limit: connectLimit}), socks, nil
}

// Connect implements driver.Connector.
func (c limitedConnector) Connect(ctx context.Context) (driver.Conn, error) {
	limited, cancel := context.WithTimeout(ctx, c.limit)
	defer cancel()
	conn, err := c.Connector.Connect(limited)
	if err == nil {
		return conn, nil
	}
	if ctx.Err() == nil && errors.Is(err, context.DeadlineExceeded) {
		err = &NoAnswerError{After: c.limit}
	}
	if notEncrypted(err) {
		err = &NotEncryptedError{err: err}
	}
	return nil, err
}
