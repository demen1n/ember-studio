package monitor

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/meta"
)

// Names and texts of other connections may not fit the character set of
// this one, and a single such value fails the whole query. They are read
// as bytes instead: previewBytes is previewChars in UTF-8.
const (
	previewChars = 500
	previewBytes = 4 * previewChars
)

// statsColumns and statsJoin add the counters of x to a query. Every
// monitored object has a row in both tables; inner joins let the server
// hash them, as the monitoring tables have no indices.
const (
	statsColumns = `i.mon$page_reads, i.mon$page_writes, i.mon$page_fetches, i.mon$page_marks,
       r.mon$record_seq_reads, r.mon$record_idx_reads, r.mon$record_inserts, r.mon$record_updates, r.mon$record_deletes`
	statsJoin = `
  join mon$io_stats i on i.mon$stat_id = x.mon$stat_id
  join mon$record_stats r on r.mon$stat_id = x.mon$stat_id`
)

// after appends the targets of statsColumns to the ones before them.
func (s *Stats) after(dest ...any) []any {
	return append(dest, &s.Reads, &s.Writes, &s.Fetches, &s.Marks,
		&s.SeqReads, &s.IdxReads, &s.Inserts, &s.Updates, &s.Deletes)
}

type reader struct {
	q       meta.Querier
	charset string // of the connection
}

// each runs a query and calls scan for every row.
func (r reader) each(ctx context.Context, what, query string, scan func(*sql.Rows) error) error {
	rows, err := r.q.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("read %s: %w", what, err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return fmt.Errorf("read %s: %w", what, err)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read %s: %w", what, err)
	}
	return nil
}

func (r reader) text(b []byte) string {
	s, _ := fb.DecodeText(b, r.charset)
	return strings.TrimSpace(s)
}

// FB 4 and later keep the time with a zone; the cast gives server time.
const sinceColumns = `cast(x.mon$timestamp as timestamp), datediff(second from x.mon$timestamp to current_timestamp)`

func timeText(t sql.NullTime) string {
	if !t.Valid {
		return ""
	}
	return t.Time.Format(time.DateTime)
}

func (r reader) database(ctx context.Context, out *Snapshot) error {
	return r.each(ctx, "the database state", `select cast(current_timestamp as timestamp), x.mon$page_size, x.mon$pages,
       x.mon$page_buffers, x.mon$oldest_transaction, x.mon$oldest_active, x.mon$oldest_snapshot, x.mon$next_transaction,
       x.mon$sweep_interval, x.mon$forced_writes, x.mon$read_only, x.mon$backup_state,
       cast(x.mon$creation_date as timestamp), `+statsColumns+`
  from mon$database x`+statsJoin, func(rows *sql.Rows) error {
		d := &out.Database
		var (
			now, created     sql.NullTime
			forced, readOnly int
		)
		if err := rows.Scan(d.Stats.after(&now, &d.PageSize, &d.Pages, &d.PageBuffers,
			&d.OldestTransaction, &d.OldestActive, &d.OldestSnapshot, &d.NextTransaction,
			&d.SweepInterval, &forced, &readOnly, &d.BackupState, &created)...); err != nil {
			return err
		}
		out.Taken, d.Created = timeText(now), timeText(created)
		d.ForcedWrites, d.ReadOnly = forced != 0, readOnly != 0
		return nil
	})
}

func (r reader) attachments(ctx context.Context, out *Snapshot) error {
	var current int64
	err := r.each(ctx, "connections", `select x.mon$attachment_id, current_connection, x.mon$state, x.mon$system_flag,
       trim(x.mon$user), trim(x.mon$role), trim(x.mon$remote_address),
       cast(x.mon$remote_host as varchar(1020) character set octets),
       cast(x.mon$remote_os_user as varchar(1020) character set octets),
       cast(x.mon$remote_process as varchar(1020) character set octets),
       x.mon$remote_pid, x.mon$server_pid, trim(x.mon$remote_protocol), trim(x.mon$client_version),
       trim(c.rdb$character_set_name), `+sinceColumns+`, `+statsColumns+`
  from mon$attachments x
  join rdb$character_sets c on c.rdb$character_set_id = x.mon$character_set_id`+statsJoin+`
 order by x.mon$attachment_id`, func(rows *sql.Rows) error {
		var (
			a                                             Attachment
			system                                        int
			user, role, address, protocol, client, chrset sql.NullString
			host, osUser, process                         []byte
			pid, serverPID, age                           sql.NullInt64
			since                                         sql.NullTime
		)
		dest := a.Stats.after(
			&a.ID, &current, &a.State, &system, &user, &role, &address, &host, &osUser, &process,
			&pid, &serverPID, &protocol, &client, &chrset, &since, &age,
		)
		if err := rows.Scan(dest...); err != nil {
			return err
		}
		a.System = system != 0
		a.User, a.Address = user.String, address.String
		if role.String != "NONE" {
			a.Role = role.String
		}
		a.Host, a.OSUser, a.Process = r.text(host), r.text(osUser), r.text(process)
		a.PID, a.ServerPID = pid.Int64, serverPID.Int64
		a.Protocol, a.Client, a.Charset = protocol.String, client.String, chrset.String
		a.Since, a.Age = timeText(since), age.Int64
		out.Attachments = append(out.Attachments, a)
		return nil
	})
	if err != nil {
		return err
	}
	markOwn(out.Attachments, current)
	return nil
}

