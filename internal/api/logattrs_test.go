package api

import (
	"bytes"
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
)

func logLine(attrs []any) string {
	var buf bytes.Buffer
	noTime := func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}
	slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{ReplaceAttr: noTime})).Info("x", attrs...)
	return buf.String()
}

func TestSQLAttrs(t *testing.T) {
	t.Parallel()

	a := logLine(sqlAttrs("update abonent set name = 'Иванов' where id = 42"))
	b := logLine(sqlAttrs("UPDATE abonent  SET name = 'Петров' /* c */ WHERE id = 7"))
	c := logLine(sqlAttrs("update abonent set name = 'Иванов' where flat = 42"))

	assert.Contains(t, a, "sql.verb=UPDATE")
	for _, secret := range []string{"Иванов", "42", "abonent", "ABONENT"} {
		assert.NotContains(t, a, secret)
	}
	shape := func(s string) string {
		var v string
		_, _ = fmt.Sscanf(s[bytes.Index([]byte(s), []byte("sql.shape="))+len("sql.shape="):], "%s", &v)
		return v
	}
	assert.Equal(t, shape(a), shape(b), "literals, case, spaces and comments do not change the shape")
	assert.NotEqual(t, shape(a), shape(c))
}

func TestErrAttrs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		has  string
		not  []string
	}{
		{
			name: "address and path",
			err:  errors.New(`connect to db01.corp.local:3050:D:\data\billing.fdb: dial tcp 10.1.2.3:3050: i/o timeout`),
			has:  "<target>",
			not:  []string{"db01", "10.1.2.3", "billing", `D:\data`},
		},
		{
			name: "alias",
			err:  errors.New(`connect to db01:3050:billing: refused`),
			has:  "<target>",
			not:  []string{"db01", "billing"},
		},
		{
			name: "unix path",
			err:  errors.New(`open /srv/fb/billing.fdb failed`),
			has:  "<db>",
			not:  []string{"/srv/fb", "billing"},
		},
		{
			name: "lost connection",
			err: fmt.Errorf("used by: %w", errors.Join(&net.OpError{
				Op: "read", Net: "tcp", Addr: &net.TCPAddr{IP: net.IPv4(10, 1, 2, 3), Port: 3050}, Err: os.NewSyscallError("wsarecv", syscall.ECONNRESET),
			}, driver.ErrBadConn)),
			has: `err="connection lost" kind="read errno`,
			not: []string{"10.1.2.3", "wsarecv"},
		},
		{name: "canceled", err: fmt.Errorf("execute: %w", context.Canceled), has: "err=canceled"},
		{name: "timeout", err: fmt.Errorf("load: %w", context.DeadlineExceeded), has: "err=timeout"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			line := logLine(errAttrs(tt.err))
			assert.Contains(t, line, tt.has)
			for _, s := range tt.not {
				assert.NotContains(t, line, s)
			}
		})
	}
}

func TestScrub(t *testing.T) {
	t.Parallel()

	got := scrub(`violation of PRIMARY or UNIQUE KEY constraint "PK_A" on table "ABONENT" Problematic key value is ("ID" = 123)`)
	assert.Equal(t, `violation of PRIMARY or UNIQUE KEY constraint ? on table ? Problematic key value is (? = ?)`, got)
	assert.Equal(t, `conversion error from string ?`, scrub(`conversion error from string 'Иванов'`))
}
