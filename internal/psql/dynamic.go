package psql

// dynamic reads EXECUTE STATEMENT after its keywords, with INTO.
func (p *parser) dynamic() (Dynamic, error) {
	var d Dynamic
	var err error
	if p.sees("(") && is(p.afterParens(), "(") { // ('sql') (parameters)
		p.i++
		if d.SQL, err = p.scan("текст запроса", p.before(")")); err != nil {
			return d, err
		}
		p.i++
		d.Params, err = p.dynamicParams()
	} else {
		d.SQL, err = p.scan("текст запроса", p.optionAhead)
	}
	if err != nil {
		return d, err
	}
	for !isAny(p.at(0), "INTO", "DO", ";") {
		if err := p.option(&d); err != nil {
			return d, err
		}
	}
	d.Into, err = p.into()
	return d, err
}

// optionAhead stops at what may follow the text of the statement.
func (p *parser) optionAhead() bool {
	return isAny(p.at(0), "INTO", "DO", ";", "ON", "AS", "PASSWORD", "ROLE", "WITH")
}

func (p *parser) option(d *Dynamic) (err error) {
	target := &d.DataSource
	switch {
	case p.take("WITH", "AUTONOMOUS", "TRANSACTION"):
		d.Autonomous = true
		return nil
	case p.take("WITH", "COMMON", "TRANSACTION"):
		return nil
	case p.take("WITH", "CALLER", "PRIVILEGES"):
		d.CallerPrivileges = true
		return nil
	case p.take("ON", "EXTERNAL"):
		p.take("DATA", "SOURCE")
	case p.take("AS", "USER"):
		target = &d.User
	case p.take("PASSWORD"):
		target = &d.Password
	case p.take("ROLE"):
		target = &d.Role
	default:
		return p.unexpected("ожидался параметр EXECUTE STATEMENT")
	}
	*target, err = p.scan("значение", p.optionAhead)
	return err
}

// dynamicParams reads (a, b) or (name := a, EXCESS other := b).
func (p *parser) dynamicParams() ([]DynamicParam, error) {
	if err := p.expect("("); err != nil {
		return nil, err
	}
	var out []DynamicParam
	for {
		var v DynamicParam
		if p.sees("EXCESS") && is(p.at(2), ":") && is(p.at(3), "=") {
			v.Excess = true
			p.i++
		}
		if name, ok := p.at(0).Name(); ok && is(p.at(1), ":") && is(p.at(2), "=") {
			v.Name = name
			p.i += 3
		}
		var err error
		if v.Value, err = p.scan("значение параметра", p.before(",", ")")); err != nil {
			return nil, err
		}
		out = append(out, v)
		if !p.take(",") {
			return out, p.expect(")")
		}
	}
}
