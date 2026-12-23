package ddl

import "strings"

// Actions on a whole table, from its menu in the editor.

// SwitchTriggers is the plan that turns triggers on or off.
func SwitchTriggers(names []string, active bool) Plan { return switchAll("TRIGGER", names, active) }

// SwitchIndices is the plan that turns indices on or off; turning one on
// builds it again.
func SwitchIndices(names []string, active bool) Plan { return switchAll("INDEX", names, active) }

func switchAll(what string, names []string, active bool) Plan {
	state := " INACTIVE"
	if active {
		state = " ACTIVE"
	}
	var p Plan
	for _, n := range names {
		p.add("ALTER " + what + " " + q(n) + state)
	}
	return p
}

// ClearTable is the plan that deletes all the rows of a table. triggers are
// the active ones that fire on a deletion, refs the tables with foreign keys
// to it.
func ClearTable(name string, triggers, refs []string) Plan {
	var p Plan
	p.danger("DELETE FROM "+q(name), "все строки таблицы "+name+" удаляются")
	if len(triggers) > 0 {
		p.warn("Для каждой строки сработают триггеры: " + strings.Join(triggers, ", "))
	}
	if len(refs) > 0 {
		p.warn("На таблицу ссылаются внешние ключи: " + strings.Join(refs, ", "))
	}
	return p
}
