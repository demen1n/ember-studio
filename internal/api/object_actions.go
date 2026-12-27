package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/ddl"
	"github.com/demen1n/ember-studio/internal/fbtypes"
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// ObjectCard is what the tab of a generator, exception, index, domain or
// role shows above its DDL. Fields of other kinds are empty.
type ObjectCard struct {
	System bool `json:"system"`

	Value      string `json:"value"`      // of a generator now; a text, as it may not fit a JS number
	ValueError string `json:"valueError"` // why it was not read
	Message    string `json:"message"`    // of an exception

	Table      string   `json:"table"` // of an index
	Active     bool     `json:"active"`
	Constraint string   `json:"constraint"` // which the index serves: it cannot be turned off
	Statistics *float64 `json:"statistics"`
}

// ObjectCard reads the card of an object; only the value of a generator
// comes from the server, the rest from the metadata cache.
func (a *App) ObjectCard(connID, kind, name string) (_ ObjectCard, err error) {
	sp := a.op("object.card", connID, "kind", kind)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.schema(connID, false)
	if err != nil {
		return ObjectCard{}, err
	}
	if !s.Has(meta.Kind(kind), name) {
		return ObjectCard{}, fmt.Errorf("%w: %s %s", meta.ErrNotFound, kind, name)
	}
	var c ObjectCard
	if g, ok := s.Generator(name); ok && meta.Kind(kind) == meta.KindGenerator {
		c.System = g.System
		c.Value, err = a.generatorValue(connID, name)
		if err != nil {
			c.ValueError = sqlError(err, "", true).Message
		}
		return c, nil
	}
	if e, ok := s.Exception(name); ok && meta.Kind(kind) == meta.KindException {
		c.System, c.Message = e.System, e.Message
	}
	if ix, ok := s.Index(name); ok && meta.Kind(kind) == meta.KindIndex {
		c.System, c.Table, c.Active, c.Constraint, c.Statistics = ix.System, ix.Table, !ix.Inactive, ix.Constraint, ix.Statistics
	}
	return c, nil
}

func (a *App) generatorValue(connID, name string) (string, error) {
	var v int64
	err := a.readOnly(connID, func(ctx context.Context, tx *sql.Tx, _ *session) error {
		return tx.QueryRowContext(ctx, "select gen_id("+fbtypes.QuoteIdent(name)+", 0) from rdb$database").Scan(&v)
	})
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(v, 10), nil
}

// ObjectPlan is the script of an action, for the preview.
type ObjectPlan struct {
	Plan   ddl.Plan `json:"plan"`
	Script string   `json:"script"`
}

// Actions of PlanObject.
const (
	actionValue      = "value"   // of a generator
	actionMessage    = "message" // of an exception
	actionOn         = "on"      // a trigger or an index
	actionOff        = "off"
	actionStatistics = "statistics" // of an index, a table or, without a name, the database
)

// PlanObject returns the script of an action on an object. value is the new
// value of a generator or the text of an exception.
func (a *App) PlanObject(connID, kind, name, action, value string) (_ ObjectPlan, err error) {
	sp := a.op("object.plan", connID, "kind", kind, "action", action)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.schema(connID, false)
	if err != nil {
		return ObjectPlan{}, err
	}
	p, err := objectPlan(s, meta.Kind(kind), name, action, value)
	if err != nil {
		return ObjectPlan{}, err
	}
	return a.preview(connID, p)
}

// preview blocks a plan on a read-only connection.
func (a *App) preview(connID string, p ddl.Plan) (ObjectPlan, error) {
	sess, err := a.session(connID)
	if err != nil {
		return ObjectPlan{}, err
	}
	if sess.conn.ReadOnly() {
		p.Blocked = append(p.Blocked, "подключение только для чтения")
	}
	return ObjectPlan{Plan: listed(p), Script: p.Script()}, nil
}

func objectPlan(s *meta.Schema, kind meta.Kind, name, action, value string) (ddl.Plan, error) {
	if (name != "" || kind != meta.KindIndex) && !s.Has(kind, name) {
		return ddl.Plan{}, fmt.Errorf("%w: %s %s", meta.ErrNotFound, kind, name)
	}
	switch action {
	case actionValue:
		if kind == meta.KindGenerator {
			n, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
			if err != nil {
				return ddl.Plan{}, fmt.Errorf("нужно целое число: %q", value)
			}
			return ddl.SetGenerator(name, n), nil
		}
	case actionMessage:
		if kind == meta.KindException {
			return ddl.SetMessage(name, value), nil
		}
	case actionOn, actionOff:
		return switchPlan(s, kind, name, action == actionOn)
	case actionStatistics:
		if kind == meta.KindIndex || kind == meta.KindTable {
			return ddl.Statistics(countable(s, kind, name)), nil
		}
	}
	return ddl.Plan{}, unsupportedAction(kind, action)
}

func unsupportedAction(kind meta.Kind, action string) error {
	return fmt.Errorf("action %q on %s: %w", action, kind, errors.ErrUnsupported)
}

