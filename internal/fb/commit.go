package fb

import (
	"errors"
	"net"
)

// CommitUnknownError tells that the connection was lost while the server
// ran a COMMIT: the changes may be there or not. Nothing may run the
// transaction again by itself.
type CommitUnknownError struct{ Err error }

func (e *CommitUnknownError) Error() string {
	return "Связь прервалась во время COMMIT: неизвестно, сохранились ли изменения. Проверьте данные, прежде чем повторять"
}

func (e *CommitUnknownError) Unwrap() error { return e.Err }

// CommitUnknown lets packages that do not know this one recognize the error.
func (e *CommitUnknownError) CommitUnknown() bool { return true }

// Commit commits a transaction. The error is a *CommitUnknownError when the
// request went out and no answer came.
func Commit(tx interface{ Commit() error }) error {
	err := tx.Commit()
	if err == nil || !ConnLost(err) {
		return err
	}
	if _, refused := AsServerError(err); refused {
		return err
	}
	var ne *net.OpError
	if errors.As(err, &ne) && ne.Op == "write" { // the request did not go out
		return err
	}
	return &CommitUnknownError{Err: err}
}
