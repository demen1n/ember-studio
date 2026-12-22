package fb

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"net"
	"regexp"
	"strconv"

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

// ConnLost reports errors that mean the attachment is gone, and its
// transaction with it. The driver passes some socket errors as they are.
func ConnLost(err error) bool {
	for _, e := range []error{driver.ErrBadConn, sql.ErrConnDone, io.EOF, io.ErrUnexpectedEOF, net.ErrClosed} {
		if errors.Is(err, e) {
			return true
		}
	}
	var ne *net.OpError
	return errors.As(err, &ne)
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
