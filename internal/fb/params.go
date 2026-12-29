package fb

import (
	"log/slog"
	"net"
	"net/url"
	"strconv"
	"time"
)

// Params are the connection settings of one database.
type Params struct {
	Host     string
	Port     int
	Database string // path on the server or alias
	User     string
	Password string
	Role     string
	Charset  string // connection charset, e.g. UTF8 or WIN1251
	PageSize int    // of a database to create; 0 for the default of the server
	ReadOnly bool   // every transaction is started READ ONLY
	// RequireCrypt refuses a server that does not encrypt the connection.
	// Without it the driver encrypts only when the server can.
	RequireCrypt bool
	// Tx are the settings of data transactions: editor tabs, data loads
	// and saves.
	Tx TxMode
	// DDLLockTimeout bounds how long a compile or a metadata script waits
	// for a lock, such as "object in use"; 0 waits without a limit.
	DDLLockTimeout time.Duration
	// CancelDrop, when set, bounds how long a canceled statement waits for
	// the server to end it: past it the driver closes the socket. The
	// server does not end every statement on a cancel, such as one in a
	// lock wait. The attachment and its transaction are lost then, so it is
	// for background reads only (see Conn.Background).
	CancelDrop time.Duration
	// FetchSize is how many rows are asked for at a time; 0 for the
	// default of the driver, 400.
	FetchSize int
}

// Addr returns host:port.
func (p Params) Addr() string {
	return net.JoinHostPort(p.Host, strconv.Itoa(p.Port))
}

// Target returns addr and database for messages: it never contains the password.
func (p Params) Target() string {
	return p.Addr() + ":" + p.Database
}

// LogValue keeps the password out of logs.
func (p Params) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("addr", p.Addr()),
		slog.String("database", p.Database),
		slog.String("user", p.User),
		slog.String("role", p.Role),
		slog.String("charset", p.Charset),
		slog.Bool("readOnly", p.ReadOnly),
		slog.Bool("requireCrypt", p.RequireCrypt),
		slog.String("tx", p.Tx.String()),
		slog.Duration("ddlLockTimeout", p.DDLLockTimeout),
	)
}

// dsn builds the driver connection string. url.URL escapes reserved
// characters in the password and backslashes or spaces in Windows paths.
// The result holds the password: never log or wrap it into errors.
func (p Params) dsn() string {
	q := url.Values{}
	if p.Charset != "" {
		q.Set("charset", p.Charset)
	}
	if p.Role != "" {
		q.Set("role", p.Role)
	}

	if p.RequireCrypt {
		q.Set("wire_crypt", "required")
	}

	// A canceled statement leaves its transaction when the server answers.
	q.Set("cancel_keep_conn", "true")
	if p.CancelDrop > 0 {
		q.Set("cancel_hard_drop", "true")
		q.Set("cancel_hard_drop_grace", strconv.FormatInt(p.CancelDrop.Milliseconds(), 10))
	}
	if p.FetchSize > 0 {
		q.Set("fetch_size", strconv.Itoa(p.FetchSize))
	}
	if p.PageSize != 0 {
		q.Set("page_size", strconv.Itoa(p.PageSize))
	}

	u := url.URL{
		Scheme:   "firebird",
		User:     url.UserPassword(p.User, p.Password),
		Host:     p.Addr(),
		Path:     "/" + p.Database,
		RawQuery: q.Encode(),
	}
	return u.String()
}
