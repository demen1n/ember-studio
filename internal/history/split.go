package history

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// ErrNoForm is returned for a trigger statement that the form of the trigger
// editor cannot hold.
var ErrNoForm = errors.New("the trigger header does not fit the form")

// Split parts a CREATE TRIGGER statement into its header and the body, from
// AS on, without losing anything: ALTER TRIGGER, which names only what it
// changes, and comments inside the header are errors.
func Split(text string) (Source, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	h := newHead(text)
	verb, ok := h.verb()
	if !ok || !h.accept("TRIGGER") {
		return Source{}, fmt.Errorf("%w: CREATE TRIGGER is expected", ErrNoForm)
	}
	if verb == "ALTER" {
		return Source{}, fmt.Errorf("%w: ALTER TRIGGER", ErrNoForm)
	}
	form := meta.TriggerForm{Active: true}
	if form.Name, ok = h.peek().Name(); !ok {
		return Source{}, fmt.Errorf("%w: no trigger name", ErrNoForm)
	}
	h.pos++
	if !h.trigger(&form) {
		return Source{}, fmt.Errorf("%w: unexpected %q", ErrNoForm, h.peek().Text)
	}
	head, err := meta.TriggerHeader(form)
	if err != nil {
		return Source{}, errors.Join(ErrNoForm, err)
	}
	if err := knownEvents(form.Type); err != nil {
		return Source{}, err
	}
	body := h.rest()
	if h.hasComments(len(text) - len(body)) {
		return Source{}, fmt.Errorf("%w: it has comments", ErrNoForm)
	}
	body = strings.TrimPrefix(strings.TrimLeft(body, " \t"), "\n")
	return Source{SQL: body, Trigger: &form, Text: head + body}, nil
}

// knownEvents rejects misspelled events of a table: the form has a box for
// each known one and would drop the others.
func knownEvents(t meta.TriggerType) error {
	if t.Kind != meta.TriggerDML {
		return nil
	}
	for _, e := range t.Events {
		if !slices.Contains([]string{"INSERT", "UPDATE", "DELETE"}, e) {
			return fmt.Errorf("%w: unknown event %s", ErrNoForm, e)
		}
	}
	return nil
}

// hasComments tells whether a comment starts before end.
func (h *head) hasComments(end int) bool {
	return slices.ContainsFunc(sqlparse.Lex(h.src), func(t sqlparse.Token) bool {
		return t.Kind == sqlparse.Comment && t.Start < end
	})
}
