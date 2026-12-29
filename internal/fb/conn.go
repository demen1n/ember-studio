package fb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/nakagami/firebirdsql" // registers firebirdsql_createdb
)

// ServerInfo describes the server and database behind a connection.
type ServerInfo struct {
	Version Version
	ODS     string // on-disk structure, e.g. "13.1"
	Charset string // default charset of the database
	Cipher  string // of the connection, e.g. ChaCha64; empty when it is not encrypted
}

// defaultCharset is what the driver uses when the DSN names no charset.
const defaultCharset = "UTF8"

// Conn is an open connection to one database.
//
// The driver runs statements outside an explicit transaction in a read-write
// autocommit transaction, so Conn offers explicit transactions only: nothing
// is committed implicitly and read-only profiles stay read-only.
type Conn struct {
	db       *sql.DB
	socks    *sockets // of db
	target   string
	charset  string
	readOnly bool
	tx       TxMode
	ddlLock  time.Duration
	info     ServerInfo
	params   Params // holds the password: for CreateTemp and Background only
}

// Open connects to the database and reads the server info.
func Open(ctx context.Context, p Params) (*Conn, error) {
	db, socks, err := openDB(p)
	if err != nil {
		return nil, err
	}

	charset := p.Charset
	if charset == "" {
		charset = defaultCharset
	}
	c := &Conn{
		db: db, socks: socks, target: p.Target(), charset: charset, readOnly: p.ReadOnly,
		tx: p.Tx, ddlLock: p.DDLLockTimeout, params: p,
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connect to %s: %w", c.target, err)
	}

	info, err := c.loadInfo(ctx)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	if info.Cipher, err = c.cipher(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	c.info = info
	if err := p.Tx.Check(info.Version.Major); err != nil {
		_ = db.Close()
		return nil, err
	}
	return c, nil
}

// backgroundCancelDrop is the CancelDrop of background connections: a
// canceled read waits that long for the server, then loses its socket.
const backgroundCancelDrop = time.Second

// backgroundFetchSize is the FetchSize of background connections. Metadata
// are tens of thousands of rows, all of them needed: over a slow network the
// load waits mostly for round trips. The server sends fewer rows at a time
// if it likes, so more than this gains nothing.
const backgroundFetchSize = 5000

// Background returns a connection to the same database with a pool of its
// own, for reads in the background such as metadata loads. It asks for many
// rows at a time, see backgroundFetchSize. A canceled read
// there does not wait for the server longer than backgroundCancelDrop: the
// server ignores a cancel in a lock wait, and the read would otherwise keep
// the attachment after its connection is closed. It attaches on the first
// read. Close it apart from c.
func (c *Conn) Background() (*Conn, error) {
	p := c.params
	p.CancelDrop = backgroundCancelDrop
	p.FetchSize = backgroundFetchSize
	db, socks, err := openDB(p)
	if err != nil {
		return nil, err
	}
	bg := *c
	bg.db, bg.socks, bg.params = db, socks, p
	return &bg, nil
}

// CreateDatabase creates an empty database at p.Database, with p.Charset as
// its default character set. An existing file at that path is overwritten.
func CreateDatabase(ctx context.Context, p Params) error {
	db, err := sql.Open("firebirdsql_createdb", p.dsn())
	if err != nil {
		return fmt.Errorf("create database %s: %w", p.Target(), err)
	}
	defer db.Close() //nolint:errcheck // the database is created by Ping

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("create database %s: %w", p.Target(), err)
	}
	return nil
}

// Info returns the server info read when the connection was opened.
func (c *Conn) Info() ServerInfo {
	return c.info
}

// Charset returns the connection charset.
func (c *Conn) Charset() string {
	return c.charset
}

// ReadOnly reports whether transactions are started READ ONLY.
func (c *Conn) ReadOnly() bool {
	return c.readOnly
}

// TxMode returns the settings of data transactions.
func (c *Conn) TxMode() TxMode {
	return c.tx
}

// BeginTx starts a data transaction in the mode of the connection,
// read-only for read-only connections. The caller must commit or roll it
// back.
func (c *Conn) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return c.begin(withMode(ctx, c.tx, c.readOnly), nil)
}

