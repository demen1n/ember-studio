// Package history reads and writes the version history that IBExpert keeps
// in a database: the table IBE$VERSION_HISTORY, one row per compile.
package history

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/meta"
)

// Table is the history table of IBExpert.
const Table = "IBE$VERSION_HISTORY"

// TimeFormat is how Version.Time is written; such times sort as text.
const TimeFormat = "2006-01-02 15:04:05"

// ErrNotFound is returned for a version that is not in the history.
var ErrNotFound = errors.New("no such version")

// Values of IBE$VH_OBJECT_TYPE.
const (
	typeProcedure     = 1
	typeTrigger       = 2
	typeView          = 3
	typeFunction      = 4
	typePackageHeader = 5
	typePackageBody   = 6
)

// Version is a kept version of an object, without its text.
type Version struct {
	ID      int64  `json:"id"`
	Time    string `json:"time"` // as the server wrote it, without a time zone
	User    string `json:"user"`
	Address string `json:"address"` // of the client that made the change
	Part    int    `json:"part"`    // source part: 1 for a package body, else 0
	Size    int64  `json:"size"`    // of the text, in bytes
	Local   bool   `json:"local"`   // kept on this computer, not in the database
}

// Text is the source of a version, as IBExpert stored it.
type Text struct {
	SQL     string `json:"sql"`
	Charset string `json:"charset"` // it was read in; empty for plain ASCII
}

// List returns the versions of an object, the newest first. The history
// knows objects by name: versions made under another name are not found.
func List(ctx context.Context, q meta.Querier, kind meta.Kind, name string) ([]Version, error) {
	first, second, err := objectTypes(kind)
	if err != nil {
		return nil, err
	}
	rows, err := q.QueryContext(ctx, `select ibe$vh_id, ibe$vh_modify_date, trim(ibe$vh_user_name),
       trim(ibe$vh_client_address), ibe$vh_object_type, octet_length(ibe$vh_body)
  from ibe$version_history
 where ibe$vh_object_name = ? and ibe$vh_object_type in (?, ?)
 order by ibe$vh_id desc`, name, first, second)
	if err != nil {
		return nil, fmt.Errorf("read the version history: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := []Version{}
	for rows.Next() {
		var (
			v             Version
			at            sql.NullTime
			user, address sql.NullString
			size          sql.NullInt64
			typ           int
		)
		if err := rows.Scan(&v.ID, &at, &user, &address, &typ, &size); err != nil {
			return nil, fmt.Errorf("read the version history: %w", err)
		}
		if at.Valid {
			v.Time = at.Time.Format(TimeFormat)
		}
		v.User, v.Address, v.Size = user.String, address.String, size.Int64
		if typ == typePackageBody {
			v.Part = 1
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read the version history: %w", err)
	}
	return out, nil
}

// Read returns the text of a version. The column is a binary BLOB: the
// server does not convert it and the table does not tell its character
// set, so charsets are tried when the text is not UTF-8.
func Read(ctx context.Context, q meta.Querier, id int64, charsets ...string) (Text, error) {
	rows, err := q.QueryContext(ctx, `select ibe$vh_body from ibe$version_history where ibe$vh_id = ?`, id)
	if err != nil {
		return Text{}, fmt.Errorf("read a version: %w", err)
	}
	defer func() { _ = rows.Close() }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return Text{}, fmt.Errorf("read a version: %w", err)
		}
		return Text{}, fmt.Errorf("%w: %d", ErrNotFound, id)
	}
	var body []byte
	if err := rows.Scan(&body); err != nil {
		return Text{}, fmt.Errorf("read a version: %w", err)
	}
	text, charset := fb.DecodeText(body, charsets...)
	return Text{SQL: text, Charset: charset}, nil
}

// objectTypes returns the types an object of a kind is kept as; the second
// repeats the first when there is only one.
func objectTypes(kind meta.Kind) (first, second int, err error) {
	switch kind {
	case meta.KindProcedure:
		return typeProcedure, typeProcedure, nil
	case meta.KindTrigger:
		return typeTrigger, typeTrigger, nil
	case meta.KindView:
		return typeView, typeView, nil
	case meta.KindFunction:
		return typeFunction, typeFunction, nil
	case meta.KindPackage:
		return typePackageHeader, typePackageBody, nil
	default:
		return 0, 0, fmt.Errorf("%w: history of %s", meta.ErrNotEditable, kind)
	}
}
