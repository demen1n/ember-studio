package script

import (
	"cmp"
	"slices"
)

// DDLCount is the number of DDL statements of one operation on one kind
// of object.
type DDLCount struct {
	Op     string `json:"op"`     // CREATE, ALTER, DROP...
	Object string `json:"object"` // TABLE, PROCEDURE...; empty for GRANT
	Count  int    `json:"count"`
}

// Summary describes a script before it runs: what a person confirms on a
// production server.
type Summary struct {
	Statements  int        `json:"statements"` // sent to the server
	DDL         []DDLCount `json:"ddl"`
	Other       int        `json:"other"` // DML and other statements
	Commits     int        `json:"commits"`
	Rollbacks   int        `json:"rollbacks"`
	Ignored     int        `json:"ignored"`
	Unsupported int        `json:"unsupported"`
}

// Summarize counts the statements of a script.
func Summarize(items []Item) Summary {
	s := Summary{DDL: []DDLCount{}}
	counts := map[[2]string]int{}
	for _, it := range items {
		switch it.Kind {
		case Exec:
			s.Statements++
			if it.DDL {
				counts[[2]string{it.Op, it.Object}]++
			} else {
				s.Other++
			}
		case Commit:
			s.Commits++
		case Rollback:
			s.Rollbacks++
		case Ignored:
			s.Ignored++
		case Unsupported:
			s.Unsupported++
		}
	}
	for k, n := range counts {
		s.DDL = append(s.DDL, DDLCount{Op: k[0], Object: k[1], Count: n})
	}
	slices.SortFunc(s.DDL, func(a, b DDLCount) int {
		return cmp.Or(cmp.Compare(opOrder(a.Op), opOrder(b.Op)), cmp.Compare(a.Op, b.Op), cmp.Compare(a.Object, b.Object))
	})
	return s
}

// opOrder puts destructive operations first.
func opOrder(op string) int {
	switch op {
	case "DROP":
		return 0
	case "ALTER", "RECREATE":
		return 1
	default:
		return 2
	}
}
