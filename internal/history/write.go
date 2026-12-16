package history

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/meta"
)

// InsertSQL adds a version. The trigger of the table fills the ID, the
// time, the user and the address.
const InsertSQL = `INSERT INTO IBE$VERSION_HISTORY (IBE$VH_OBJECT_TYPE, IBE$VH_OBJECT_NAME, IBE$VH_BODY)
  VALUES (?, ?, ?)`

const generator = "IBE$VERSION_HISTORY_ID_GEN"

// setup is what IBExpert creates for the history, without the generator.
var setup = []meta.Statement{
	{SQL: `CREATE TABLE IBE$VERSION_HISTORY (
    IBE$VH_ID              INTEGER NOT NULL,
    IBE$VH_MODIFY_DATE     TIMESTAMP NOT NULL,
    IBE$VH_USER_NAME       VARCHAR(67),
    IBE$VH_OBJECT_TYPE     SMALLINT NOT NULL,
    IBE$VH_OBJECT_NAME     VARCHAR(67) NOT NULL,
    IBE$VH_HEADER          BLOB SUB_TYPE BINARY SEGMENT SIZE 80,
    IBE$VH_BODY            BLOB SUB_TYPE BINARY SEGMENT SIZE 80,
    IBE$VH_CLIENT_ADDRESS  VARCHAR(40),
    IBE$VH_DESCRIPTION     BLOB SUB_TYPE TEXT SEGMENT SIZE 80
)`},
	{SQL: `ALTER TABLE IBE$VERSION_HISTORY ADD PRIMARY KEY (IBE$VH_ID)`},
	{PSQL: true, SQL: `CREATE OR ALTER TRIGGER IBE$VERSION_HISTORY_BI FOR IBE$VERSION_HISTORY
ACTIVE BEFORE INSERT POSITION 0
AS
BEGIN
  IF (NEW.IBE$VH_ID IS NULL) THEN
    NEW.IBE$VH_ID = GEN_ID(IBE$VERSION_HISTORY_ID_GEN,1);
  NEW.IBE$VH_USER_NAME = USER;
  NEW.IBE$VH_MODIFY_DATE = 'NOW';
  NEW.IBE$VH_CLIENT_ADDRESS = RDB$GET_CONTEXT('SYSTEM', 'CLIENT_ADDRESS');
END`},
	{SQL: `GRANT INSERT ON IBE$VERSION_HISTORY TO TRIGGER IBE$VERSION_HISTORY_BI`},
	{SQL: `GRANT USAGE ON SEQUENCE IBE$VERSION_HISTORY_ID_GEN TO PUBLIC`},
}

// Setup returns the statements that create the history table; none when
// the database has it.
func Setup(ctx context.Context, q meta.Querier) ([]meta.Statement, error) {
	table, err := exists(ctx, q, `select 1 from rdb$relations where rdb$relation_name = ?`, Table)
	if err != nil || table {
		return nil, err
	}
	gen, err := exists(ctx, q, `select 1 from rdb$generators where rdb$generator_name = ?`, generator)
	if err != nil {
		return nil, err
	}
	var out []meta.Statement
	if !gen {
		out = append(out, meta.Statement{SQL: "CREATE GENERATOR " + generator})
	}
	return append(out, setup...), nil
}

func exists(ctx context.Context, q meta.Querier, query, name string) (bool, error) {
	rows, err := q.QueryContext(ctx, query, name)
	if err != nil {
		return false, fmt.Errorf("look for %s: %w", name, err)
	}
	defer func() { _ = rows.Close() }()
	found := rows.Next()
	if err := rows.Err(); err != nil {
		return false, fmt.Errorf("look for %s: %w", name, err)
	}
	return found, nil
}

const savepoint = "EMBER_VERSION"

// Write adds the statements of a compiled object as its versions, as
// IBExpert does: whole statements with CRLF line ends, the header and the
// body of a package apart. They are written all or none: after an error
// the transaction goes on without them. charsets are for the text, see
// fb.EncodeText.
func Write(ctx context.Context, tx *sql.Tx, kind meta.Kind, name string, stmts []string, charsets ...string) error {
	first, second, err := objectTypes(kind)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "SAVEPOINT "+savepoint); err != nil {
		return fmt.Errorf("write a version: %w", err)
	}
	for i, st := range stmts {
		typ := first
		if i > 0 {
			typ = second
		}
		if _, err := tx.ExecContext(ctx, InsertSQL, typ, name, fb.EncodeText(crlf(st), charsets...)); err != nil {
			_, _ = tx.ExecContext(ctx, "ROLLBACK TO SAVEPOINT "+savepoint)
			return fmt.Errorf("write a version: %w", err)
		}
	}
	return nil
}

var lineEnd = regexp.MustCompile(`\r\n|\r|\n`)

func crlf(s string) string {
	return lineEnd.ReplaceAllString(s, "\r\n")
}

// Merge joins two lists of versions, each the newest first, by time. The
// order within a list is kept: it is the order of IDs.
func Merge(a, b []Version) []Version {
	out := make([]Version, 0, len(a)+len(b))
	for len(a) > 0 && len(b) > 0 {
		if a[0].Time >= b[0].Time {
			out, a = append(out, a[0]), a[1:]
		} else {
			out, b = append(out, b[0]), b[1:]
		}
	}
	return append(append(out, a...), b...)
}
