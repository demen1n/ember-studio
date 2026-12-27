package api

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/script"
)

// ErrEmptyScript is returned for a script without objects: compared with
// it, every object of the target would be one to drop.
var ErrEmptyScript = errors.New("в скрипте нет операторов, создающих объекты")

// scriptSchema is the schema that a script gives. The script runs in a
// temporary database on the server of sess, dropped afterwards; warning
// says if that failed. The last schema is kept in the session: the report
// and the sync script usually follow each other.
func (a *App) scriptSchema(ctx context.Context, sess *session, text string) (s *meta.Schema, skipped int, warning string, err error) {
	items := script.Parse(text)
	structure, skipped, err := script.Structure(items)
	if err != nil {
		return nil, 0, "", err
	}
	if len(structure) == 0 {
		return nil, 0, "", ErrEmptyScript
	}
	key := sha256.Sum256([]byte(text))
	sess.mu.Lock()
	kept := sess.scriptOf
	sess.mu.Unlock()
	if kept.schema != nil && kept.key == key {
		return kept.schema, skipped, "", nil
	}

	sp := a.op("meta.compare.temp", sess.view.ID, "statements", len(structure))
	defer func() { sp.End(err, errAttrs) }()
	tmp, err := sess.conn.CreateTemp(ctx, scriptCharset(text, items))
	if err != nil {
		return nil, 0, "", fmt.Errorf("временная база для скрипта: %w", err)
	}
	s, err = fillTemp(ctx, tmp, structure)
	if dropErr := tmp.Drop(ctx); dropErr != nil {
		a.log.Warn("drop temporary database", append([]any{"conn", sess.view.ID}, errAttrs(dropErr)...)...)
		warning = "Временная база осталась на сервере, удалите её вручную: " + dropErr.Error()
		if err != nil {
			err = fmt.Errorf("%w\n%s", err, warning)
		}
	}
	if err != nil {
		return nil, 0, "", err
	}
	sess.mu.Lock()
	sess.scriptOf = keptSchema{key: key, schema: s}
	sess.mu.Unlock()
	return s, skipped, warning, nil
}

// keptSchema is the schema of the last script compared, by its hash.
type keptSchema struct {
	key    [sha256.Size]byte
	schema *meta.Schema
}

// fillTemp runs the statements, each committed on its own as in isql, and
// reads the schema they give. It stops at the first error: a structure
// with holes would look like objects to drop.
func fillTemp(ctx context.Context, tmp *fb.Conn, items []script.Item) (*meta.Schema, error) {
	for _, it := range items {
		if err := execTemp(ctx, tmp, it.SQL); err != nil {
			first, _, _ := strings.Cut(strings.TrimSpace(it.SQL), "\n")
			return nil, fmt.Errorf("скрипт не выполнился во временной базе: %s: %w", first, err)
		}
	}
	tx, err := tmp.BeginReadOnly(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck // read-only, nothing to keep
	return meta.Load(ctx, tx, tmp.Info().Version)
}

func execTemp(ctx context.Context, tmp *fb.Conn, sql string) error {
	tx, err := tmp.BeginTx(ctx)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, sql); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

var defaultCharset = regexp.MustCompile(`(?i)\bDEFAULT\s+CHARACTER\s+SET\s+([A-Z0-9_]+)`)

// headerCharset finds the character set in the header of meta.Schema.Extract.
var headerCharset = regexp.MustCompile(`(?m)^-- CREATE DATABASE '\.\.\.' DEFAULT CHARACTER SET ([A-Z0-9_]+);$`)

// scriptCharset is the default character set of the CREATE DATABASE of a
// script, "" without one.
// An extracted script names it in the header.
func scriptCharset(text string, items []script.Item) string {
	for _, it := range items {
		if it.Kind != script.Unsupported {
			continue
		}
		if m := defaultCharset.FindStringSubmatch(it.SQL); m != nil {
			return strings.ToUpper(m[1])
		}
	}
	if m := headerCharset.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}
