package api

import (
	"github.com/demen1n/ember-studio/internal/complete"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Completion is the answer to Complete. From is a UTF-16 offset: the word
// from there to the cursor is replaced.
type Completion struct {
	From  int             `json:"from"`
	Items []complete.Item `json:"items"`
	// Loading is set while the metadata are not there yet: Items has only
	// keywords and built-in functions, ask again later.
	Loading bool `json:"loading"`
}

// completer returns the completion index of a connection for what runs on
// every keystroke: it never waits for the server. Before the metadata are
// loaded it knows only the keywords, and loading is true.
func (a *App) completer(connID string) (x *complete.Index, loading bool, err error) {
	s, err := a.session(connID)
	if err != nil {
		return nil, false, err
	}
	schema := s.meta.Current(a.ctx)
	if schema == nil {
		return complete.NewIndex(&meta.Schema{}, s.conn.Info().Version.Major), true, nil
	}
	return s.completer(schema), false, nil
}

// completer returns the completion index of schema, rebuilt when it is not
// the one of the last call.
func (s *session) completer(schema *meta.Schema) *complete.Index {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.index == nil || s.indexOf != schema {
		s.index = complete.NewIndex(schema, s.conn.Info().Version.Major)
		s.indexOf = schema
	}
	return s.index
}

// Complete returns completions at a UTF-16 offset of the editor text.
// trigger is the character that opened the list ("." or " "), or "".
func (a *App) Complete(connID, text string, offset int, trigger string) (_ Completion, err error) {
	sp := a.op("complete.items", connID, "len", len(text))
	defer func() { sp.End(err, errAttrs) }()
	x, loading, err := a.completer(connID)
	if err != nil {
		return Completion{}, err
	}
	r := x.Complete(text, sqlparse.ByteOffset(text, offset), trigger)
	return Completion{From: sqlparse.UTF16Offset(text, r.From), Items: r.Items, Loading: loading}, nil
}

// Hover describes the name at a UTF-16 offset in Markdown; "" if nothing.
func (a *App) Hover(connID, text string, offset int) (_ string, err error) {
	sp := a.op("complete.hover", connID)
	defer func() { sp.End(err, errAttrs) }()
	x, _, err := a.completer(connID)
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
	s, err := a.session(connID)
	if err != nil {
		return nil, err
	}
	schema, err := a.schema(connID, false) // a click is worth waiting for
	if err != nil {
		return nil, err
	}
	d, ok := s.completer(schema).Definition(text, sqlparse.ByteOffset(text, offset))
	if !ok {
		return nil, nil //nolint:nilnil // "no object" is not an error for the editor
	}
	return &d, nil
}
