package meta

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// ErrNoSource is returned for an object whose source is not in the database.
var ErrNoSource = errors.New("в базе нет исходного текста")

// Compiled is an object that the server keeps compiled, with the mark the
// server has on it.
type Compiled struct {
	Kind Kind   `json:"kind"`
	Name string `json:"name"`
	// Invalid is set when the server knows that the object does not
	// compile. It marks far from all: a procedure that calls another one
	// with the wrong number of parameters stays valid.
	Invalid bool `json:"invalid"`
	NoBody  bool `json:"noBody"` // a package without a body
}

// compiledSQL leaves out what a package holds (its own row tells), legacy
// UDFs and the triggers of constraints. A null flag means unknown.
const compiledSQL = `select 'procedure', trim(rdb$procedure_name), iif(rdb$valid_blr = 0, 1, 0), 0 from rdb$procedures
 where coalesce(rdb$system_flag, 0) = 0 and rdb$package_name is null
union all
select 'function', trim(rdb$function_name), iif(rdb$valid_blr = 0, 1, 0), 0 from rdb$functions
 where coalesce(rdb$system_flag, 0) = 0 and rdb$package_name is null and coalesce(rdb$legacy_flag, 0) = 0
union all
select 'package', trim(rdb$package_name), iif(rdb$valid_body_flag = 0, 1, 0), iif(rdb$package_body_source is null, 1, 0)
  from rdb$packages where coalesce(rdb$system_flag, 0) = 0
union all
select 'trigger', trim(rdb$trigger_name), iif(rdb$valid_blr = 0, 1, 0), 0 from rdb$triggers
 where coalesce(rdb$system_flag, 0) = 0
order by 1, 2`

// CompiledObjects lists the procedures, functions, packages and triggers of
// the user.
func CompiledObjects(ctx context.Context, q Querier) ([]Compiled, error) {
	out := []Compiled{}
	l := loader{q: q}
	err := l.each(ctx, compiledSQL, func(r *sql.Rows) error {
		var (
			c               Compiled
			invalid, noBody int
		)
		if err := r.Scan(&c.Kind, &c.Name, &invalid, &noBody); err != nil {
			return err
		}
		c.Invalid, c.NoBody = invalid == 1, noBody == 1
		out = append(out, c)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("compiled objects: %w", err)
	}
	return out, nil
}

// Recompile returns the statement that compiles an object again as it is,
// and the stamp of its source. Of a package only the body is compiled: a
// new header would touch everything that uses it.
func (s *Schema) Recompile(kind Kind, name string) (sql, stamp string, err error) {
	r, err := s.Routine(kind, name)
	if err != nil {
		return "", "", err
	}
	if r.ReadOnly {
		return "", "", fmt.Errorf("%w: %s %s", ErrNotEditable, kind, name)
	}
	if !s.hasSource(kind, name) {
		return "", "", ErrNoSource
	}
	if kind == KindTrigger {
		return r.Text, r.Stamp, nil
	}
	return r.Parts[len(r.Parts)-1].SQL, r.Stamp, nil
}

// hasSource tells whether the body of an object that exists is known.
func (s *Schema) hasSource(kind Kind, name string) bool {
	var source string
	switch kind {
	case KindProcedure:
		source = s.procedure(name).Source
	case KindFunction:
		source = s.function(name).Source
	case KindPackage:
		source = s.pkg(name).Body
	case KindTrigger:
		source = s.trigger(name).Source
	case KindView:
		source = s.view(name).Source
	}
	return strings.TrimSpace(source) != ""
}
