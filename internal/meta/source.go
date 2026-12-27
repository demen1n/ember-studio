package meta

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrNotEditable is returned for kinds without an editable source.
var ErrNotEditable = errors.New("object has no editable source")

// SourcePart is one compilable statement of a routine. A package has two:
// the header and the body; other routines one.
type SourcePart struct {
	Title string `json:"title"`
	SQL   string `json:"sql"`
}

// TriggerForm is the header of a trigger, edited apart from its body.
type TriggerForm struct {
	Name     string      `json:"name"`
	Table    string      `json:"table"` // empty for database and DDL triggers
	Active   bool        `json:"active"`
	Type     TriggerType `json:"type"`
	Position int         `json:"position"`
	// Security is DEFINER, INVOKER or empty; the server keeps the old one
	// when CREATE OR ALTER names none.
	Security Security `json:"security"`
}

// Routine is the editable source of a procedure, function, package, view or
// trigger. For a trigger Parts holds the body (from AS on) and Trigger the
// header; for the others Parts are whole CREATE OR ALTER statements.
type Routine struct {
	Kind    Kind         `json:"kind"`
	Name    string       `json:"name"`
	Parts   []SourcePart `json:"parts"`
	Trigger *TriggerForm `json:"trigger,omitempty"`
	// Text is a trigger as one statement, header and body: the other way to
	// edit it. It compiles as the only part, with Trigger nil.
	Text string `json:"text,omitempty"`
	// Stamp identifies the server version the source was built from; see
	// Stamp.
	Stamp string `json:"stamp"`
	// ReadOnly is set for system objects, legacy UDFs and triggers of an
	// unknown type: they are shown, not compiled.
	ReadOnly bool `json:"readOnly"`
}

// Routine returns the editable source of an object.
func (s *Schema) Routine(kind Kind, name string) (*Routine, error) {
	if !s.Has(kind, name) {
		return nil, fmt.Errorf("%w: %s %s", ErrNotFound, kind, name)
	}
	if err := s.hasBodies(kind, name); err != nil {
		return nil, err
	}
	r := &Routine{Kind: kind, Name: name}
	switch kind {
	case KindProcedure:
		p := s.procedure(name)
		r.ReadOnly = p.System
		r.Parts = []SourcePart{{Title: "Процедура", SQL: s.procedureScript(p)[0].SQL}}
	case KindFunction:
		f := s.function(name)
		r.ReadOnly = f.System || f.IsUDF()
		r.Parts = []SourcePart{{Title: "Функция", SQL: s.functionScript(f)[0].SQL}}
	case KindPackage:
		p := s.pkg(name)
		r.ReadOnly = p.System
		r.Parts = packageParts(p)
	case KindTrigger:
		r.Parts, r.Trigger, r.ReadOnly = s.triggerSource(s.trigger(name))
		if r.Trigger != nil {
			head, err := TriggerHeader(*r.Trigger)
			if err != nil {
				return nil, err
			}
			r.Text = head + r.Parts[0].SQL
		}
	case KindView:
		v := s.view(name)
		r.ReadOnly = v.System || v.Source == ""
		r.Parts = []SourcePart{{Title: "Представление", SQL: viewSource(v)}}
	default:
		return nil, fmt.Errorf("%w: %s", ErrNotEditable, kind)
	}
	r.Stamp = s.stamp(kind, name)
	return r, nil
}

// viewSource is the statement of a view for the editor: a column on each
// line, as adding one means a change here and in the query.
func viewSource(v *View) string {
	names := v.columns()
	for i, n := range names {
		names[i] = q(n)
	}
	return fmt.Sprintf("CREATE OR ALTER VIEW %s (\n  %s\n)\nAS\n%s", q(v.Name), strings.Join(names, ",\n  "), v.Source)
}

func (s *Schema) triggerSource(t *Trigger) ([]SourcePart, *TriggerForm, bool) {
	if len(t.Type.Events) == 0 && !t.Type.Any {
		return []SourcePart{{Title: "Тело", SQL: s.triggerScript(t)[0].SQL}}, nil, true
	}
	typ := t.Type
	if typ.Events == nil {
		typ.Events = []string{} // JSON [] for the frontend
	}
	form := &TriggerForm{Name: t.Name, Table: t.Table, Active: !t.Inactive, Type: typ, Position: t.Position, Security: t.Security}
	return []SourcePart{{Title: "Тело", SQL: t.Source}}, form, t.System
}

func packageParts(p *Package) []SourcePart {
	body := p.Body
	if body == "" {
		body = "BEGIN\nEND"
	}
	return []SourcePart{
		{Title: "Заголовок", SQL: fmt.Sprintf("CREATE OR ALTER PACKAGE %s\nAS\n%s", q(p.Name)+p.Security.line(), p.Header)},
		{Title: "Тело", SQL: fmt.Sprintf("RECREATE PACKAGE BODY %s\nAS\n%s", q(p.Name), body)},
	}
}

// TriggerHeader renders the statement head of a trigger, up to its body.
// The body (from AS on) follows on the next line.
func TriggerHeader(f TriggerForm) (string, error) {
	if strings.TrimSpace(f.Name) == "" {
		return "", errors.New("trigger name is empty")
	}
	if err := checkTrigger(f); err != nil {
		return "", err
	}
	if f.Security != "" && f.Security != Definer && f.Security != Invoker {
		return "", fmt.Errorf("unknown SQL SECURITY %q", f.Security)
	}
	t := f.Type
	var b strings.Builder
	b.WriteString("CREATE OR ALTER TRIGGER " + q(f.Name))
	if t.Kind == TriggerDML {
		b.WriteString(" FOR " + q(f.Table))
	}
	if f.Active {
		b.WriteString("\nACTIVE ")
	} else {
		b.WriteString("\nINACTIVE ")
	}
	b.WriteString(t.SQL() + " POSITION " + strconv.Itoa(f.Position) + f.Security.line() + "\n")
	return b.String(), nil
}

// checkTrigger tells what a trigger header lacks.
func checkTrigger(f TriggerForm) error {
	t := f.Type
	switch t.Kind {
	case TriggerDML:
		if f.Table == "" {
			return errors.New("a table trigger needs a table")
		}
		if len(t.Events) == 0 || len(t.Events) > 3 || t.Phase != "BEFORE" && t.Phase != "AFTER" {
			return errors.New("a table trigger needs BEFORE or AFTER and one to three events")
		}
	case TriggerDB:
		if len(t.Events) != 1 {
			return errors.New("a database trigger needs exactly one event")
		}
	case TriggerDDL:
		if !t.Any && len(t.Events) == 0 || t.Phase != "BEFORE" && t.Phase != "AFTER" {
			return errors.New("a DDL trigger needs BEFORE or AFTER and events")
		}
	}

	return nil
}

// stamp hashes what the cache knows of the object source; StampQuery
// computes the same from the server.
func (s *Schema) stamp(kind Kind, name string) string {
	switch kind {
	case KindProcedure:
		return hash(s.procedure(name).Source)
	case KindFunction:
		return hash(s.function(name).Source)
	case KindPackage:
		p := s.pkg(name)
		return hash(p.Header, p.Body)
	case KindView:
		v := s.view(name)
		return hash(append([]string{v.Source}, v.columns()...)...)
	default: // KindTrigger
		t := s.trigger(name)
		return hash(t.Source, t.Table, strconv.FormatInt(t.RawType, 10), strconv.Itoa(t.Position), strconv.FormatBool(t.Inactive))
	}
}

func hash(parts ...string) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write([]byte(p))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
}
