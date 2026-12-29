package fb

import (
	"bytes"
	"log/slog"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParamsDSN(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		params    Params
		wantPath  string
		wantQuery url.Values
	}{
		{
			name:      "alias",
			params:    Params{Host: "db", Port: 3050, Database: "employee", User: "SYSDBA", Password: "masterkey"},
			wantPath:  "/employee",
			wantQuery: url.Values{"cancel_keep_conn": {"true"}},
		},
		{
			name:      "unix path",
			params:    Params{Host: "db", Port: 3050, Database: "/data/x.fdb", User: "u", Password: "p"},
			wantPath:  "//data/x.fdb",
			wantQuery: url.Values{"cancel_keep_conn": {"true"}},
		},
		{
			name: "windows path with spaces, reserved password, role and charset",
			params: Params{ //nolint:gosec // a fake password with every reserved character
				Host: "10.0.0.1", Port: 3051, Database: `C:\Data Bases\x.fdb`, User: "u",
				Password: "p@ss:w#rd/?&=%+ ", Role: "RDB$ADMIN", Charset: "WIN1251",
			},
			wantPath:  `/C:\Data Bases\x.fdb`,
			wantQuery: url.Values{"charset": {"WIN1251"}, "role": {"RDB$ADMIN"}, "cancel_keep_conn": {"true"}},
		},
		{
			name:      "cancel drop for background reads",
			params:    Params{Host: "db", Port: 3050, Database: "x", User: "u", Password: "p", CancelDrop: 1500 * time.Millisecond},
			wantPath:  "/x",
			wantQuery: url.Values{"cancel_hard_drop": {"true"}, "cancel_hard_drop_grace": {"1500"}, "cancel_keep_conn": {"true"}},
		},
		{
			name:      "rows at a time",
			params:    Params{Host: "db", Port: 3050, Database: "x", User: "u", Password: "p", FetchSize: 5000},
			wantPath:  "/x",
			wantQuery: url.Values{"fetch_size": {"5000"}, "cancel_keep_conn": {"true"}},
		},
		{
			name:      "encryption required",
			params:    Params{Host: "db", Port: 3050, Database: "x", User: "u", Password: "p", RequireCrypt: true},
			wantPath:  "/x",
			wantQuery: url.Values{"wire_crypt": {"required"}, "cancel_keep_conn": {"true"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u, err := url.Parse(tt.params.dsn())
			require.NoError(t, err)

			pw, _ := u.User.Password()
			assert.Equal(t, tt.params.Password, pw)
			assert.Equal(t, tt.params.User, u.User.Username())
			assert.Equal(t, tt.params.Addr(), u.Host)
			assert.Equal(t, tt.wantPath, u.Path)
			assert.Equal(t, tt.wantQuery, u.Query())
		})
	}
}

func TestParamsNeverLeakPassword(t *testing.T) {
	t.Parallel()

	p := Params{Host: "db", Port: 3050, Database: "x", User: "u", Password: "s3cret-Pw"}

	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Info("connect", "params", p)
	slog.New(slog.NewTextHandler(&buf, nil)).Info("connect", "params", p)

	assert.Contains(t, buf.String(), "db:3050")
	assert.NotContains(t, buf.String(), p.Password)
	assert.NotContains(t, p.Target(), p.Password)
}
