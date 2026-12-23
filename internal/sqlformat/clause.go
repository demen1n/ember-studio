package sqlformat

import "github.com/demen1n/ember-studio/internal/sqlparse"

// layout is how a clause that does not fit a line is broken.
type layout int

const (
	plain layout = iota // only inside its parentheses
	list                // an item a line
	terms               // a line before each AND and OR
)

// clause is a part of a query that begins a line: the first head nodes are
// its keywords.
type clause struct {
	nodes  []node
	head   int
	layout layout
}

var joinWords = map[string]bool{
	"LEFT": true, "RIGHT": true, "FULL": true, "INNER": true, "OUTER": true, "CROSS": true, "NATURAL": true,
}

// phrase is the keywords that begin a clause.
type phrase struct {
	next   string // the word that has to follow
	layout layout
	when   func(nodes []node, i int, verb string) bool // nil for always
}

var (
	inMerge = func(_ []node, _ int, verb string) bool { return verb == "MERGE" }
	// Of WITH LOCK it is not a clause of its own.
	leading = func(nodes []node, i int, _ string) bool { return i == 0 || nodes[i-1].comment() }
	// IS DISTINCT FROM is a comparison.
	notDistinct = func(nodes []node, i int, _ string) bool { return i == 0 || !nodes[i-1].is("DISTINCT") }
)

// phrases by their first word; the first that fits is taken.
var phrases = map[string][]phrase{
	"SELECT":    {{layout: list}},
	"FROM":      {{layout: list, when: notDistinct}},
	"WHERE":     {{layout: terms}},
	"GROUP":     {{next: "BY", layout: list}},
	"HAVING":    {{layout: terms}},
	"ORDER":     {{next: "BY", layout: list}},
	"UNION":     {{}},
	"PLAN":      {{}},
	"ROWS":      {{}},
	"OFFSET":    {{}},
	"FETCH":     {{}},
	"FOR":       {{next: "UPDATE"}},
	"WITH":      {{next: "RECURSIVE", layout: list, when: leading}, {layout: list, when: leading}},
	"DELETE":    {{next: "FROM"}, {}},
	"SET":       {{layout: list}},
	"VALUES":    {{}},
	"MATCHING":  {{}},
	"RETURNING": {{layout: list}},
	"USING":     {{layout: terms, when: inMerge}},
	"WHEN":      {{layout: terms, when: inMerge}},
	"JOIN":      {{layout: terms}},
}

// split divides the nodes of a query into its clauses.
func split(nodes []node) []clause {
	verb := ""
	var starts []int
	heads := map[int]clause{}
	for i := 0; i < len(nodes); i++ {
		n := nodes[i]
		if n.end != nil || n.tok.Kind != sqlparse.Ident || i > 0 && nodes[i-1].punct(".") {
			continue
		}
		if verb == "" {
			verb = n.tok.Upper()
		}
		head, how := keywordsAt(nodes, i, verb)
		if head == 0 {
			continue
		}
		starts = append(starts, i)
		heads[i] = clause{head: head, layout: how}
		i += head - 1
	}

	var out []clause
	if len(starts) == 0 || starts[0] > 0 {
		starts = append([]int{0}, starts...) // comments, or no clause at all
	}
	for k, from := range starts {
		to := len(nodes)
		if k+1 < len(starts) {
			to = starts[k+1]
		}
		c := heads[from]
		c.nodes = nodes[from:to]
		if len(c.nodes) > 0 {
			out = append(out, c)
		}
	}
	return out
}

// keywordsAt returns how many nodes are the keywords of a clause that begins
// at i, and its layout; 0 when none does.
func keywordsAt(nodes []node, i int, verb string) (int, layout) {
	word := nodes[i].tok.Upper()
	if joinWords[word] {
		k := i
		for k < len(nodes) && nodes[k].end == nil && joinWords[nodes[k].tok.Upper()] {
			k++
		}
		if k < len(nodes) && nodes[k].is("JOIN") {
			return k - i + 1, terms
		}
		return 0, plain // LEFT(s, 2)
	}
	for _, p := range phrases[word] {
		if p.when != nil && !p.when(nodes, i, verb) {
			continue
		}
		n := 1
		if p.next != "" {
			if i+1 >= len(nodes) || !nodes[i+1].is(p.next) {
				continue
			}
			n = 2
		}
		if word == "SELECT" {
			n += modifiers(nodes[i+1:])
		}
		return n, p.layout
	}
	return 0, plain
}

// modifiers counts the nodes between SELECT and its list: DISTINCT, FIRST n.
func modifiers(nodes []node) int {
	i := 0
	for i < len(nodes) {
		switch {
		case nodes[i].is("DISTINCT"), nodes[i].is("ALL"):
			i++
		case (nodes[i].is("FIRST") || nodes[i].is("SKIP")) && i+1 < len(nodes) && isCount(nodes[i+1]):
			i += 2
		default:
			return i
		}
	}
	return i
}

func isCount(n node) bool {
	switch n.tok.Kind {
	case sqlparse.Number, sqlparse.NamedParam, sqlparse.Placeholder:
		return true
	}
	return n.end != nil && n.tok.Text == "("
}

// items divides nodes after the commas; a comment that ends the line of a
// comma stays with its item.
func items(nodes []node) [][]node {
	var out [][]node
	from := 0
	for i := 0; i < len(nodes); i++ {
		if !nodes[i].punct(",") {
			continue
		}
		for i+1 < len(nodes) && nodes[i+1].comment() && !nodes[i+1].ownLine {
			i++
		}
		out = append(out, nodes[from:i+1])
		from = i + 1
	}
	if from < len(nodes) {
		out = append(out, nodes[from:])
	}
	return out
}

// conditions divides nodes before each AND and OR, but that of BETWEEN.
func conditions(nodes []node) [][]node {
	var out [][]node
	from, between := 0, false
	for i, n := range nodes {
		switch {
		case n.is("BETWEEN"):
			between = true
		case n.is("AND") && between:
			between = false
		case (n.is("AND") || n.is("OR")) && i > from:
			out = append(out, nodes[from:i])
			from = i
		}
	}
	return append(out, nodes[from:])
}
