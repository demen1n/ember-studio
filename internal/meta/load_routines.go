package meta

import (
	"context"
	"database/sql"
	"strings"
)

// RDB$PARAMETER_MECHANISM / RDB$ARGUMENT_MECHANISM of TYPE OF parameters.
const mechanismTypeOf = 1

// RDB$PARAMETER_TYPE values.
const paramOutput = 1

// paramRow is the part of a parameter row shared by procedures and functions.
type paramRow struct {
	name, source       sql.NullString
	notNull, mechanism sql.NullInt64
	def, desc          sql.NullString
	relName, fieldName sql.NullString
}

func (l *loader) param(p paramRow) *Param {
	out := &Param{
		Name:        p.name.String,
		NotNull:     p.notNull.Int64 == 1,
		Default:     stripDefault(p.def.String),
		Description: p.desc.String,
		TypeOf:      p.mechanism.Int64 == mechanismTypeOf,
		TypeOfTable: p.relName.String,
		TypeOfField: p.fieldName.String,
	}
	if src, ok := l.fields[p.source.String]; ok {
		out.Type = l.dataType(src, sql.NullInt64{})
		if !isImplicitDomain(src.name) {
			out.Domain = src.name
		}
	}
	return out
}

// routineKey identifies a routine: packaged routines share names across packages.
type routineKey struct{ pkg, name string }

func (l *loader) loadProcedures(ctx context.Context, s *Schema) error {
	all := map[routineKey]*Procedure{}

	err := l.each(ctx, `select trim(rdb$procedure_name), trim(rdb$package_name), coalesce(rdb$procedure_type, 0),
       rdb$procedure_source, rdb$description, coalesce(rdb$system_flag, 0), coalesce(rdb$private_flag, 0)
  from rdb$procedures`, func(r *sql.Rows) error {
		var (
			p                  Procedure
			pkg                sql.NullString
			kind, sys, private int64
			src, desc          sql.NullString
		)
		if err := r.Scan(&p.Name, &pkg, &kind, &src, &desc, &sys, &private); err != nil {
			return err
		}
		p.Private = private != 0
		p.Package = pkg.String
		p.Kind = ProcedureKind(kind)
		p.Source = strings.TrimSpace(src.String)
		p.Description = desc.String
		p.System = sys != 0

		all[routineKey{p.Package, p.Name}] = &p
		if p.Package == "" {
			s.Procedures = append(s.Procedures, &p)
		} else {
			l.pkgProcs = append(l.pkgProcs, &p)
		}
		return nil
	})
	if err != nil {
		return err
	}

	return l.each(ctx, `select trim(rdb$procedure_name), trim(rdb$package_name), trim(rdb$parameter_name),
       coalesce(rdb$parameter_type, 0), trim(rdb$field_source), rdb$null_flag, rdb$default_source,
       rdb$parameter_mechanism, trim(rdb$relation_name), trim(rdb$field_name), rdb$description
  from rdb$procedure_parameters
 order by rdb$procedure_name, rdb$package_name, rdb$parameter_type, rdb$parameter_number`, func(r *sql.Rows) error {
		var (
			proc string
			pkg  sql.NullString
			typ  int64
			p    paramRow
		)
		err := r.Scan(&proc, &pkg, &p.name, &typ, &p.source, &p.notNull, &p.def,
			&p.mechanism, &p.relName, &p.fieldName, &p.desc)
		if err != nil {
			return err
		}
		owner, ok := all[routineKey{pkg.String, proc}]
		if !ok {
			return nil
		}
		if typ == paramOutput {
			owner.Outputs = append(owner.Outputs, l.param(p))
		} else {
			owner.Inputs = append(owner.Inputs, l.param(p))
		}
		return nil
	})
}

func (l *loader) loadFunctions(ctx context.Context, s *Schema) error {
	all := map[routineKey]*Function{}
	returnArg := map[routineKey]int64{}

	err := l.each(ctx, `select trim(rdb$function_name), trim(rdb$package_name), rdb$function_source,
       coalesce(rdb$return_argument, 0), coalesce(rdb$deterministic_flag, 0), trim(rdb$module_name),
       trim(rdb$entrypoint), rdb$description, coalesce(rdb$system_flag, 0), coalesce(rdb$private_flag, 0)
  from rdb$functions`, func(r *sql.Rows) error {
		var (
			f                              Function
			pkg, src, mod, entry           sql.NullString
			desc                           sql.NullString
			ret, deterministic, s, private int64
		)
		if err := r.Scan(&f.Name, &pkg, &src, &ret, &deterministic, &mod, &entry, &desc, &s, &private); err != nil {
			return err
		}
		f.Private = private != 0
		f.Package = pkg.String
		f.Source = strings.TrimSpace(src.String)
		f.Deterministic = deterministic == 1
		f.Module = mod.String
		f.Entrypoint = entry.String
		f.Description = desc.String
		f.System = s != 0

		key := routineKey{f.Package, f.Name}
		all[key] = &f
		returnArg[key] = ret
		return nil
	})
	if err != nil {
		return err
	}
	for key, f := range all {
		if key.pkg == "" {
			s.Functions = append(s.Functions, f)
		} else {
			l.pkgFuncs = append(l.pkgFuncs, f)
		}
	}

	return l.each(ctx, `select trim(rdb$function_name), trim(rdb$package_name), trim(rdb$argument_name),
       coalesce(rdb$argument_position, 0), trim(rdb$field_source), rdb$null_flag, rdb$default_source,
       rdb$argument_mechanism, trim(rdb$relation_name), trim(rdb$field_name), rdb$description
  from rdb$function_arguments
 order by rdb$function_name, rdb$package_name, rdb$argument_position`, func(r *sql.Rows) error {
		var (
			fn  string
			pkg sql.NullString
			pos int64
			p   paramRow
		)
		err := r.Scan(&fn, &pkg, &p.name, &pos, &p.source, &p.notNull, &p.def,
			&p.mechanism, &p.relName, &p.fieldName, &p.desc)
		if err != nil {
			return err
		}
		key := routineKey{pkg.String, fn}
		owner, ok := all[key]
		if !ok {
			return nil
		}
		if pos == returnArg[key] {
			owner.Returns = l.param(p)
			return nil
		}
		owner.Inputs = append(owner.Inputs, l.param(p))
		return nil
	})
}

func (l *loader) loadPackages(ctx context.Context, s *Schema) error {
	return l.each(ctx, `select trim(rdb$package_name), rdb$package_header_source, rdb$package_body_source,
       rdb$description, coalesce(rdb$system_flag, 0)
  from rdb$packages`, func(r *sql.Rows) error {
		var (
			p                Package
			head, body, desc sql.NullString
			sys              int64
		)
		if err := r.Scan(&p.Name, &head, &body, &desc, &sys); err != nil {
			return err
		}
		p.Header = strings.TrimSpace(head.String)
		p.Body = strings.TrimSpace(body.String)
		p.Description = desc.String
		p.System = sys != 0
		s.Packages = append(s.Packages, &p)
		return nil
	})
}

// attachPackageMembers gives each package its procedures and functions.
func (l *loader) attachPackageMembers(_ context.Context, s *Schema) error {
	byName := make(map[string]*Package, len(s.Packages))
	for _, p := range s.Packages {
		byName[p.Name] = p
	}
	for _, p := range l.pkgProcs {
		if pkg, ok := byName[p.Package]; ok {
			pkg.Procedures = append(pkg.Procedures, p)
		}
	}
	for _, f := range l.pkgFuncs {
		if pkg, ok := byName[f.Package]; ok {
			pkg.Functions = append(pkg.Functions, f)
		}
	}
	return nil
}
