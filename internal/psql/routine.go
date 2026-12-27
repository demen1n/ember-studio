package psql

import "github.com/demen1n/ember-studio/internal/sqlparse"

// Parse reads one statement: CREATE, ALTER, CREATE OR ALTER or RECREATE of a
// procedure, function, trigger or package, or EXECUTE BLOCK. A failure is an
// *Error with the place in src.
func Parse(src string) (*Unit, error) {
	p := newParser(src)
	u, err := p.unit()
	if err != nil {
		return nil, err
	}
	p.take(";")
	if !p.eof() {
		return nil, p.unexpected("ожидался конец")
	}
	return u, nil
}

func (p *parser) unit() (*Unit, error) {
	u := &Unit{Span: Span{Start: p.start()}}
	block := p.take("EXECUTE", "BLOCK")
	if !block && !p.verb() {
		return nil, p.unexpected("ожидалось CREATE, ALTER, RECREATE или EXECUTE BLOCK")
	}
	read := p.single
	switch {
	case block:
		u.Kind = ExecuteBlock
	case p.take("PROCEDURE"):
		u.Kind = Procedure
	case p.take("FUNCTION"):
		u.Kind = Function
	case p.take("TRIGGER"):
		u.Kind, read = Trigger, p.trigger
	case p.take("PACKAGE", "BODY"):
		u.Kind, read = PackageBody, p.pack
	case p.take("PACKAGE"):
		u.Kind, read = Package, p.pack
	default:
		return nil, p.unexpected("ожидалась процедура, функция, триггер или пакет")
	}
	if err := read(u); err != nil {
		return nil, err
	}
	u.Span = p.from(u.Start)
	return u, nil
}

// verb takes the words before the kind of the object.
func (p *parser) verb() bool {
	return p.take("CREATE", "OR", "ALTER") || p.take("CREATE") || p.take("RECREATE") || p.take("ALTER")
}

// single reads a unit that is one routine.
func (p *parser) single(u *Unit) error {
	r, security, err := p.routine(u.Kind, u.Start)
	if err != nil {
		return err
	}
	if r.Body == nil && r.External.Empty() {
		return p.unexpected("ожидалось AS и тело")
	}
	u.Name, u.Security, u.Routines = r.Name, security, []*Routine{r}
	return nil
}

// routine reads a procedure, function or EXECUTE BLOCK after its keyword.
// Without a body it ends before the semicolon.
func (p *parser) routine(kind Kind, start int) (r *Routine, security string, err error) {
	leave, err := p.nest()
	if err != nil {
		return nil, "", err
	}
	defer leave()

	r = &Routine{Kind: kind}
	if kind != ExecuteBlock {
		if r.Name, err = p.ident("имя"); err != nil {
			return nil, "", err
		}
	}
	if err := p.signature(r); err != nil {
		return nil, "", err
	}
	if security, err = p.security(); err != nil {
		return nil, "", err
	}
	if err := p.implementation(r); err != nil {
		return nil, "", err
	}
	r.Span = p.from(start)
	return r, security, nil
}

// signature reads the parameters and the result.
func (p *parser) signature(r *Routine) (err error) {
	if p.sees("(") {
		if r.In, err = p.params(); err != nil {
			return err
		}
	}
	if r.Kind == Function {
		return p.result(r)
	}
	if p.take("RETURNS") {
		r.Out, err = p.params()
	}
	return err
}

func (p *parser) result(r *Routine) error {
	if err := p.expect("RETURNS"); err != nil {
		return err
	}
	v := &Variable{Span: Span{Start: p.start()}}
	if err := p.typed(v, "AS", "EXTERNAL", "DETERMINISTIC", "SQL", "NOT", ";"); err != nil {
		return err
	}
	v.Span = p.from(v.Start)
	r.Returns = v
	if !p.take("NOT", "DETERMINISTIC") {
		p.take("DETERMINISTIC")
	}
	return nil
}

func (p *parser) security() (string, error) {
	if !p.take("SQL", "SECURITY") {
		return "", nil
	}
	for _, s := range []string{"DEFINER", "INVOKER"} {
		if p.take(s) {
			return s, nil
		}
	}
	return "", p.unexpected("ожидалось DEFINER или INVOKER")
}

// params reads (name type, ...).
func (p *parser) params() ([]*Variable, error) {
	if err := p.expect("("); err != nil {
		return nil, err
	}
	if p.take(")") {
		return nil, nil
	}
	var out []*Variable
	for {
		v, err := p.declared(",", ")")
		if err != nil {
			return nil, err
		}
		out = append(out, v)
		if !p.take(",") {
			return out, p.expect(")")
		}
	}
}

// declared reads name type [NOT NULL] [COLLATE c] [= default].
func (p *parser) declared(ends ...string) (*Variable, error) {
	name, err := p.ident("имя")
	if err != nil {
		return nil, err
	}
	v := &Variable{Name: name}
	if err := p.typed(v, append([]string{"NOT", "=", "DEFAULT"}, ends...)...); err != nil {
		return nil, err
	}
	if p.take("=") || p.take("DEFAULT") {
		if v.Default, err = p.scan("значение по умолчанию", p.before(ends...)); err != nil {
			return nil, err
		}
	}
	v.Span = p.from(name.Start)
	return v, nil
}

