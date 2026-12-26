package history

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// ErrNotSource is returned for a version that is not a statement creating
// the object.
var ErrNotSource = errors.New("the version is not a CREATE or ALTER statement of this object")

// Source is a version for the editor, see meta.Routine: SQL is the text of
// a source part and Trigger, for a trigger, its header; Text is then both
// as one statement.
type Source struct {
	SQL     string            `json:"sql"`
	Trigger *meta.TriggerForm `json:"trigger,omitempty"`
	Text    string            `json:"text,omitempty"`
}

// Take converts the text of a version of r to what its editor holds. The
// version may say CREATE, ALTER or RECREATE: the object exists now, so the
// statement becomes CREATE OR ALTER, for a package body RECREATE.
func Take(r *meta.Routine, part int, text string) (Source, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	h := newHead(text)
	verb, ok := h.verb()
	if !ok {
		return Source{}, ErrNotSource
	}
	start, end := h.toks[0].Start, h.toks[h.pos-1].End

	want, body := string(r.Kind), false
	if !h.accept(strings.ToUpper(want)) {
		return Source{}, ErrNotSource
	}
	if r.Kind == meta.KindPackage {
		body = h.accept("BODY")
		if body != (part == 1) {
			return Source{}, ErrNotSource
		}
	}
	if r.Kind == meta.KindTrigger {
		return takeTrigger(r, h, verb)
	}
	verb = "CREATE OR ALTER"
	if body {
		verb = "RECREATE"
	}
	return Source{SQL: text[:start] + verb + text[end:]}, nil
}

// takeTrigger splits a trigger into its header and the body, from AS on.
// ALTER TRIGGER names only what it changes: the rest is as it is now.
func takeTrigger(r *meta.Routine, h *head, verb string) (Source, error) {
	if r.Trigger == nil || len(r.Parts) == 0 {
		return Source{}, ErrNotSource
	}
	form := meta.TriggerForm{Active: true}
	if verb == "ALTER" {
		form = *r.Trigger
	}
	form.Name = r.Trigger.Name
	h.pos++ // the name: versions are found by it
	if !h.trigger(&form) {
		return Source{}, ErrNotSource
	}
	header, err := meta.TriggerHeader(form)
	if err != nil {
		return Source{}, errors.Join(ErrNotSource, err)
	}
	body := strings.TrimSpace(h.rest())
	if body == "" {
		if verb != "ALTER" {
			return Source{}, ErrNotSource
		}
		body = r.Parts[0].SQL
	}
	return Source{SQL: body, Trigger: &form, Text: header + body}, nil
}

// head reads the beginning of a statement, without spaces and comments.
type head struct {
	src  string
	toks []sqlparse.Token
	pos  int
}

func newHead(src string) *head {
	h := &head{src: src}
	for _, t := range sqlparse.Lex(src) {
		if t.Kind != sqlparse.Space && t.Kind != sqlparse.Comment {
			h.toks = append(h.toks, t)
		}
	}
	return h
}

// peek returns the next token; past the end, an empty one.
func (h *head) peek() sqlparse.Token {
	if h.pos < len(h.toks) {
		return h.toks[h.pos]
	}
	return sqlparse.Token{}
}

// accept skips the keyword if it is next.
func (h *head) accept(kw string) bool {
	if !h.peek().Is(kw) {
		return false
	}
	h.pos++
	return true
}

// rest is the source after the tokens read, comments included.
func (h *head) rest() string {
	if h.pos == 0 {
		return h.src
	}
	return h.src[h.toks[h.pos-1].End:]
}

// verb reads CREATE [OR ALTER], RECREATE or ALTER.
func (h *head) verb() (string, bool) {
	switch {
	case h.accept("CREATE"):
		if h.accept("OR") && !h.accept("ALTER") {
			return "", false
		}
		return "CREATE", true
	case h.accept("RECREATE"):
		return "RECREATE", true
	case h.accept("ALTER"):
		return "ALTER", true
	default:
		return "", false
	}
}

// trigger reads the clauses after the trigger name, up to the body.
func (h *head) trigger(f *meta.TriggerForm) bool {
	for h.pos < len(h.toks) {
		switch {
		case h.accept("ACTIVE"):
			f.Active = true
		case h.accept("INACTIVE"):
			f.Active = false
		case h.accept("POSITION"):
			n, err := strconv.Atoi(h.peek().Text)
			if err != nil {
				return false
			}
			f.Position = n
			h.pos++
		case h.accept("FOR"):
			if !h.table(f) {
				return false
			}
		case h.accept("ON"):
			if !h.on(f) {
				return false
			}
		case h.peek().Is("BEFORE") || h.peek().Is("AFTER"):
			h.phase(f)
		case h.accept("SQL"):
			if !h.security(f) {
				return false
			}
		default: // AS or EXTERNAL
			return h.peek().Is("AS") || h.peek().Is("EXTERNAL")
		}
	}
	return true
}

// security reads what follows SQL: SECURITY and whose.
func (h *head) security(f *meta.TriggerForm) bool {
	if !h.accept("SECURITY") {
		return false
	}
	for _, sec := range []meta.Security{meta.Definer, meta.Invoker} {
		if h.accept(string(sec)) {
			f.Security = sec
			return true
		}
	}
	return false
}

func (h *head) table(f *meta.TriggerForm) bool {
	name, ok := h.peek().Name()
	f.Table = name
	h.pos++
	return ok
}

// on reads what follows ON: a table, or the event of a database trigger.
func (h *head) on(f *meta.TriggerForm) bool {
	if !slices.ContainsFunc([]string{"CONNECT", "DISCONNECT", "TRANSACTION"}, h.peek().Is) {
		return h.table(f)
	}
	f.Table = ""
	f.Type = meta.TriggerType{Kind: meta.TriggerDB, Events: h.events()}
	return true
}

// phase reads BEFORE or AFTER and the events: of a table, or DDL ones,
// which have two words and more.
func (h *head) phase(f *meta.TriggerForm) {
	f.Type = meta.TriggerType{Kind: meta.TriggerDML, Phase: h.peek().Upper()}
	h.pos++
	f.Type.Events = h.events()
	if len(f.Type.Events) == 0 || !strings.Contains(f.Type.Events[0], " ") {
		return
	}
	f.Type.Kind, f.Table = meta.TriggerDDL, ""
	if f.Type.Events[0] == "ANY DDL STATEMENT" {
		f.Type.Any, f.Type.Events = true, []string{}
	}
}

// afterEvents are the words that end a list of events.
var afterEvents = []string{"ON", "FOR", "POSITION", "ACTIVE", "INACTIVE", "AS", "SQL", "EXTERNAL"}

func (h *head) events() []string {
	out := []string{}
	var words []string
	flush := func() {
		if len(words) > 0 {
			out = append(out, strings.Join(words, " "))
			words = nil
		}
	}
	for ; h.pos < len(h.toks); h.pos++ {
		t := h.toks[h.pos]
		if t.Kind != sqlparse.Ident || slices.ContainsFunc(afterEvents, t.Is) {
			break
		}
		if t.Is("OR") {
			flush()
			continue
		}
		words = append(words, t.Upper())
	}
	flush()
	return out
}
