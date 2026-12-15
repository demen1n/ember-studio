package fb

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// dropTimeout bounds dropping a database: it runs even when the work that
// needed the database was canceled.
const dropTimeout = 30 * time.Second

// errNoDrop means that the driver is not the fork Ember Studio needs.
var errNoDrop = errors.New("the driver cannot drop databases")

// CreateTemp creates an empty database next to the one of c, with the same
// page size and the given default character set ("" for that of c), and
// connects to it as the same user. The caller must Drop it.
//
// The connection is a single one and stays open until Drop: connecting
// again would run the ON CONNECT triggers of whatever was created there.
func (c *Conn) CreateTemp(ctx context.Context, charset string) (*Conn, error) {
	dir, pageSize, err := c.location(ctx)
	if err != nil {
		return nil, err
	}
	suffix := make([]byte, 8)
	if _, err := rand.Read(suffix); err != nil {
		return nil, fmt.Errorf("name a temporary database: %w", err)
	}

	p := c.params
	p.Database = dir + "ember-temp-" + hex.EncodeToString(suffix) + ".fdb"
	p.ReadOnly, p.Role, p.Tx, p.PageSize = false, "", TxMode{}, pageSize
	create := p
	if create.Charset = charset; charset == "" {
		create.Charset = c.info.Charset
	}
	if err := CreateDatabase(ctx, create); err != nil {
		return nil, err
	}
	t, err := Open(ctx, p)
	if err != nil {
		return nil, errors.Join(err, DropDatabase(ctx, p))
	}
	t.db.SetMaxOpenConns(1)
	return t, nil
}

// location returns the directory of the database file on the server, with
// its last separator, and the page size.
func (c *Conn) location(ctx context.Context) (dir string, pageSize int, err error) {
	tx, err := c.BeginReadOnly(ctx)
	if err != nil {
		return "", 0, err
	}
	defer tx.Rollback() //nolint:errcheck // read-only, nothing to keep

	var file string
	if err := tx.QueryRowContext(ctx, `select trim(mon$database_name), mon$page_size from mon$database`).Scan(&file, &pageSize); err != nil {
		return "", 0, fmt.Errorf("read the location of %s: %w", c.target, err)
	}
	return file[:strings.LastIndexAny(file, `/\`)+1], pageSize, nil
}

// Drop deletes the database of c and closes c, whatever the outcome. The
// server refuses while others are connected to the database. Canceling ctx
// does not stop it.
func (c *Conn) Drop(ctx context.Context) error {
	defer c.db.Close() //nolint:errcheck // the attachment is gone with the database
	if err := drop(ctx, c.db); err != nil {
		return fmt.Errorf("drop database %s: %w", c.target, err)
	}
	return nil
}

// DropDatabase deletes the database at p. The server refuses while others
// are connected to it.
func DropDatabase(ctx context.Context, p Params) error {
	db, err := sql.Open("firebirdsql", p.dsn())
	if err != nil {
		return fmt.Errorf("drop database %s: %w", p.Target(), err)
	}
	return (&Conn{db: db, target: p.Target()}).Drop(ctx)
}

func drop(ctx context.Context, db *sql.DB) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), dropTimeout)
	defer cancel()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close() //nolint:errcheck // gone with the database
	return conn.Raw(func(dc any) error {
		d, ok := dc.(interface {
			DropDatabase(ctx context.Context) error
		})
		if !ok {
			return errNoDrop
		}
		return d.DropDatabase(ctx)
	})
}
