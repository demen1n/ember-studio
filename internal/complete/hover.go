package complete

import (
	"strconv"
	"strings"

	"github.com/demen1n/ember-studio/internal/meta"
)

const maxHoverFields = 30

// Hover describes the name at a byte offset of text in Markdown: the type
// of a field, the columns of a relation, the signature of a routine.
func (x *Index) Hover(text string, offset int) (string, bool) {
	t, ok := x.resolve(text, offset)
	if !ok {
		return "", false
	}
	var b strings.Builder
	if x.writeLocal(&b, t) {
		return b.String(), true
	}
	switch {
	case t.field != nil:
		b.WriteString("**" + t.field.name + "** `" + t.field.typ + "`")
		if t.field.notNull {
			b.WriteString(" NOT NULL")
		}
		b.WriteString("\n\n" + kindTitle(t.rel.kind) + " " + t.rel.name)
		writeDesc(&b, t.field.desc)
	case t.alias != "":
		b.WriteString("алиас **" + t.alias + "** → " + t.name)
		if t.rel != nil {
			b.WriteString("\n\n")
			writeRelation(&b, t.rel)
		}
	case t.proc != nil:
		writeTitle(&b, "процедура", t.name, t.proc.Name, procSignature(t.proc))
		writeDesc(&b, t.proc.Description)
	case t.fn != nil:
		writeTitle(&b, "функция", t.name, t.fn.Name, funcSignature(t.fn))
		writeDesc(&b, t.fn.Description)
	case t.rel != nil:
		writeRelation(&b, t.rel)
	case t.pkg != nil:
		b.WriteString("пакет **" + t.name + "**: процедур " + strconv.Itoa(len(t.pkg.Procedures)) +
			", функций " + strconv.Itoa(len(t.pkg.Functions)))
		writeDesc(&b, t.pkg.Description)
	case t.exc != nil:
		b.WriteString("исключение **" + t.name + "**\n\n" + t.exc.Message)
	case t.kind == KindGenerator:
		b.WriteString("генератор **" + t.name + "**")
	case t.kind == KindBuiltin:
		b.WriteString("встроенная функция `" + t.builtin.text + t.builtin.sig + "`")
	default:
		return "", false
	}
	return b.String(), true
}

// writeTitle prints a routine; packaged ones as PACKAGE.NAME.
func writeTitle(b *strings.Builder, kind, owner, name, sig string) {
	full := name
	if owner != name {
		full = owner + "." + name
	}
	b.WriteString(kind + " `" + full + sig + "`")
}

func writeRelation(b *strings.Builder, r *relation) {
	b.WriteString(kindTitle(r.kind) + " **" + r.name + "**")
	writeDesc(b, r.desc)
	b.WriteString("\n\n")
	for i, f := range r.fields {
		if i == maxHoverFields {
			b.WriteString("- … ещё " + strconv.Itoa(len(r.fields)-i) + "\n")
			break
		}
		b.WriteString("- " + f.name + " `" + f.typ + "`\n")
	}
}

func writeDesc(b *strings.Builder, desc string) {
	if desc != "" {
		b.WriteString("\n\n" + desc)
	}
}

func kindTitle(kind string) string {
	switch kind {
	case KindView:
		return "представление"
	case KindProcedure:
		return "процедура"
	default:
		return "таблица"
	}
}

func (x *Index) writeVariable(b *strings.Builder, v *variable) {
	b.WriteString(v.kind + " **" + v.name + "**")
	if v.typ == "" {
		return
	}
	b.WriteString(" `" + v.typ + "`")
	if d, ok := x.domByName[v.typ]; ok {
		b.WriteString("\n\n")
		writeDomain(b, d)
	}
}

func writeDomain(b *strings.Builder, d *meta.Domain) {
	b.WriteString("домен **" + d.Name + "** `" + d.Type.SQL() + "`")
	if d.NotNull {
		b.WriteString(" NOT NULL")
	}
	if d.Default != "" {
		b.WriteString("\n\nDEFAULT " + d.Default)
	}
	if d.Check != "" {
		b.WriteString("\n\n" + d.Check)
	}
	writeDesc(b, d.Description)
}

// localTitle names a routine declared in the text.
func localTitle(r *routine) string {
	switch {
	case r.kind == KindFunction && r.body < 0:
		return "функция (объявление)"
	case r.kind == KindFunction:
		return "локальная функция"
	case r.body < 0:
		return "процедура (объявление)"
	default:
		return "локальная процедура"
	}
}

// writeLocal describes what the text declares itself, and domains.
func (x *Index) writeLocal(b *strings.Builder, t target) bool {
	switch {
	case t.v != nil:
		x.writeVariable(b, t.v)
	case t.sub != nil:
		sig := t.sub.sig
		if !strings.HasPrefix(sig, "(") {
			sig = " " + sig
		}
		writeTitle(b, localTitle(t.sub), t.name, t.name, strings.TrimRight(sig, " "))
	case t.dom != nil:
		writeDomain(b, t.dom)
	default:
		return false
	}
	return true
}
