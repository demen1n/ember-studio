package complete

import (
	"strconv"
	"strings"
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
