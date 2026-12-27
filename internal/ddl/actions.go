package ddl

import (
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/fbtypes"
)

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

// SetGenerator is the plan that gives a generator its current value: the
// next one is that plus the increment. ALTER SEQUENCE ... RESTART WITH is not
// used: what it sets differs between Firebird 3 and 4.
func SetGenerator(name string, value int64) Plan {
	var p Plan
	p.add("SET GENERATOR " + q(name) + " TO " + strconv.FormatInt(value, 10))
	return p
}

// SetMessage is the plan that changes the text of an exception.
func SetMessage(name, message string) Plan {
	var p Plan
	p.add("ALTER EXCEPTION " + q(name) + " " + fbtypes.QuoteString(message))
	return p
}

// Statistics is the plan that computes the selectivity of indices anew, each
// in a transaction of its own: a stop keeps what is done.
func Statistics(indices []string) Plan {
	p := Plan{Steps: true}
	for _, n := range indices {
		p.add("SET STATISTICS INDEX " + q(n))
	}
	return p
}

// Statements is the plan of ready statements.
func Statements(list []string) Plan {
	var p Plan
	for _, sql := range list {
		p.add(sql)
	}
	return p
}