// markOwn marks the attachments of this program: the current one and those
// of the same process on the same computer.
func markOwn(list []Attachment, current int64) {
	var me Attachment
	for _, a := range list {
		if a.ID == current {
			me = a
		}
	}
	for i := range list {
		a := &list[i]
		sameProcess := me.PID != 0 && a.PID == me.PID && a.Host == me.Host && a.Process == me.Process &&
			host(a.Address) == host(me.Address)
		a.Own = a.ID == current || sameProcess
	}
}

// host cuts the port of a remote address: 10.0.0.1/52144.
func host(address string) string {
	h, _, _ := strings.Cut(address, "/")
	return h
}

// isolations are the values of MON$ISOLATION_MODE.
var isolations = [...]string{
	"CONSISTENCY", "SNAPSHOT", "READ COMMITTED RECORD_VERSION", "READ COMMITTED NO RECORD_VERSION",
	"READ COMMITTED READ CONSISTENCY",
}

func isolation(mode int) string {
	if mode < 0 || mode >= len(isolations) {
		return fmt.Sprintf("%d", mode)
	}
	return isolations[mode]
}

func (r reader) transactions(ctx context.Context, out *Snapshot) error {
	return r.each(ctx, "transactions", `select x.mon$transaction_id, x.mon$attachment_id, x.mon$state, `+sinceColumns+`,
       x.mon$isolation_mode, x.mon$lock_timeout, x.mon$read_only, x.mon$auto_commit, x.mon$oldest_active, `+statsColumns+`
  from mon$transactions x`+statsJoin+`
 order by x.mon$transaction_id`, func(rows *sql.Rows) error {
		var (
			t                          Transaction
			since                      sql.NullTime
			age                        sql.NullInt64
			mode, readOnly, autoCommit int
		)
		dest := t.Stats.after(
			&t.ID, &t.AttachmentID, &t.State, &since, &age, &mode, &t.LockTimeout, &readOnly, &autoCommit,
			&t.OldestActive,
		)
		if err := rows.Scan(dest...); err != nil {
			return err
		}
		t.Since, t.Age, t.Isolation = timeText(since), age.Int64, isolation(mode)
		t.ReadOnly, t.AutoCommit = readOnly != 0, autoCommit != 0
		out.Transactions = append(out.Transactions, t)
		return nil
	})
}

func (r reader) statements(ctx context.Context, out *Snapshot) error {
	query := fmt.Sprintf(`select x.mon$statement_id, x.mon$attachment_id, x.mon$transaction_id, x.mon$state, %s,
       cast(substring(x.mon$sql_text from 1 for %d) as varchar(%d) character set octets), %s
  from mon$statements x%s
 order by x.mon$statement_id`, sinceColumns, previewChars, previewBytes, statsColumns, statsJoin)
	return r.each(ctx, "statements", query, func(rows *sql.Rows) error {
		var (
			s       Statement
			tx, age sql.NullInt64
			since   sql.NullTime
			text    []byte
		)
		dest := s.Stats.after(&s.ID, &s.AttachmentID, &tx, &s.State, &since, &age, &text)
		if err := rows.Scan(dest...); err != nil {
			return err
		}
		s.TransactionID, s.Since, s.Age, s.SQL = tx.Int64, timeText(since), age.Int64, r.text(text)
		out.Statements = append(out.Statements, s)
		return nil
	})
}

// StatementText is the whole text of a statement with its plan.
type StatementText struct {
	SQL  string `json:"sql"`
	Plan string `json:"plan"` // empty on servers that do not keep it
}

// ReadText returns the text of a statement, ErrGone if it has ended.
func ReadText(ctx context.Context, q meta.Querier, id int64, charset string, version fb.Version) (StatementText, error) {
	plan := "null"
	if version.AtLeast(4, 0) {
		plan = "cast(mon$explained_plan as blob sub_type binary)"
	}
	rows, err := q.QueryContext(ctx, `select cast(mon$sql_text as blob sub_type binary), `+plan+`
  from mon$statements where mon$statement_id = ?`, id)
	if err != nil {
		return StatementText{}, fmt.Errorf("read a statement: %w", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return StatementText{}, fmt.Errorf("read a statement: %w", err)
		}
		return StatementText{}, ErrGone
	}
	var text, explained []byte
	if err := rows.Scan(&text, &explained); err != nil {
		return StatementText{}, fmt.Errorf("read a statement: %w", err)
	}
	r := reader{charset: charset}
	return StatementText{SQL: r.text(text), Plan: r.text(explained)}, nil
}