// BeginReadOnly starts a READ ONLY, READ COMMITTED transaction for reading
// metadata, whatever the connection mode. The caller must end it.
func (c *Conn) BeginReadOnly(ctx context.Context) (*sql.Tx, error) {
	return c.begin(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted, ReadOnly: true})
}

// begin starts a transaction. On a connection lost while it was idle it
// tries again: nothing ran there yet.
func (c *Conn) begin(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	tx, err := c.db.BeginTx(ctx, opts)
	if err != nil && ConnLost(err) && ctx.Err() == nil {
		_ = c.PingIdle(ctx) // the others may be lost too
		tx, err = c.db.BeginTx(ctx, opts)
	}
	if err != nil {
		return nil, fmt.Errorf("begin transaction on %s: %w", c.target, err)
	}
	return tx, nil
}

// Read runs read in a transaction of BeginReadOnly and ends it. When the
// connection is lost on the way, read runs once more in a new one: it must
// start from the beginning and keep nothing of the first run.
func (c *Conn) Read(ctx context.Context, read func(*sql.Tx) error) error {
	err := c.readOnce(ctx, read)
	if err != nil && ConnLost(err) && ctx.Err() == nil {
		err = c.readOnce(ctx, read)
	}
	return err
}

func (c *Conn) readOnce(ctx context.Context, read func(*sql.Tx) error) error {
	tx, err := c.BeginReadOnly(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // read-only, nothing to keep
	return read(tx)
}

// Close closes the connection.
func (c *Conn) Close() error {
	if err := c.db.Close(); err != nil {
		return fmt.Errorf("close %s: %w", c.target, err)
	}
	return nil
}

// Shutdown closes the connection and waits until everything that runs on it
// is over; the caller has canceled that. What still runs when ctx ends loses
// its socket, and the server rolls it back. It returns how many attachments
// were dropped that way.
func (c *Conn) Shutdown(ctx context.Context) (dropped int, err error) {
	stop := context.AfterFunc(ctx, c.socks.drop)
	defer stop()
	err = c.db.Close() // a silent server may hold it until the drop
	if dropped = c.socks.wait(); dropped > 0 || err == nil {
		return dropped, nil
	}
	return 0, fmt.Errorf("close %s: %w", c.target, err)
}

// cipher tells what the driver has agreed on with the server. The other
// connections of the pool go to the same server with the same settings.
func (c *Conn) cipher(ctx context.Context) (name string, err error) {
	conn, err := c.db.Conn(ctx)
	if err != nil {
		return "", fmt.Errorf("encryption of %s: %w", c.target, err)
	}
	defer conn.Close() //nolint:errcheck // back to the pool
	err = conn.Raw(func(dc any) error {
		w, ok := dc.(interface{ WireCipher() string })
		if !ok {
			return fmt.Errorf("encryption of %s: %T does not tell", c.target, dc)
		}
		name = w.WireCipher()
		return nil
	})
	return name, err
}

const infoQuery = `select rdb$get_context('SYSTEM', 'ENGINE_VERSION'),
       m.mon$ods_major, m.mon$ods_minor,
       coalesce(trim(r.rdb$character_set_name), 'NONE')
  from rdb$database r cross join mon$database m`

func (c *Conn) loadInfo(ctx context.Context) (ServerInfo, error) {
	tx, err := c.BeginReadOnly(ctx)
	if err != nil {
		return ServerInfo{}, err
	}
	defer tx.Rollback() //nolint:errcheck // read-only, nothing to keep

	var (
		version            string
		odsMajor, odsMinor int
		info               ServerInfo
	)
	if err := tx.QueryRowContext(ctx, infoQuery).Scan(&version, &odsMajor, &odsMinor, &info.Charset); err != nil {
		return ServerInfo{}, fmt.Errorf("read server info from %s: %w", c.target, err)
	}

	info.Version, err = ParseVersion(version)
	if err != nil {
		return ServerInfo{}, err
	}
	info.ODS = fmt.Sprintf("%d.%d", odsMajor, odsMinor)
	return info, nil
}
