package meta

// Script returns the DDL of every user object, ordered so that it runs on
// an empty database: routines are created as stubs first and get their
// bodies once tables, views and packages exist. s must come from Load:
// without bodies the script would empty every routine.
func (s *Schema) Script() []Statement {
	if s.outline {
		panic("meta: Script of a schema loaded without bodies")
	}
	functions, udfs := userFunctions(s.Functions)
	procedures := userProcedures(s.Procedures)
	tables := userTables(s.Tables)

	// UDFs use nothing, and a CHECK of a domain may call them.
	out := make([]Statement, 0, len(udfs))
	for _, f := range udfs {
		out = append(out, s.udfScript(f)...)
	}
	out = append(out, s.scriptStandalone()...)
	for _, f := range functions {
		out = append(out, s.functionStub(f))
	}
	for _, p := range procedures {
		out = append(out, s.procedureStub(p))
	}
	for _, t := range tables {
		out = append(out, s.createTable(t, false))
	}
	for _, v := range s.orderedViews() {
		out = append(out, s.viewScript(v)...)
	}
	out = append(out, s.scriptBodies(functions, procedures)...)
	out = append(out, s.scriptDependents(tables)...)
	return out
}

// scriptStandalone covers objects that depend on nothing but each other's
// absence: domains, sequences, exceptions, roles.
func (s *Schema) scriptStandalone() []Statement {
	var out []Statement
	for _, d := range s.Domains {
		out = append(out, s.domainScript(d)...)
	}
	for _, g := range userGenerators(s.Generators) {
		out = append(out, s.generatorScript(g)...)
	}
	for _, e := range s.Exceptions {
		if !e.System {
			out = append(out, s.exceptionScript(e)...)
		}
	}
	for _, r := range s.Roles {
		if !r.System {
			out = append(out, s.roleScript(r)...)
		}
	}
	return out
}

// scriptBodies creates packages and gives stubs their real headers and bodies.
func (s *Schema) scriptBodies(functions []*Function, procedures []*Procedure) []Statement {
	var out []Statement
	for _, p := range s.Packages {
		if !p.System {
			out = append(out, s.packageScript(p)...)
		}
	}
	for _, f := range functions {
		out = append(out, psql("ALTER FUNCTION %s\nAS\n%s", s.functionHeader(f, false), f.Source))
		out = append(out, functionComments(f)...)
	}
	for _, p := range procedures {
		out = append(out, psql("ALTER PROCEDURE %s\nAS\n%s", s.procedureHeader(p, false), p.Source))
		out = append(out, procedureComments(p)...)
	}
	return out
}

// scriptDependents adds what references tables: FK and CHECK constraints,
// indices, triggers, then table comments.
func (s *Schema) scriptDependents(tables []*Table) []Statement {
	var out []Statement
	for _, t := range tables {
		for _, c := range t.Constraints {
			if c.Kind == ForeignKey || c.Kind == Check {
				out = append(out, stmt("ALTER TABLE %s ADD %s", q(t.Name), s.constraintSQL(c)))
			}
		}
	}
	for _, ix := range s.Indices {
		if !ix.System && ix.Constraint == "" {
			out = append(out, s.indexScript(ix)...)
		}
	}
	for _, t := range s.Triggers {
		if !t.System {
			out = append(out, s.triggerScript(t)...)
		}
	}
	for _, t := range tables {
		out = append(out, tableComments(t)...)
	}
	return out
}

func userGenerators(list []*Generator) []*Generator {
	var out []*Generator
	for _, g := range list {
		if !g.System {
			out = append(out, g)
		}
	}
	return out
}

// userFunctions separates PSQL functions from legacy UDFs.
func userFunctions(list []*Function) (psql, udfs []*Function) {
	for _, f := range list {
		switch {
		case f.System:
		case f.IsUDF():
			udfs = append(udfs, f)
		default:
			psql = append(psql, f)
		}
	}
	return psql, udfs
}

func userProcedures(list []*Procedure) []*Procedure {
	var out []*Procedure
	for _, p := range list {
		if !p.System {
			out = append(out, p)
		}
	}
	return out
}

func userTables(list []*Table) []*Table {
	var out []*Table
	for _, t := range list {
		if !t.System {
			out = append(out, t)
		}
	}
	return out
}

// orderedViews returns user views so that every view follows the views it
// reads. Cycles cannot exist in a valid database; any left are appended.
func (s *Schema) orderedViews() []*View {
	var (
		out  []*View
		done = map[string]bool{}
		walk func(v *View, depth int)
	)
	walk = func(v *View, depth int) {
		if done[v.Name] || depth > len(s.Views) {
			return
		}
		for _, dep := range v.DependsOn {
			if dv := s.view(dep); dv != nil {
				walk(dv, depth+1)
			}
		}
		if !done[v.Name] {
			done[v.Name] = true
			out = append(out, v)
		}
	}
	for _, v := range s.Views {
		if !v.System {
			walk(v, 0)
		}
	}
	return out
}
