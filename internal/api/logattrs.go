package api

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"io/fs"
	"log/slog"
	"os"
	"regexp"
	"runtime/debug"
	"strings"

	"github.com/demen1n/ember-studio/internal/diag"
	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// What goes into the log: identifiers, sizes, timings, error codes and SQL
// fingerprints. Never passwords, values from the database, SQL text,
// server names or database paths.

// op starts timing an operation of a connection.
func (a *App) op(name, connID string, attrs ...any) *diag.Span {
	if connID != "" {
		attrs = append([]any{slog.String("conn", connID)}, attrs...)
	}
	return a.ops.Start(name, attrs...)
}

// logPanic, when deferred, keeps a panic of a background goroutine from
// ending the process. Work somebody waits for uses diag.Recover instead.
func (a *App) logPanic(where string) {
	if v := recover(); v != nil {
		a.log.Error("panic", "where", where, "kind", fmt.Sprintf("%T", v), "stack", string(debug.Stack()))
	}
}

// sqlAttrs describe a statement without its text: the first word, the
// length and a hash of its shape, the same for statements that differ in
// literals only.
func sqlAttrs(sql string) []any {
	var (
		verb  string
		shape strings.Builder
	)
	for _, t := range sqlparse.Lex(sql) {
		switch t.Kind {
		case sqlparse.Space, sqlparse.Comment:
			continue
		case sqlparse.String, sqlparse.Number:
			shape.WriteString("?")
		case sqlparse.Ident:
			if verb == "" {
				verb = t.Upper()
			}
			shape.WriteString(t.Upper())
		default:
			shape.WriteString(t.Text)
		}
		shape.WriteByte(' ')
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(shape.String()))
	return []any{slog.Group("sql", "verb", verb, "len", len(sql), "shape", fmt.Sprintf("%012x", h.Sum64()&0xffffffffffff))}
}

// errAttrs describe an error for the log. Firebird errors go as codes: the
// message may quote values ("Problematic key value is ..."). Other errors
// go as text with addresses and database paths cut out.
func errAttrs(err error) []any {
	if se, ok := fb.AsServerError(err); ok {
		return []any{slog.Group("err", "gds", se.GDSCode, "sqlcode", se.SQLCode, "sqlstate", se.SQLState)}
	}
	if pe, ok := errors.AsType[*diag.PanicError](err); ok {
		return []any{slog.String("panic", pe.Kind), slog.String("stack", pe.Stack)}
	}
	switch {
	case commitUnknown(err):
		return []any{slog.String("err", "commit unknown"), slog.String("kind", fb.LostKind(err))}
	case fb.ConnLost(err):
		return []any{slog.String("err", "connection lost"), slog.String("kind", fb.LostKind(err))}
	case errors.Is(err, context.Canceled):
		return []any{slog.String("err", "canceled")}
	case errors.Is(err, context.DeadlineExceeded):
		return []any{slog.String("err", "timeout")}
	default:
		return []any{slog.String("err", redact(err.Error()))}
	}
}

// fileErrAttrs describe an error of a local file: its cause without the path,
// which has the name of the user in it.
func fileErrAttrs(err error) []any {
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		return []any{slog.String("op", pe.Op), slog.String("err", pe.Err.Error())}
	}
	if le, ok := errors.AsType[*os.LinkError](err); ok {
		return []any{slog.String("op", le.Op), slog.String("err", le.Err.Error())}
	}
	return []any{slog.String("kind", fmt.Sprintf("%T", errors.Unwrap(err)))}
}

var (
	targetRe   = regexp.MustCompile(`[\w.\-\[\]]+:\d{1,5}:[^\s"']+`) // fb.Params.Target: host:port:database
	hostPortRe = regexp.MustCompile(`[\w.\-\[\]]+:\d{1,5}\b`)
	dbPathRe   = regexp.MustCompile(`(?i)([a-z]:\\|/)[^\s"']*\.(fdb|gdb)\b`)
)

// redact removes connection targets, host:port pairs and database file
// paths from a message.
func redact(msg string) string {
	msg = targetRe.ReplaceAllString(msg, "<target>")
	msg = dbPathRe.ReplaceAllString(msg, "<db>")
	return hostPortRe.ReplaceAllString(msg, "<host>")
}

var (
	quotedRe  = regexp.MustCompile(`'(?:[^']|'')*'|"[^"]*"`)
	numbersRe = regexp.MustCompile(`\b\d+(?:\.\d+)?\b`)
)

// scrub replaces quoted strings and numbers with "?": text from the
// frontend may quote a server message with values in it.
func scrub(msg string) string {
	msg = redact(msg)
	msg = quotedRe.ReplaceAllString(msg, "?")
	return numbersRe.ReplaceAllString(msg, "?")
}

// clientTextMax bounds what the frontend can put into one record.
const clientTextMax = 2000

// LogClient writes an error of the frontend to the log: where it happened,
// the message with values replaced by "?" and the stack.
func (a *App) LogClient(where, message, stack string) {
	cut := func(s string) string {
		if len(s) > clientTextMax {
			return s[:clientTextMax] + "…"
		}
		return s
	}
	a.log.Warn("ui error", "where", cut(where), "msg", cut(scrub(message)), "stack", cut(redact(stack)))
}

// OpenLogs shows the log directory in the file manager.
func (a *App) OpenLogs() error {
	return a.ui.OpenDir(a.logDir)
}
