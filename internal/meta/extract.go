package meta

import (
	"fmt"
	"strings"
)

// Extract is the script of the whole database for a file: a header that
// says what the script needs, Script and, on request, the privileges.
func (s *Schema) Extract(grants bool) string {
	var b strings.Builder
	b.WriteString("-- Структура базы. Скрипт выполняется в пустой базе с той же кодировкой по умолчанию:\n")
	fmt.Fprintf(&b, "-- CREATE DATABASE '...' DEFAULT CHARACTER SET %s;\n", s.Charset)
	for _, gap := range s.Gaps() {
		b.WriteString("-- ВНИМАНИЕ: " + strings.ReplaceAll(gap, "\n", " ") + "\n")
	}
	stmts := s.Script()
	if grants {
		for _, sql := range GrantScript(s.Grants) {
			stmts = append(stmts, Statement{SQL: sql})
		}
	}
	b.WriteString("\n")
	b.WriteString(Render(stmts))
	return b.String()
}

// Gaps tells what Script cannot recreate: without it some statements fail.
func (s *Schema) Gaps() []string {
	var out []string
	if len(s.UserCollations) > 0 {
		out = append(out, "сортировки не извлекаются, создайте их заранее: "+strings.Join(s.UserCollations, ", "))
	}
	if names := s.sourceless(); len(names) > 0 {
		out = append(out, "в базе нет исходного текста, операторы этих объектов не выполнятся: "+strings.Join(names, ", "))
	}
	return out
}

// sourceless names the objects whose source was wiped, or that never had
// one, as those of external engines.
func (s *Schema) sourceless() []string {
	var out []string
	add := func(system bool, source, name string) {
		if !system && strings.TrimSpace(source) == "" {
			out = append(out, name)
		}
	}
	for _, v := range s.Views {
		add(v.System, v.Source, v.Name)
	}
	for _, f := range s.Functions {
		add(f.System || f.IsUDF(), f.Source, f.Name)
	}
	for _, p := range s.Procedures {
		add(p.System, p.Source, p.Name)
	}
	for _, t := range s.Triggers {
		add(t.System, t.Source, t.Name)
	}
	return out
}
