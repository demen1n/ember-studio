package script

import (
	"context"
	"errors"
	"slices"

	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// Outcome tells how a COMMIT without an answer ended.
type Outcome int

// Outcomes.
const (
	OutcomeUnknown Outcome = iota
	OutcomeSaved
	OutcomeNotSaved
)

// Checker finds out how a COMMIT that got no answer ended.
type Checker interface {
	// TxID returns the number of an open transaction.
	TxID(ctx context.Context, tx Tx) (int64, error)
	// Outcome looks on a new connection for what the transaction left.
	Outcome(ctx context.Context, txID int64, t Target) Outcome
}

// Results of a checked COMMIT.
var (
	errSaved = errors.New("связь прервалась во время COMMIT; проверено: изменения сохранены. " +
		"Остальные операторы не выполнены")
	errNotSaved = errors.New("связь прервалась во время COMMIT; проверено: изменения не сохранены")
)

const (
	noteUnknown  = "неизвестно, сохранён ли: связь прервалась во время COMMIT"
	noteChecking = "связь прервалась во время COMMIT, проверяется, сохранён ли"
	noteSaved    = "сохранён: связь прервалась во время COMMIT, но изменение есть в базе"
	noteNotSaved = "не сохранён: связь прервалась до завершения COMMIT, изменения в базе нет"
)

// Target is the object by which the outcome of a transaction is seen.
type Target struct {
	Kind meta.Kind
	Name string
	Op   string // CREATE, ALTER or DROP
	// Traceless is set for an ALTER that may leave no trace when saved.
	Traceless bool
}

var targetKinds = map[string]meta.Kind{
	"TABLE": meta.KindTable, "VIEW": meta.KindView, "PROCEDURE": meta.KindProcedure, "FUNCTION": meta.KindFunction,
	"TRIGGER": meta.KindTrigger, "PACKAGE": meta.KindPackage, "DOMAIN": meta.KindDomain, "INDEX": meta.KindIndex,
	"EXCEPTION": meta.KindException, "SEQUENCE": meta.KindGenerator, "GENERATOR": meta.KindGenerator, "ROLE": meta.KindRole,
}

// Decide compares the trace of the target with the ended transaction txID.
// Firebird stamps the rows of system tables with the transaction that wrote
// them, and what was rolled back leaves none.
func (t Target) Decide(tr meta.Trace, txID int64) Outcome {
	switch {
	case tr.Mine:
		if t.Op == "DROP" {
			return OutcomeUnknown
		}
		return OutcomeSaved
	case !tr.Found:
		switch t.Op {
		case "DROP":
			return OutcomeSaved
		case "CREATE":
			return OutcomeNotSaved
		}
		return OutcomeUnknown // renamed, or dropped by somebody
	case tr.Version > txID: // somebody wrote it later, over our trace
		return OutcomeUnknown
	case t.Traceless:
		return OutcomeUnknown
	default:
		return OutcomeNotSaved
	}
}

// targetOf finds the object of a DDL statement; ok is false when its
// outcome cannot be seen.
func targetOf(it Item) (t Target, ok bool) {
	kind, ok := targetKinds[it.Object]
	if !ok {
		return t, false
	}
	op, ok := targetOp(it.Op, kind)
	if !ok {
		return t, false
	}
	toks := meaningful(it.SQL)
	i := slices.IndexFunc(toks, func(t sqlparse.Token) bool { return t.Is(it.Object) }) + 1
	if kind == meta.KindPackage && i < len(toks) && toks[i].Is("BODY") {
		i++
		if op == "DROP" {
			op = "ALTER" // the package itself stays
		}
	}
	if i >= len(toks) || toks[i].Is("IF") { // IF [NOT] EXISTS may do nothing
		return t, false
	}
	if i+1 < len(toks) && toks[i+1].Text == "." { // a schema
		return t, false
	}
	name, ok := toks[i].Name()
	return Target{
		Kind: kind, Name: name, Op: op,
		Traceless: op == "ALTER" && kind == meta.KindTable && dropsConstraint(toks[i:]),
	}, ok
}

// targetOp reduces an operation to those of Target.
func targetOp(op string, kind meta.Kind) (string, bool) {
	switch op {
	case "CREATE", "RECREATE", "DROP":
		if op == "RECREATE" {
			op = "CREATE"
		}
		return op, true
	case "ALTER", "CREATE OR ALTER":
		if kind == meta.KindGenerator || kind == meta.KindRole {
			return "", false // ALTER SEQUENCE RESTART leaves no trace
		}
		if op == "CREATE OR ALTER" {
			op = "CREATE" // it may be a new one: not there means not saved
		}
		return op, true
	default:
		return "", false
	}
}

// dropsConstraint: ALTER TABLE DROP CONSTRAINT only deletes rows.
func dropsConstraint(toks []sqlparse.Token) bool {
	for i := 1; i < len(toks); i++ {
		if toks[i-1].Is("DROP") && toks[i].Is("CONSTRAINT") {
			return true
		}
	}
	return false
}

func meaningful(sql string) []sqlparse.Token {
	var out []sqlparse.Token
	for _, t := range sqlparse.Lex(sql) {
		if t.Kind != sqlparse.Space && t.Kind != sqlparse.Comment {
			out = append(out, t)
		}
	}
	return out
}

// TargetOf finds what shows the outcome of a transaction that ran the
// statements; ok is false when nothing does.
func TargetOf(stmts []string) (t Target, ok bool) {
	items := make([]Item, len(stmts))
	for i, st := range stmts {
		items[i] = classify(st)
	}
	return lastTarget(items)
}

// lastTarget picks the statement that shows the outcome of a transaction:
// the last DDL, as later ones may undo what earlier ones did.
func lastTarget(items []Item) (Target, bool) {
	var (
		last  Target
		found bool
	)
	for i := len(items) - 1; i >= 0; i-- {
		it := items[i]
		if !it.DDL || it.Op == "GRANT" || it.Op == "REVOKE" || it.Op == "COMMENT" {
			continue
		}
		t, ok := targetOf(it)
		switch {
		case !found && !ok:
			return Target{}, false
		case !found:
			last, found = t, true
			if t.Op != "DROP" {
				return last, true
			}
		case !ok || t.Kind == last.Kind && t.Name == last.Name:
			// Dropped, but maybe created in the same transaction: it is not
			// there in any case.
			return Target{}, false
		}
	}
	return last, found
}
