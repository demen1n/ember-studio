package compare

import "github.com/demen1n/ember-studio/internal/meta"

// udfConflict says why a function that differs cannot be brought to the
// source, "" if it can: nothing but the library of a legacy UDF changes
// without dropping it, and the server refuses to drop a function in use.
func (b *builder) udfConflict(k meta.Kind, name string) string {
	if k != meta.KindFunction {
		return ""
	}
	s, _ := b.src.Function(name)
	d, _ := b.dst.Function(name)
	switch {
	case s.IsUDF() != d.IsUDF():
		return "в одной базе это UDF из библиотеки, в другой функция на PSQL — пересоздайте вручную"
	case !s.IsUDF():
		return ""
	}
	if _, ok := b.dst.AlterUDF(b.src, name); !ok {
		return "у UDF другие аргументы или результат — пересоздайте вручную: сервер не удалит функцию, пока её используют"
	}
	return ""
}

// udfs declares the legacy UDFs of the source, before everything that may
// call them, domains included, and repoints those whose library differs.
func (b *builder) udfs() {
	for _, name := range b.sorted(meta.KindFunction, create, alter) {
		f, ok := b.src.Function(name)
		if !ok || !f.IsUDF() {
			continue
		}
		b.out.Warnings = append(b.out.Warnings, "UDF "+name+": на сервере цели нужна библиотека "+f.Module+
			", без неё не скомпилируется код, который вызывает функцию")
		if b.changes[meta.KindFunction][name] == create {
			b.object(meta.KindFunction, name, b.definition(meta.KindFunction, name))
			continue
		}
		if st, ok := b.dst.AlterUDF(b.src, name); ok {
			b.stmt(st)
			b.syncComments(meta.KindFunction, name, false)
		}
	}
}
