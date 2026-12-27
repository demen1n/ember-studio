package ddl

import "strings"

// Statement is a statement of an ALTER script. Danger explains why it may
// lose data; such statements need a separate confirmation.
type Statement struct {
	SQL    string `json:"sql"`
	Danger string `json:"danger"`
}

// Plan is the script that turns one version of a table into another.
// When Blocked is not empty the change cannot be made and must not run.
type Plan struct {
	Statements []Statement `json:"statements"`
	Blocked    []string    `json:"blocked"`
	Warnings   []string    `json:"warnings"`
	// Steps is set when the statements do not work in one transaction: each
	// must be committed before the next.
	Steps bool `json:"steps"`
}

// Script joins the statements into a script for the runner.
func (p Plan) Script() string {
	var b strings.Builder
	for _, s := range p.Statements {
		b.WriteString(s.SQL + ";\n")
	}
	return b.String()
}

// Dangerous reports whether some statement may lose data.
func (p Plan) Dangerous() bool {
	for _, s := range p.Statements {
		if s.Danger != "" {
			return true
		}
	}
	return false
}

func (p *Plan) add(sql string) { p.Statements = append(p.Statements, Statement{SQL: sql}) }

func (p *Plan) danger(sql, why string) {
	p.Statements = append(p.Statements, Statement{SQL: sql, Danger: why})
}

func (p *Plan) block(why string) { p.Blocked = append(p.Blocked, why) }

func (p *Plan) warn(why string) { p.Warnings = append(p.Warnings, why) }

// DropTable is the plan that drops a table.
func DropTable(name string) Plan {
	var p Plan
	p.danger("DROP TABLE "+q(name), "таблица "+name+" удаляется вместе с данными")
	return p
}
