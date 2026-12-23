package api

import (
	"errors"
	"fmt"
	"slices"

	"github.com/demen1n/ember-studio/internal/ddl"
	"github.com/demen1n/ember-studio/internal/meta"
)

// Actions of the menu of a table.
const (
	actionTriggersOff = "triggersOff"
	actionTriggersOn  = "triggersOn"
	actionIndicesOff  = "indicesOff"
	actionIndicesOn   = "indicesOn"
	actionClear       = "clear"
)

// PlanTableAction returns the script of a menu action on a user table:
// triggersOff, triggersOn, indicesOff, indicesOn or clear. The metadata are
// re-read first; objects already in the wanted state are left out.
func (a *App) PlanTableAction(connID, name, action string) (_ TablePlan, err error) {
	sp := a.op("table.action", connID, "action", action)
	defer func() { sp.End(err, errAttrs) }()
	sess, err := a.session(connID)
	if err != nil {
		return TablePlan{}, err
	}
	s, err := a.schema(connID, true)
	if err != nil {
		return TablePlan{}, err
	}
	if t, ok := s.Table(name); !ok || t.System {
		return TablePlan{}, fmt.Errorf("%s: %w", name, ErrNotTable)
	}
	p, err := actionPlan(s, name, action)
	if err != nil {
		return TablePlan{}, err
	}
	if sess.conn.ReadOnly() {
		p.Blocked = append(p.Blocked, "подключение только для чтения")
	}
	return TablePlan{Plan: listed(p), Script: p.Script()}, nil
}

func actionPlan(s *meta.Schema, table, action string) (ddl.Plan, error) {
	switch action {
	case actionTriggersOff, actionTriggersOn:
		on := action == actionTriggersOn
		return ddl.SwitchTriggers(triggersToSwitch(s, table, on), on), nil
	case actionIndicesOff, actionIndicesOn:
		on := action == actionIndicesOn
		names, kept := indicesToSwitch(s, table, on)
		p := ddl.SwitchIndices(names, on)
		if kept > 0 {
			p.Warnings = append(p.Warnings, fmt.Sprintf("Индексы ключей (PRIMARY KEY, UNIQUE, FOREIGN KEY) отключить нельзя, они остаются: %d", kept))
		}
		return p, nil
	case actionClear:
		return ddl.ClearTable(table, deleteTriggers(s, table), references(s, table)), nil
	default:
		return ddl.Plan{}, fmt.Errorf("table action %q: %w", action, errors.ErrUnsupported)
	}
}

func triggersToSwitch(s *meta.Schema, table string, on bool) []string {
	var out []string
	for _, t := range s.TableTriggers(table) {
		if !t.System && t.Inactive == on {
			out = append(out, t.Name)
		}
	}
	return out
}

// indicesToSwitch also counts the indices of constraints that cannot be
// turned off.
func indicesToSwitch(s *meta.Schema, table string, on bool) (names []string, kept int) {
	for _, ix := range s.TableIndices(table) {
		switch {
		case ix.System || ix.Inactive != on:
		case ix.Constraint != "" && !on:
			kept++
		default:
			names = append(names, ix.Name)
		}
	}
	return names, kept
}

func deleteTriggers(s *meta.Schema, table string) []string {
	var out []string
	for _, t := range s.TableTriggers(table) {
		if !t.System && !t.Inactive && slices.Contains(t.Type.Events, "DELETE") {
			out = append(out, t.Name)
		}
	}
	return out
}

// references lists the foreign keys to a table with what they do on a
// deletion.
func references(s *meta.Schema, table string) []string {
	var out []string
	for _, t := range s.Tables {
		for _, c := range t.Constraints {
			if c.Kind == meta.ForeignKey && c.RefTable == table {
				out = append(out, fmt.Sprintf("%s.%s (ON DELETE %s)", t.Name, c.Name, c.OnDelete))
			}
		}
	}
	return out
}