// switchPlan turns a trigger or an index on or off.
func switchPlan(s *meta.Schema, kind meta.Kind, name string, on bool) (ddl.Plan, error) {
	if kind == meta.KindTrigger {
		return ddl.SwitchTriggers([]string{name}, on), nil
	}
	ix, ok := s.Index(name)
	if kind != meta.KindIndex || !ok {
		return ddl.Plan{}, unsupportedAction(kind, "switch")
	}
	p := ddl.SwitchIndices([]string{name}, on)
	if ix.Constraint != "" && !on {
		p.Blocked = append(p.Blocked, "индекс ограничения "+ix.Constraint+" отключить нельзя")
	}
	return p, nil
}

// countable lists the active user indices: one, those of a table or, without
// a name, all of them.
func countable(s *meta.Schema, kind meta.Kind, name string) []string {
	var out []string
	for _, ix := range s.Indices {
		mine := name == "" || kind == meta.KindIndex && ix.Name == name || kind == meta.KindTable && ix.Table == name
		if mine && !ix.System && !ix.Inactive {
			out = append(out, ix.Name)
		}
	}
	return out
}

// GrantInput is what the dialog of a new grant holds.
type GrantInput struct {
	Kind       string   `json:"kind"` // of the grantee
	Grantee    string   `json:"grantee"`
	Privileges []string `json:"privileges"`
	Option     bool     `json:"option"` // WITH GRANT OPTION, for a role WITH ADMIN OPTION
}

// PlanGrant returns the GRANT of privileges on an object.
func (a *App) PlanGrant(connID, kind, name string, in GrantInput) (_ ObjectPlan, err error) {
	sp := a.op("grant.plan", connID, "kind", kind)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.schema(connID, false)
	if err != nil {
		return ObjectPlan{}, err
	}
	grants, err := newGrants(s, meta.Kind(kind), name, in)
	if err != nil {
		return ObjectPlan{}, err
	}
	return a.preview(connID, ddl.Statements(meta.GrantScript(grants)))
}

func newGrants(s *meta.Schema, kind meta.Kind, name string, in GrantInput) ([]meta.Grant, error) {
	grantee := granteeName(s, meta.Kind(in.Kind), in.Grantee)
	if grantee == "" {
		return nil, errors.New("не указано, кому выдать права")
	}
	if len(in.Privileges) == 0 {
		return nil, errors.New("не выбрано ни одного права")
	}
	allowed := meta.PrivilegesOn(kind)
	var out []meta.Grant
	for _, p := range allowed { // in their usual order
		if slices.Contains(in.Privileges, p) {
			out = append(out, meta.Grant{
				GranteeKind: meta.Kind(in.Kind), Grantee: grantee, ObjectKind: kind, Object: name, Privilege: p, Option: in.Option,
			})
		}
	}
	if len(out) != len(in.Privileges) {
		return nil, fmt.Errorf("privileges %v on %s: %w", in.Privileges, kind, errors.ErrUnsupported)
	}
	return out, nil
}

// granteeName reads a name as SQL does: ivan is IVAN, "ivan" is as it is.
// The name of an object there is, and what is not an identifier, stay too.
func granteeName(s *meta.Schema, kind meta.Kind, typed string) string {
	typed = strings.TrimSpace(typed)
	if s.Has(kind, typed) {
		return typed
	}
	if toks := sqlparse.Lex(typed); len(toks) == 1 {
		if name, ok := toks[0].Name(); ok {
			return name
		}
	}
	return typed
}

// PlanRevoke returns the REVOKE of a row of Grants: all that a grantee has
// on an object with or without the grant option.
func (a *App) PlanRevoke(connID, kind, name, granteeKind, grantee string, option bool) (_ ObjectPlan, err error) {
	sp := a.op("grant.revoke", connID, "kind", kind)
	defer func() { sp.End(err, errAttrs) }()
	s, err := a.schema(connID, false)
	if err != nil {
		return ObjectPlan{}, err
	}
	var (
		grants []meta.Grant
		me     string
	)
	err = a.readOnly(connID, func(ctx context.Context, tx *sql.Tx, _ *session) (err error) {
		if err := tx.QueryRowContext(ctx, "select trim(current_user) from rdb$database").Scan(&me); err != nil {
			return err
		}
		grants, err = s.GrantsOn(ctx, tx, meta.Kind(kind), name)
		return err
	})
	if err != nil {
		return ObjectPlan{}, err
	}
	grants = slices.DeleteFunc(grants, func(g meta.Grant) bool {
		return string(g.GranteeKind) != granteeKind || g.Grantee != grantee || g.Option != option
	})
	return a.preview(connID, ddl.Statements(revokes(grants, me)))
}

// revokes takes privileges back in the name of those who granted them: the
// server refuses to revoke what somebody else granted.
func revokes(grants []meta.Grant, me string) []string {
	var out []string
	for _, by := range grantors(grants) {
		mine := slices.DeleteFunc(slices.Clone(grants), func(g meta.Grant) bool { return g.Grantor != by })
		for _, sql := range meta.RevokeScript(mine) {
			if by != me {
				sql += " GRANTED BY " + fbtypes.QuoteIdent(by)
			}
			out = append(out, sql)
		}
	}
	return out
}
