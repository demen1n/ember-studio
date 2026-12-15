package ddl

import (
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
)

// Domain is a user domain, for scripts that bring one database in line
// with another.
type Domain struct {
	Name        string
	Type        TypeSpec
	Collation   string // empty for the default of the charset
	NotNull     bool
	Default     string // source after DEFAULT
	Check       string // the condition, without CHECK
	Description string
}

// DomainFromMeta builds the model of a domain of the schema.
func DomainFromMeta(s *meta.Schema, d *meta.Domain) *Domain {
	return &Domain{
		Name: d.Name, Type: specOf(d.Type, s.Charset), Collation: d.Type.Collation,
		NotNull: d.NotNull, Default: d.Default, Check: checkCondition(d.Check), Description: d.Description,
	}
}

// DiffDomain builds the script that turns domain from into domain to; with
// from nil it creates the domain. Changes the server refuses are blocked.
func DiffDomain(from, to *Domain, major int) Plan {
	var p Plan
	validateType(to.Name, to.Type, major, &p)
	if from == nil {
		createDomain(to, &p)
		return p
	}
	name := q(to.Name)
	alter := "ALTER DOMAIN " + name
	if from.Collation != to.Collation {
		p.block(to.Name + ": Firebird не меняет COLLATE домена — создайте новый домен")
	} else if from.Type != to.Type {
		sql := alter + " TYPE " + to.Type.SQL()
		switch block, danger := typeChange(from.Type, to.Type); {
		case block != "":
			p.block(to.Name + ": " + block)
		case danger != "":
			p.danger(sql, to.Name+": "+danger)
		default:
			p.add(sql)
		}
	}
	if from.Default != to.Default {
		if to.Default == "" {
			p.add(alter + " DROP DEFAULT")
		} else {
			p.add(alter + " SET DEFAULT " + to.Default)
		}
	}
	if from.NotNull != to.NotNull {
		if to.NotNull {
			p.add(alter + " SET NOT NULL")
			p.warn(to.Name + ": SET NOT NULL не пройдёт, если в столбцах домена уже есть NULL")
		} else {
			p.add(alter + " DROP NOT NULL")
		}
	}
	if from.Check != to.Check {
		if from.Check != "" {
			p.add(alter + " DROP CONSTRAINT")
		}
		if to.Check != "" {
			p.add(alter + " ADD CHECK (" + to.Check + ")")
		}
	}
	if from.Description != to.Description {
		p.add(comment("DOMAIN", name, to.Description))
	}
	return p
}

// DomainRetypes reports whether DiffDomain changes the type of a domain.
func DomainRetypes(from, to *Domain) bool {
	block, _ := typeChange(from.Type, to.Type)
	return from.Collation == to.Collation && from.Type != to.Type && block == ""
}

func createDomain(d *Domain, p *Plan) {
	var b strings.Builder
	b.WriteString("CREATE DOMAIN " + q(d.Name) + " AS " + d.Type.SQL())
	if d.Default != "" {
		b.WriteString(" DEFAULT " + d.Default)
	}
	if d.NotNull {
		b.WriteString(" NOT NULL")
	}
	if d.Check != "" {
		b.WriteString(" CHECK (" + d.Check + ")")
	}
	if d.Collation != "" {
		b.WriteString(" COLLATE " + q(d.Collation))
	}
	p.add(b.String())
	if d.Description != "" {
		p.add(comment("DOMAIN", q(d.Name), d.Description))
	}
}

// DropDomain is the plan that drops a domain.
func DropDomain(name string) Plan {
	var p Plan
	p.add("DROP DOMAIN " + q(name))
	return p
}

// TypeLoss says what a type change may lose, "" when it is safe or the
// server refuses it anyway.
func TypeLoss(from, to TypeSpec) string {
	block, danger := typeChange(from, to)
	if block != "" {
		return ""
	}
	return danger
}

// Exported pieces of the table script, for scripts that sync databases.

// CreateIndex renders CREATE INDEX, and ALTER INDEX INACTIVE for an
// inactive one.
func CreateIndex(table string, ix *Index) []string { return createIndex(table, ix) }

// ForeignKeySQL renders a FOREIGN KEY clause of ALTER TABLE ADD.
func ForeignKeySQL(fk *ForeignKey) string { return foreignKeySQL(fk) }

// Comment renders COMMENT ON; an empty description removes the comment.
func Comment(what, name, desc string) string { return comment(what, name, desc) }

// Quote quotes an identifier.
func Quote(name string) string { return q(name) }
