package api

import (
	"github.com/demen1n/ember-studio/internal/complete"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Completion is the answer to Complete. From is a UTF-16 offset: the word
// from there to the cursor is replaced.
type Completion struct {
	From  int             `json:"from"`
	Items []complete.Item `json:"items"`
}

// completer returns the completion index of a connection, rebuilt when the
// cached schema changes.
func (a *App) completer(connID string) (*complete.Index, error) {
	s, err := a.session(connID)
	if err != nil {
		return nil, err
	}
	schema, err := a.schema(connID, false)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.index == nil || s.indexOf != schema {
		s.index = complete.NewIndex(schema, s.conn.Info().Version.Major)
		s.indexOf = schema
	}
	return s.index, nil
}

// Complete returns completions at a UTF-16 offset of the editor text.
// trigger is the character that opened the list ("." or " "), or "".
func (a *App) Complete(connID, text string, offset int, trigger string) (_ Completion, err error) {
	sp := a.op("complete.items", connID, "len", len(text))
	defer func() { sp.End(err, errAttrs) }()
	x, err := a.completer(connID)
	if err != nil {
		return Completion{}, err
	}
	r := x.Complete(text, sqlparse.ByteOffset(text, offset), trigger)
	return Completion{From: sqlparse.UTF16Offset(text, r.From), Items: r.Items}, nil
}

// Hover describes the name at a UTF-16 offset in Markdown; "" if nothing.
func (a *App) Hover(connID, text string, offset int) (_ string, err error) {
	sp := a.op("complete.hover", connID)
	defer func() { sp.End(err, errAttrs) }()
	x, err := a.completer(connID)
	if err != nil {
		return "", err
	}
	h, _ := x.Hover(text, sqlparse.ByteOffset(text, offset))
	return h, nil
}

// Definition returns the object the name at a UTF-16 offset refers to, for
// Ctrl+click; nil if none.
func (a *App) Definition(connID, text string, offset int) (_ *complete.Definition, err error) {
	sp := a.op("complete.definition", connID)
	defer func() { sp.End(err, errAttrs) }()
	x, err := a.completer(connID)
	if err != nil {
		return nil, err
	}
	d, ok := x.Definition(text, sqlparse.ByteOffset(text, offset))
	if !ok {
		return nil, nil //nolint:nilnil // "no object" is not an error for the editor
	}
	return &d, nil
}
