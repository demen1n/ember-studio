package ddl

import (
	"strconv"
	"strings"
)

// validate lists what keeps the edited table from being created or
// altered on a server of a major version.
func validate(t *Table, major int, p *Plan) {
	if strings.TrimSpace(t.Name) == "" {
		p.block("у таблицы нет имени")
	}
	if len(t.Columns) == 0 {
		p.block("в таблице нет ни одного столбца")
	}
	cols := validateColumns(t.Columns, major, p)
	validateConstraints(t, cols, major, p)
}

// validateColumns checks the columns and returns them by name.
func validateColumns(columns []Column, major int, p *Plan) map[string]*Column {
	cols := map[string]*Column{}
	for i := range columns {
		c := &columns[i]
		if strings.TrimSpace(c.Name) == "" {
			p.block("у столбца " + strconv.Itoa(i+1) + " нет имени")
			continue
		}
		if cols[c.Name] != nil {
			p.block("столбец " + c.Name + " повторяется")
		}
		cols[c.Name] = c
		validateColumn(c, major, p)
	}
	return cols
}

// validateConstraints checks that constraints and indices name existing
// columns.
func validateConstraints(t *Table, cols map[string]*Column, major int, p *Plan) {
	need := func(what string, names []string) {
		if len(names) == 0 {
			p.block(what + ": не выбраны столбцы")
		}
		for _, n := range names {
			if cols[n] == nil {
				p.block(what + ": нет столбца " + n)
			}
		}
	}
	if k := t.PrimaryKey; k != nil {
		need("первичный ключ", k.Columns)
		for _, n := range k.Columns {
			if c := cols[n]; c != nil && !c.NotNull && c.Identity == nil {
				p.block("столбец первичного ключа " + n + " должен быть NOT NULL")
			}
		}
	}
	for _, k := range t.Uniques {
		need("UNIQUE "+k.Name, k.Columns)
	}
	for _, fk := range t.ForeignKeys {
		need("внешний ключ "+fk.Name, fk.Columns)
		if fk.RefTable == "" {
			p.block("внешний ключ " + fk.Name + ": не выбрана таблица")
		}
	}
	for _, c := range t.Checks {
		if strings.TrimSpace(c.Condition) == "" {
			p.block("CHECK " + c.Name + ": пустое условие")
		}
	}
	for _, ix := range t.Indices {
		validateIndex(&ix, major, p, need)
	}
}

func validateColumn(c *Column, major int, p *Plan) {
	if c.Computed != "" {
		return
	}
	if c.Domain == "" {
		validateType(c.Name, c.Type, major, p)
	}
	if id := c.Identity; id != nil {
		if id.Always && major < 4 {
			p.block(c.Name + ": GENERATED ALWAYS доступен с Firebird 4")
		}
		if id.Increment != 0 && id.Increment != 1 && major < 4 {
			p.block(c.Name + ": шаг IDENTITY доступен с Firebird 4")
		}
	}
}

func validateType(col string, t TypeSpec, major int, p *Plan) {
	info, ok := typeInfo(t.Name)
	switch {
	case !ok:
		p.block(col + ": неизвестный тип " + t.Name)
		return
	case info.Since > major:
		p.block(col + ": тип " + t.Name + " доступен с Firebird " + strconv.Itoa(info.Since))
	}
	validateSize(col, t, info, major, p)
}

func validateSize(col string, t TypeSpec, info TypeInfo, major int, p *Plan) {
	maxP := 18
	if major >= 4 {
		maxP = 38
	}
	switch {
	case info.Length && (t.Length < 1 || t.Length > 32765):
		p.block(col + ": длина " + t.Name + " должна быть от 1 до 32765")
	case (t.Name == "NUMERIC" || t.Name == "DECIMAL") &&
		(t.Precision < 1 || t.Precision > maxP || t.Scale < 0 || t.Scale > t.Precision):
		p.block(col + ": точность от 1 до " + strconv.Itoa(maxP) + ", масштаб от 0 до точности")
	case t.Name == "DECFLOAT" && t.Precision != 16 && t.Precision != 34:
		p.block(col + ": точность DECFLOAT — 16 или 34")
	}
}

func validateIndex(ix *Index, major int, p *Plan, need func(string, []string)) {
	if strings.TrimSpace(ix.Name) == "" {
		p.block("у индекса нет имени")
	}
	if ix.Expression == "" {
		need("индекс "+ix.Name, ix.Columns)
	}
	if ix.Condition != "" && major < 5 {
		p.block("индекс " + ix.Name + ": частичные индексы (WHERE) доступны с Firebird 5")
	}
}