// typed reads a type with NOT NULL and COLLATE; ends are what may follow it.
func (p *parser) typed(v *Variable, ends ...string) (err error) {
	if v.Type, err = p.scan("тип", p.before(append(ends, "COLLATE")...)); err != nil {
		return err
	}
	v.NotNull = p.take("NOT", "NULL")
	if p.take("COLLATE") {
		v.Collate, err = p.ident("имя сортировки")
	}
	return err
}

// implementation reads the body, or what stands for it.
func (p *parser) implementation(r *Routine) (err error) {
	switch {
	case p.take("EXTERNAL"):
		r.External, err = p.scan("внешняя процедура", func() bool { return p.eof() || is(p.at(0), ";") })
		return err
	case !p.take("AS"):
		return nil // a declaration; the caller checks what follows
	}
	if r.Declarations, err = p.declarations(); err != nil {
		return err
	}
	r.Body, err = p.block()
	return err
}

// trigger reads a trigger after its keyword.
func (p *parser) trigger(u *Unit) (err error) {
	if u.Name, err = p.ident("имя"); err != nil {
		return err
	}
	if err := p.event(u); err != nil {
		return err
	}
	if u.Security, err = p.security(); err != nil {
		return err
	}
	r := &Routine{Kind: Trigger, Name: u.Name}
	if err := p.implementation(r); err != nil {
		return err
	}
	if r.Body == nil && r.External.Empty() {
		return p.unexpected("ожидалось AS и тело")
	}
	r.Span = p.from(u.Start)
	u.Routines = []*Routine{r}
	return nil
}

// event reads what a trigger fires on: FOR t BEFORE INSERT, AFTER DELETE
// ON t, ON CONNECT, AFTER CREATE TABLE. The words are kept as they are.
func (p *parser) event(u *Unit) (err error) {
	if p.take("FOR") {
		if u.Table, err = p.ident("имя таблицы"); err != nil {
			return err
		}
	}
	start := p.start()
	for !p.eof() && !isAny(p.at(0), "AS", "EXTERNAL") && !p.sees("SQL", "SECURITY") {
		dml := isAny(p.at(0), "INSERT", "UPDATE", "DELETE")
		p.i++
		if dml && p.take("ON") {
			if u.Table, err = p.ident("имя таблицы"); err != nil {
				return err
			}
		}
	}
	if p.start() > start {
		u.Event = p.from(start)
	}
	return nil
}

// pack reads a package header or body after its keywords.
func (p *parser) pack(u *Unit) (err error) {
	if u.Name, err = p.ident("имя"); err != nil {
		return err
	}
	if u.Security, err = p.security(); err != nil {
		return err
	}
	if err := p.expect("AS", "BEGIN"); err != nil {
		return err
	}
	for !p.take("END") {
		r, err := p.packaged()
		if err != nil {
			return err
		}
		if u.Kind == Package && (r.Body != nil || !r.External.Empty()) {
			return &Error{Offset: r.Start, Msg: "в заголовке пакета не может быть тела"}
		}
		u.Routines = append(u.Routines, r)
	}
	return nil
}

// packaged reads PROCEDURE or FUNCTION of a package or of declarations.
func (p *parser) packaged() (*Routine, error) {
	start, kind := p.start(), Procedure
	switch {
	case p.take("PROCEDURE"):
	case p.take("FUNCTION"):
		kind = Function
	default:
		return nil, p.unexpected("ожидалось PROCEDURE, FUNCTION или END")
	}
	r, _, err := p.routine(kind, start)
	if err != nil {
		return nil, err
	}
	if r.Body == nil {
		return r, p.expect(";")
	}
	return r, nil
}

// declarations reads DECLARE ... before the BEGIN of a body.
func (p *parser) declarations() ([]Declaration, error) {
	var out []Declaration
	for p.sees("DECLARE") {
		start := p.start()
		p.i++
		d, err := p.declaration(start)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func (p *parser) declaration(start int) (Declaration, error) {
	if p.sees("PROCEDURE") || p.sees("FUNCTION") {
		r, err := p.packaged()
		if err != nil {
			return nil, err
		}
		r.Start = start
		return r, nil
	}
	if p.sees("TEMPORARY", "TABLE") || p.sees("LOCAL", "TEMPORARY", "TABLE") { // FB6
		return nil, p.unexpected("ожидалась переменная, курсор или подпрограмма")
	}
	p.take("VARIABLE")
	if _, ok := p.at(0).Name(); ok && cursorAhead(p.at(1), p.at(2), p.at(3)) {
		return p.cursor(start)
	}
	v, err := p.declared(";")
	if err != nil {
		return nil, err
	}
	p.i++ // the ";" that ended it
	v.Span = p.from(start)
	return v, nil
}

// cursorAhead recognizes [NO] [SCROLL] CURSOR.
func cursorAhead(a, b, c sqlparse.Token) bool {
	return a.Is("CURSOR") || a.Is("SCROLL") && b.Is("CURSOR") ||
		a.Is("NO") && b.Is("SCROLL") && c.Is("CURSOR")
}

func (p *parser) cursor(start int) (*Cursor, error) {
	c := &Cursor{}
	var err error
	if c.Name, err = p.ident("имя курсора"); err != nil {
		return nil, err
	}
	if !p.take("NO", "SCROLL") {
		c.Scroll = p.take("SCROLL")
	}
	if err := p.expect("CURSOR", "FOR", "("); err != nil {
		return nil, err
	}
	if c.Query, err = p.scan("запрос курсора", p.before(")")); err != nil {
		return nil, err
	}
	if err := p.expect(")", ";"); err != nil {
		return nil, err
	}
	c.Span = p.from(start)
	return c, nil
}
