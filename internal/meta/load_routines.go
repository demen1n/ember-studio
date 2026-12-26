package meta

import (
	"context"
	"database/sql"
)

// RDB$PARAMETER_MECHANISM / RDB$ARGUMENT_MECHANISM of TYPE OF parameters.
const mechanismTypeOf = 1

// RDB$PARAMETER_TYPE values.
const paramOutput = 1

// paramRow is the part of a parameter row shared by procedures and functions.
type paramRow struct {
	name, source       sql.NullString
	notNull, mechanism sql.NullInt64
	def, desc          blobText
	relName, fieldName sql.NullString
}

func (l *loader) param(p paramRow) *Param {
	out := &Param{
		Name:        p.name.String,
		NotNull:     p.notNull.Int64 == 1,
		Default:     stripDefault(p.def.String()),
		Description: p.desc.String(),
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
       `+l.body("rdb$procedure_source", sourceChars)+`, `+l.text("rdb$description", shortChars)+`,
       coalesce(rdb$system_flag, 0), coalesce(rdb$private_flag, 0), `+l.security()+`
  from rdb$procedures`, func(r *sql.Rows) error {
		var (
			p                  Procedure
			pkg                sql.NullString
			kind, sys, private int64
			src, desc          blobText
			definer            sql.NullBool
		)
		if err := r.Scan(&p.Name, &pkg, &kind, &src.short, &src.long, &desc.short, &desc.long, &sys, &private, &definer); err != nil {
			return err
		}
		p.Private = private != 0
		p.Security = securityOf(definer)
		p.Package = pkg.String
		p.Kind = ProcedureKind(kind)
		p.Source = src.trimmed()
		p.Description = desc.String()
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
       coalesce(rdb$parameter_type, 0), trim(rdb$field_source), rdb$null_flag,
       `+l.text("rdb$default_source", shortChars)+`, rdb$parameter_mechanism, trim(rdb$relation_name),
       trim(rdb$field_name), `+l.text("rdb$description", shortChars)+`
  from rdb$procedure_parameters
 order by rdb$procedure_name, rdb$package_name, rdb$parameter_type, rdb$parameter_number`, func(r *sql.Rows) error {
		var (
			proc string
			pkg  sql.NullString
			typ  int64
			p    paramRow
		)
		err := r.Scan(&proc, &pkg, &p.name, &typ, &p.source, &p.notNull, &p.def.short, &p.def.long,
			&p.mechanism, &p.relName, &p.fieldName, &p.desc.short, &p.desc.long)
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

	err := l.each(ctx, `select trim(rdb$function_name), trim(rdb$package_name),
       `+l.body("rdb$function_source", sourceChars)+`,
       coalesce(rdb$return_argument, 0), coalesce(rdb$deterministic_flag, 0), trim(rdb$module_name),
       trim(rdb$entrypoint), `+l.text("rdb$description", shortChars)+`, coalesce(rdb$system_flag, 0), coalesce(rdb$private_flag, 0),
       `+l.security()+`
  from rdb$functions`, func(r *sql.Rows) error {
		var (
			f                              Function
			pkg, mod, entry                sql.NullString
			src, desc                      blobText
			ret, deterministic, s, private int64
			definer                        sql.NullBool
		)
		if err := r.Scan(&f.Name, &pkg, &src.short, &src.long, &ret, &deterministic, &mod, &entry,
			&desc.short, &desc.long, &s, &private, &definer); err != nil {
			return err
		}
		f.Private = private != 0
		f.Security = securityOf(definer)
		f.Package = pkg.String
		f.Source = src.trimmed()
		f.Deterministic = deterministic == 1
		f.Module = mod.String
		f.Entrypoint = entry.String
		f.Description = desc.String()
		f.System = s != 0

		key := routineKey{f.Package, f.Name}
		all[key] = &f
		returnArg[key] = ret
		if f.IsUDF() {
			f.ReturnArg = int(ret)
		}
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
       coalesce(rdb$argument_position, 0), trim(rdb$field_source), rdb$null_flag,
       `+l.text("rdb$default_source", shortChars)+`, rdb$argument_mechanism, trim(rdb$relation_name),
       trim(rdb$field_name), `+l.text("rdb$description", shortChars)+`,
       coalesce(rdb$mechanism, 0), coalesce(rdb$field_type, 0), coalesce(rdb$field_sub_type, 0),
       coalesce(rdb$field_length, 0), coalesce(rdb$character_length, 0), coalesce(rdb$field_precision, 0),
       coalesce(rdb$field_scale, 0), rdb$character_set_id
  from rdb$function_arguments
 order by rdb$function_name, rdb$package_name, rdb$argument_position`, func(r *sql.Rows) error {
		var (
			fn   string
			pkg  sql.NullString
			pos  int64
			p    paramRow
			mech int64
			udf  fieldSource // type of a UDF argument, kept in the row itself
		)
		err := r.Scan(&fn, &pkg, &p.name, &pos, &p.source, &p.notNull, &p.def.short, &p.def.long,
			&p.mechanism, &p.relName, &p.fieldName, &p.desc.short, &p.desc.long,
			&mech, &udf.typ.Code, &udf.typ.SubType, &udf.typ.Length, &udf.typ.CharLength, &udf.typ.Precision,
			&udf.typ.Scale, &udf.charsetID)
		if err != nil {
			return err
		}
		udf.typ = udf.typ.Canonical()
		key := routineKey{pkg.String, fn}
		owner, ok := all[key]
		if !ok {
			return nil
		}
		arg := l.param(p)
		if owner.IsUDF() {
			arg.Type, arg.Mechanism = l.dataType(&udf, sql.NullInt64{}), Mechanism(mech)
		}
		if pos == returnArg[key] {
			owner.Returns = arg
			return nil
		}
		owner.Inputs = append(owner.Inputs, arg)
		return nil
	})
}

func (l *loader) loadPackages(ctx context.Context, s *Schema) error {
	return l.each(ctx, `select trim(rdb$package_name),
       `+l.body("rdb$package_header_source", packageChars)+`,
       `+l.body("rdb$package_body_source", packageChars)+`,
       `+l.text("rdb$description", shortChars)+`, coalesce(rdb$system_flag, 0), `+l.security()+`
  from rdb$packages`, func(r *sql.Rows) error {
		var (
			p                Package
			head, body, desc blobText
			sys              int64
			definer          sql.NullBool
		)
		if err := r.Scan(&p.Name, &head.short, &head.long, &body.short, &body.long, &desc.short, &desc.long, &sys, &definer); err != nil {
			return err
		}
		p.Security = securityOf(definer)
		p.Header = head.trimmed()
		p.Body = body.trimmed()
		p.Description = desc.String()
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
