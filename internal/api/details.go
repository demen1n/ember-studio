package api

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
)

// FieldRow is a column in the table card.
type FieldRow struct {
	Position    int    `json:"position"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Domain      string `json:"domain"`
	NotNull     bool   `json:"notNull"`
	Default     string `json:"default"`
	Computed    string `json:"computed"`
	Identity    string `json:"identity"`
	Collation   string `json:"collation"`
	Description string `json:"description"`
}

// KeyRow is a PK, UNIQUE, FK or CHECK constraint.
type KeyRow struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Fields   string `json:"fields"`
	Ref      string `json:"ref"` // FK target, e.g. CUSTOMER (ID)
	OnUpdate string `json:"onUpdate"`
	OnDelete string `json:"onDelete"`
	Check    string `json:"check"`
	Index    string `json:"index"`
}

// IndexRow is an index of the table.
type IndexRow struct {
	Name        string   `json:"name"`
	Unique      bool     `json:"unique"`
	Descending  bool     `json:"descending"`
	Active      bool     `json:"active"`
	Fields      string   `json:"fields"` // columns or COMPUTED BY expression
	Condition   string   `json:"condition"`
	Constraint  string   `json:"constraint"`
	Description string   `json:"description"`
	Statistics  *float64 `json:"statistics,omitempty"` // selectivity, nil if never computed
}

// TriggerRow is a trigger of the table.
type TriggerRow struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	Phase       string   `json:"phase"`  // BEFORE or AFTER
	Events      []string `json:"events"` // INSERT, UPDATE, DELETE
	Position    int      `json:"position"`
	Active      bool     `json:"active"`
	Description string   `json:"description"`
}

// RelationDetails is the card of a table or view.
type RelationDetails struct {
	Kind        string       `json:"kind"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Fields      []FieldRow   `json:"fields"`
	Keys        []KeyRow     `json:"keys"`
	Indices     []IndexRow   `json:"indices"`
	Triggers    []TriggerRow `json:"triggers"`
}

// RelationDetails returns the card of a table or view from the cache.
func (a *App) RelationDetails(connID, kind, name string) (_ RelationDetails, err error) {
	sp := a.op("meta.details", connID, "kind", kind)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.schema(connID, false)
	if err != nil {
		return RelationDetails{}, err
	}

	d := RelationDetails{Kind: kind, Name: name}
	switch meta.Kind(kind) {
	case meta.KindTable:
		t, ok := s.Table(name)
		if !ok {
			return RelationDetails{}, fmt.Errorf("%w: table %s", meta.ErrNotFound, name)
		}
		d.Description = t.Description
		d.Fields = fieldRows(s, t.Fields)
		d.Keys = keyRows(t.Constraints)
		d.Indices = indexRows(s.TableIndices(name))
	case meta.KindView:
		v, ok := s.View(name)
		if !ok {
			return RelationDetails{}, fmt.Errorf("%w: view %s", meta.ErrNotFound, name)
		}
		d.Description = v.Description
		d.Fields = fieldRows(s, v.Fields)
	default:
		return RelationDetails{}, fmt.Errorf("%s %s has no fields", kind, name)
	}
	d.Triggers = triggerRows(userTriggers(s.TableTriggers(name)))
	return d, nil
}

func fieldRows(s *meta.Schema, fields []*meta.Field) []FieldRow {
	out := make([]FieldRow, 0, len(fields))
	for _, f := range fields {
		row := FieldRow{
			Position:    f.Position + 1,
			Name:        f.Name,
			Type:        s.TypeSQL(f.Type),
			Domain:      f.Domain,
			NotNull:     f.NotNull,
			Default:     f.Default,
			Computed:    f.Computed,
			Collation:   f.Type.Collation,
			Description: f.Description,
		}
		if id := f.Identity; id != nil {
			row.Identity = "BY DEFAULT"
			if id.Always {
				row.Identity = "ALWAYS"
			}
			row.Identity += " START " + strconv.FormatInt(id.Start, 10)
		}
		out = append(out, row)
	}
	return out
}

func keyRows(cs []*meta.Constraint) []KeyRow {
	out := make([]KeyRow, 0, len(cs))
	for _, c := range cs {
		row := KeyRow{
			Name:     c.Name,
			Kind:     string(c.Kind),
			Fields:   strings.Join(c.Fields, ", "),
			OnUpdate: c.OnUpdate,
			OnDelete: c.OnDelete,
			Check:    c.Check,
			Index:    c.Index,
		}
		if c.Kind == meta.ForeignKey {
			row.Ref = c.RefTable + " (" + strings.Join(c.RefFields, ", ") + ")"
		}
		out = append(out, row)
	}
	return out
}

func indexRows(list []*meta.Index) []IndexRow {
	out := make([]IndexRow, 0, len(list))
	for _, ix := range list {
		fields := strings.Join(ix.Fields, ", ")
		if ix.Expression != "" {
			fields = "COMPUTED BY " + ix.Expression
		}
		out = append(out, IndexRow{
			Name:        ix.Name,
			Unique:      ix.Unique,
			Descending:  ix.Descending,
			Active:      !ix.Inactive,
			Fields:      fields,
			Condition:   ix.Condition,
			Constraint:  ix.Constraint,
			Description: ix.Description,
			Statistics:  ix.Statistics,
		})
	}
	return out
}

// userTriggers leaves out those the server made, for WITH CHECK OPTION.
func userTriggers(list []*meta.Trigger) []*meta.Trigger {
	return slices.DeleteFunc(slices.Clone(list), func(t *meta.Trigger) bool { return t.System })
}

func triggerRows(list []*meta.Trigger) []TriggerRow {
	out := make([]TriggerRow, 0, len(list))
	for _, t := range list {
		out = append(out, TriggerRow{
			Name: t.Name, Type: t.Type.SQL(), Phase: t.Type.Phase, Events: append([]string{}, t.Type.Events...),
			Position: t.Position, Active: !t.Inactive, Description: t.Description,
		})
	}
	return out
}
