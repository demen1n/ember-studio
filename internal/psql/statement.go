package psql

import "github.com/demen1n/ember-studio/internal/sqlparse"

// block reads BEGIN ... END.
func (p *parser) block() (*Block, error) {
	leave, err := p.nest()
	if err != nil {
		return nil, err
	}
	defer leave()

	b := &Block{Span: Span{Start: p.start()}}
	if err := p.expect("BEGIN"); err != nil {
		return nil, err
	}
	for !p.sees("WHEN") && !p.sees("END") {
		s, err := p.statement()
		if err != nil {
			return nil, err
		}
		b.Statements = append(b.Statements, s)
	}
	for p.sees("WHEN") {
		h, err := p.handler()
		if err != nil {
			return nil, err
		}
		b.Handlers = append(b.Handlers, h)
	}
	if err := p.expect("END"); err != nil {
		return nil, err
	}
	b.Span = p.from(b.Start)
	return b, nil
}

// handler reads WHEN condition, ... DO statement.
func (p *parser) handler() (*Handler, error) {
	h := &Handler{Span: Span{Start: p.start()}}
	p.i++ // WHEN
	for {
		c, err := p.caught()
		if err != nil {
			return nil, err
		}
		h.Conditions = append(h.Conditions, c)
		if !p.take(",") {
			break
		}
	}
	var err error
	if h.Body, err = p.body(); err != nil {
		return nil, err
	}
	h.Span = p.from(h.Start)
	return h, nil
}

func (p *parser) caught() (Condition, error) {
	if p.take("ANY") {
		return Condition{Kind: "ANY"}, nil
	}
	for _, kind := range []string{"SQLCODE", "GDSCODE", "SQLSTATE", "EXCEPTION"} {
		if p.take(kind) {
			v, err := p.scan("ошибка", p.before(",", "DO"))
			return Condition{Kind: kind, Value: v}, err
		}
	}
	return Condition{}, p.unexpected("ожидалось ANY, SQLCODE, GDSCODE, SQLSTATE или EXCEPTION")
}

// body reads DO and the statement it governs.
func (p *parser) body() (Statement, error) {
	if err := p.expect("DO"); err != nil {
		return nil, err
	}
	return p.statement()
}

// statement reads one statement with its semicolon.
func (p *parser) statement() (Statement, error) {
	leave, err := p.nest()
	if err != nil {
		return nil, err
	}
	defer leave()

	start := p.start()
	if p.assignmentAhead() {
		return p.assign(start)
	}
	if s, ok, err := p.compound(start); ok || err != nil {
		return s, err
	}
	if s, ok, err := p.query(start); ok || err != nil {
		return s, err
	}
	return p.simple(start)
}

// assignmentAhead recognizes name = and name.name =, before keywords: some
// of them may name a variable.
func (p *parser) assignmentAhead() bool {
	n := 0
	if is(p.at(0), ":") {
		n++
	}
	if _, ok := p.at(n).Name(); !ok && p.at(n).Kind != sqlparse.NamedParam {
		return false
	}
	if is(p.at(n+1), ".") {
		n += 2
	}
	return is(p.at(n+1), "=")
}

func (p *parser) assign(start int) (Statement, error) {
	target, err := p.variable()
	if err != nil {
		return nil, err
	}
	if err := p.expect("="); err != nil {
		return nil, err
	}
	v, err := p.value()
	if err != nil {
		return nil, err
	}
	return &Assign{p.from(start), target, v}, nil
}

// value reads an expression and the semicolon after it.
func (p *parser) value() (Span, error) {
	v, err := p.scan("выражение", p.before(";"))
	if err != nil {
		return Span{}, err
	}
	return v, p.expect(";")
}

