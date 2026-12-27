package fb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"regexp"
	"slices"
	"strconv"
	"syscall"

	"github.com/nakagami/firebirdsql"
)

// ServerError is an error reported by Firebird.
type ServerError struct {
	Message  string
	SQLCode  int32
	GDSCode  int // the most specific GDS code, 0 if none
	SQLState string
	// Line and Column point into the statement text when the server
	// reports a position (both 1-based, Column counts bytes in the
	// connection charset); zero otherwise.
	Line, Column int
}

// lostCodes are the server errors that end the attachment: it was idle for
// too long, an administrator ended it, or the database went offline.
var lostCodes = []int{
	335544856, // att_shutdown: connection shutdown
	335544741, // lost_db_connection
	335544528, // shutdown: database shutdown
}

// ConnLost reports errors that mean the attachment is gone, and its
// transaction with it. The driver passes some socket errors as they are.
// Failing to connect is not a loss.
func ConnLost(err error) bool {
	var fe *firebirdsql.FbError
	if errors.As(err, &fe) && slices.ContainsFunc(lostCodes, func(c int) bool { return slices.Contains(fe.GDSCodes, c) }) {
		return true
	}
	for _, e := range []error{driver.ErrBadConn, sql.ErrConnDone, io.EOF, io.ErrUnexpectedEOF, net.ErrClosed} {
		if errors.Is(err, e) {
			return true
		}
	}
	var ne *net.OpError
	return errors.As(err, &ne) && ne.Op != "dial"
}

// canceledCode is what a statement stopped by a cancel fails with.
const canceledCode = 335544794

// Canceled reports the error of a canceled call: its context ended, or the
// server says that it has stopped the statement.
func Canceled(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var fe *firebirdsql.FbError
	return errors.As(err, &fe) && slices.Contains(fe.GDSCodes, canceledCode)
}

// LostKind names the reason of a lost connection for the log, without
// addresses: a server code, a system error number or how the socket ended.
func LostKind(err error) string {
	if se, ok := AsServerError(err); ok {
		return "gds " + strconv.Itoa(se.GDSCode)
	}
	var ne *net.OpError
	var no syscall.Errno
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, os.ErrDeadlineExceeded):
		return "no answer"
	case errors.As(err, &ne) && errors.As(ne, &no):
		return fmt.Sprintf("%s errno %d", ne.Op, uintptr(no))
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return "closed by the other side"
	default:
		return "bad connection"
	}
}

var positionRe = regexp.MustCompile(`line (\d+), column (\d+)`)

// AsServerError extracts the Firebird error from err.
func AsServerError(err error) (ServerError, bool) {
	var fe *firebirdsql.FbError
	if !errors.As(err, &fe) {
		return ServerError{}, false
	}

	se := ServerError{Message: fe.Message, SQLCode: fe.SQLCode, SQLState: fe.SQLState}
	if len(fe.GDSCodes) > 0 {
		se.GDSCode = specificCode(fe.GDSCodes)
	}
	if m := positionRe.FindStringSubmatch(fe.Message); m != nil {
		se.Line, _ = strconv.Atoi(m[1])
		se.Column, _ = strconv.Atoi(m[2])
	}
	return se, true
}

// Generic codes head most status vectors; the useful one follows them.
var genericCodes = map[int]bool{
	335544569: true, // dsql_error: Dynamic SQL Error
	335544436: true, // sqlerr: SQL error code = ...
	335544382: true, // random: free text
	336397208: true, // dsql_line_col_error: At line ..., column ...
}

func specificCode(codes []int) int {
	for _, c := range codes {
		if !genericCodes[c] {
			return c
		}
	}
	return codes[0]
}
