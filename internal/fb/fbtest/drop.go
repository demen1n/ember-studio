package fbtest

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nakagami/firebirdsql"

	"github.com/demen1n/ember-studio/internal/fb"
)

// objInUse is isc_obj_in_use: the database still has attachments.
const objInUse = 335544453

const (
	// dropWait bounds the wait for attachments that are closed on our side
	// but not yet on the server: a background read that gives up on the
	// server drops its socket (fb.Conn.Background), and the server releases
	// such an attachment in its own time.
	dropWait = 10 * time.Second
	dropPoll = 200 * time.Millisecond
)

// dropDB drops the test database, waiting for the server to release
// attachments that are already gone on our side. If the database was in
// use, the attachments seen then go to the test log: an attachment that
// stays is a connection the test or the code under it did not close.
func dropDB(ctx context.Context, t testing.TB, p fb.Params) {
	t.Helper()

	deadline := time.Now().Add(dropWait)
	var others string
	for {
		err := fb.DropDatabase(ctx, p)
		switch {
		case err == nil:
			if others != "" {
				t.Logf("the test database was in use at the drop, released later; attachments then: %s", others)
			}
			return
		case !inUse(err) || time.Now().After(deadline):
			t.Errorf("drop the test database: %v; other attachments at the first try: %s", err, others)
			return
		}
		if others == "" {
			others = attachments(ctx, p)
		}
		time.Sleep(dropPoll)
	}
}

func inUse(err error) bool {
	var fe *firebirdsql.FbError
	return errors.As(err, &fe) && slices.Contains(fe.GDSCodes, objInUse)
}

// attachments describes the user attachments to the database other than
// the one asking, for the log.
func attachments(ctx context.Context, p fb.Params) string {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	conn, err := fb.Open(ctx, p)
	if err != nil {
		return fmt.Sprintf("(not read: %v)", err)
	}
	defer conn.Close() //nolint:errcheck // a look for the log only
	tx, err := conn.BeginReadOnly(ctx)
	if err != nil {
		return fmt.Sprintf("(not read: %v)", err)
	}
	defer tx.Rollback() //nolint:errcheck // read-only

	rows, err := tx.QueryContext(ctx, attachmentsQuery)
	if err != nil {
		return fmt.Sprintf("(not read: %v)", err)
	}
	defer rows.Close() //nolint:errcheck // read-only

	var out []string
	for rows.Next() {
		var (
			id, state, txs, active int64
			at                     time.Time
			txMode, sqlText        string
		)
		if err := rows.Scan(&id, &state, &at, &txs, &active, &txMode, &sqlText); err != nil {
			return fmt.Sprintf("(not read: %v)", err)
		}
		out = append(out, fmt.Sprintf("id=%d state=%d since=%s transactions=%d active_statements=%d tx=[%s] last_sql=%q",
			id, state, at.Format("15:04:05.000"), txs, active, txMode, sqlText))
	}
	if err := rows.Err(); err != nil {
		return fmt.Sprintf("(not read: %v)", err)
	}
	if len(out) == 0 {
		return "none by now"
	}
	return strings.Join(out, "; ")
}

// attachmentsQuery: besides the counts, the mode of the oldest transaction
// (isolation, read-only) and the text of the last statement tell which
// part of the code holds the attachment. The text is of a test database.
const attachmentsQuery = `select a.mon$attachment_id, a.mon$state, a.mon$timestamp,
       (select count(*) from mon$transactions t where t.mon$attachment_id = a.mon$attachment_id),
       (select count(*) from mon$statements s where s.mon$attachment_id = a.mon$attachment_id and s.mon$state = 1),
       coalesce((select first 1 'isolation=' || t.mon$isolation_mode || ' read_only=' || t.mon$read_only
                   from mon$transactions t where t.mon$attachment_id = a.mon$attachment_id
                  order by t.mon$transaction_id), ''),
       coalesce((select first 1 cast(substring(s.mon$sql_text from 1 for 200) as varchar(200))
                   from mon$statements s where s.mon$attachment_id = a.mon$attachment_id
                  order by s.mon$timestamp desc nulls last, s.mon$statement_id desc), '')
  from mon$attachments a
 where a.mon$attachment_id <> current_connection and a.mon$system_flag = 0`