// compound reads the statements that contain others.
func (p *parser) compound(start int) (s Statement, ok bool, err error) {
	label := p.label()
	switch {
	case p.sees("WHILE"):
		s, err = p.while(start, label)
	case p.sees("FOR"):
		s, err = p.loop(start, label)
	case p.sees("BEGIN"):
		s, err = p.block()
	case p.sees("IF"):
		s, err = p.branch(start)
	case p.take("IN", "AUTONOMOUS", "TRANSACTION"):
		var body Statement
		body, err = p.body()
		s = &Autonomous{p.from(start), body}
	default:
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return s, true, nil
}

// label takes name: before a loop. The lexer reads "a:while" as a, :while.
func (p *parser) label() string {
	name, ok := p.at(0).Name()
	if !ok {
		return ""
	}
	if t := p.at(1); t.Kind == sqlparse.NamedParam {
		p.i++
		p.splitColon()
		p.i--
	}
	if !is(p.at(1), ":") || !isAny(p.at(2), "WHILE", "FOR") {
		return ""
	}
	p.i += 2
	return name
}

func (p *parser) while(start int, label string) (Statement, error) {
	p.i++ // WHILE
	cond, err := p.condition()
	if err != nil {
		return nil, err
	}
	body, err := p.body()
	if err != nil {
		return nil, err
	}
	return &While{p.from(start), label, cond, body}, nil
}

func (p *parser) branch(start int) (Statement, error) {
	p.i++ // IF
	cond, err := p.condition()
	if err != nil {
		return nil, err
	}
	if err := p.expect("THEN"); err != nil {
		return nil, err
	}
	s := &If{Cond: cond}
	if s.Then, err = p.statement(); err != nil {
		return nil, err
	}
	if p.take("ELSE") {
		if s.Else, err = p.statement(); err != nil {
			return nil, err
		}
	}
	s.Span = p.from(start)
	return s, nil
}

// loop reads FOR SELECT and FOR EXECUTE STATEMENT.
func (p *parser) loop(start int, label string) (Statement, error) {
	p.i++ // FOR
	if p.take("EXECUTE", "STATEMENT") {
		exec, err := p.dynamic()
		if err != nil {
			return nil, err
		}
		body, err := p.body()
		if err != nil {
			return nil, err
		}
		return &ForExecute{p.from(start), label, exec, body}, nil
	}

	if !isAny(p.at(0), "SELECT", "WITH", "(") {
		return nil, p.unexpected("ожидалось SELECT, WITH или EXECUTE STATEMENT")
	}
	s := &ForSelect{Label: label}
	var err error
	s.Query, err = p.scan("запрос", func() bool {
		return isAny(p.at(0), "INTO", "DO") || p.sees("AS", "CURSOR")
	})
	if err != nil {
		return nil, err
	}
	if s.Into, err = p.into(); err != nil {
		return nil, err
	}
	if p.take("AS", "CURSOR") {
		if s.Cursor, err = p.ident("имя курсора"); err != nil {
			return nil, err
		}
	}
	if s.Body, err = p.body(); err != nil {
		return nil, err
	}
	s.Span = p.from(start)
	return s, nil
}

// query reads SELECT ... INTO and DML.
func (p *parser) query(start int) (s Statement, ok bool, err error) {
	verb := p.at(0).Upper()
	if p.sees("(") { // (SELECT ...) INTO
		verb = "SELECT"
	}
	returning := false
	var end stop
	switch verb {
	case "SELECT", "WITH":
		end = p.before("INTO", ";")
	case "INSERT", "UPDATE", "DELETE", "MERGE":
		// INSERT INTO and MERGE INTO are not the INTO of the variables.
		end = func() bool {
			returning = returning || p.sees("RETURNING")
			return is(p.at(0), ";") || returning && p.sees("INTO")
		}
	default:
		return nil, false, nil
	}
	q := &SQL{Verb: verb}
	if q.Query, err = p.scan("запрос", end); err != nil {
		return nil, false, err
	}
	if q.Into, err = p.into(); err != nil {
		return nil, false, err
	}
	if err := p.expect(";"); err != nil {
		return nil, false, err
	}
	q.Span = p.from(start)
	return q, true, nil
}

// simple reads the statements with a keyword of their own.
func (p *parser) simple(start int) (Statement, error) {
	switch {
	case p.take("EXECUTE", "PROCEDURE"):
		return p.executeProcedure(start)
	case p.take("EXECUTE", "STATEMENT"):
		exec, err := p.dynamic()
		if err != nil {
			return nil, err
		}
		return p.finish(func(s Span) Statement { return &ExecuteStatement{s, exec} }, start)
	case p.take("EXCEPTION"):
		return p.raise(start)
	case p.take("RETURN"):
		v, err := p.value()
		return &Return{p.from(start), v}, err
	case p.take("POST_EVENT"):
		v, err := p.value()
		return &PostEvent{p.from(start), v}, err
	case p.sees("SET") || p.sees("ALTER", "SESSION"):
		text, err := p.value()
		return &Session{p.from(start), text}, err
	}
	if s, ok, err := p.jump(start); ok || err != nil {
		return s, err
	}
	if s, ok, err := p.cursorStatement(start); ok || err != nil {
		return s, err
	}
	return p.call(start)
}

// finish takes the semicolon and builds the statement.
func (p *parser) finish(build func(Span) Statement, start int) (Statement, error) {
	if err := p.expect(";"); err != nil {
		return nil, err
	}
	return build(p.from(start)), nil
}

// jump reads SUSPEND, EXIT, LEAVE, BREAK and CONTINUE.
func (p *parser) jump(start int) (s Statement, ok bool, err error) {
	switch {
	case p.take("SUSPEND"):
		s, err = p.finish(func(s Span) Statement { return &Suspend{s} }, start)
		return s, err == nil, err
	case p.take("EXIT"):
		s, err = p.finish(func(s Span) Statement { return &Exit{s} }, start)
		return s, err == nil, err
	case !isAny(p.at(0), "LEAVE", "BREAK", "CONTINUE") || is(p.at(1), "("):
		return nil, false, nil
	}
	word := p.at(0)
	p.i++
	var label Name
	if !p.sees(";") {
		if label, err = p.ident("метка"); err != nil {
			return nil, false, err
		}
	}
	s, err = p.finish(func(s Span) Statement {
		if word.Is("CONTINUE") {
			return &Continue{s, label.Name}
		}
		return &Leave{s, label.Name}
	}, start)
	return s, err == nil, err
}

// cursorStatement reads OPEN, CLOSE and FETCH.
func (p *parser) cursorStatement(start int) (s Statement, ok bool, err error) {
	switch {
	case p.take("FETCH"):
		s, err = p.fetch(start)
	case p.take("OPEN"):
		s, err = p.openClose(start, func(s Span, n Name) Statement { return &OpenCursor{s, n} })
	case p.take("CLOSE"):
		s, err = p.openClose(start, func(s Span, n Name) Statement { return &CloseCursor{s, n} })
	default:
		return nil, false, nil
	}
	return s, err == nil, err
}

func (p *parser) openClose(start int, build func(Span, Name) Statement) (Statement, error) {
	n, err := p.ident("имя курсора")
	if err != nil {
		return nil, err
	}
	return p.finish(func(s Span) Statement { return build(s, n) }, start)
}

func (p *parser) fetch(start int) (Statement, error) {
	f := &Fetch{}
	var err error
	if !isAny(p.at(1), "INTO", ";") { // not just a cursor
		if err := p.direction(f); err != nil {
			return nil, err
		}
	}
	if f.Cursor, err = p.ident("имя курсора"); err != nil {
		return nil, err
	}
	if f.Into, err = p.into(); err != nil {
		return nil, err
	}
	return p.finish(func(s Span) Statement { f.Span = s; return f }, start)
}

// direction reads NEXT FROM, ABSOLUTE n FROM and the like.
func (p *parser) direction(f *Fetch) (err error) {
	word := p.at(0)
	switch {
	case isAny(word, "NEXT", "PRIOR", "FIRST", "LAST"):
		p.i++
	case isAny(word, "ABSOLUTE", "RELATIVE"):
		p.i++
		if f.Offset, err = p.scan("номер строки", p.before("FROM")); err != nil {
			return err
		}
	default:
		return p.unexpected("ожидалось направление FETCH")
	}
	f.Direction = word.Upper()
	return p.expect("FROM")
}

func (p *parser) raise(start int) (Statement, error) {
	r := &Raise{}
	if p.take(";") {
		r.Span = p.from(start)
		return r, nil
	}
	var err error
	if r.Name, err = p.ident("имя исключения"); err != nil {
		return nil, err
	}
	switch {
	case p.sees("USING", "("):
		p.i++
		r.Using, err = p.parenthesized()
	case !p.sees(";"):
		r.Message, err = p.scan("текст исключения", p.before(";"))
	}
	if err != nil {
		return nil, err
	}
	return p.finish(func(s Span) Statement { r.Span = s; return r }, start)
}

func (p *parser) executeProcedure(start int) (Statement, error) {
	e := &ExecuteProcedure{}
	var err error
	if e.Name, err = p.name("имя процедуры"); err != nil {
		return nil, err
	}
	ends := []string{";", "RETURNING_VALUES"}
	switch {
	case p.sees("(") && isAny(p.afterParens(), ends...): // not (a) + 1, b
		e.Args, err = p.parenthesized()
	case !isAny(p.at(0), ends...):
		e.Args, err = p.list(p.before(ends...))
	}
	if err != nil {
		return nil, err
	}
	if p.take("RETURNING_VALUES") {
		parens := p.take("(")
		if e.Into, err = p.variables(); err != nil {
			return nil, err
		}
		if parens && !p.take(")") {
			return nil, p.unexpected("ожидалось )")
		}
	}
	return p.finish(func(s Span) Statement { e.Span = s; return e }, start)
}

// call reads a function used as a statement. It is the last to try, so its
// failure means an unknown statement.
func (p *parser) call(start int) (Statement, error) {
	unknown := p.unexpected("ожидался оператор PSQL")
	n, err := p.name("имя")
	if err != nil || !p.sees("(") {
		return nil, unknown
	}
	args, err := p.parenthesized()
	if err != nil {
		return nil, err
	}
	return p.finish(func(s Span) Statement { return &Call{s, n, args} }, start)
}
