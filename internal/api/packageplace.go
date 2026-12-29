package api

import (
	"github.com/demen1n/ember-studio/internal/meta"
	"github.com/demen1n/ember-studio/internal/psql"
	"github.com/demen1n/ember-studio/internal/sqlparse"
)

// PartPlace is a place in the parts of a source, in UTF-16 units.
type PartPlace struct {
	Part  int `json:"part"`
	Start int `json:"start"`
	End   int `json:"end"`
}

// FindPackageRoutine finds the name of a routine in the texts of a package,
// its header and body: the definition or, without one, the first
// declaration; nil if there is none.
func (a *App) FindPackageRoutine(parts []string, kind, name string) *PartPlace {
	k := psql.Procedure
	if kind == string(meta.KindFunction) {
		k = psql.Function
	}
	var declared *PartPlace
	for i, src := range parts {
		at, defined, ok := psql.FindRoutine(src, k, name)
		if !ok {
			continue
		}
		place := &PartPlace{
			Part: i, Start: sqlparse.UTF16Offset(src, at.Start), End: sqlparse.UTF16Offset(src, at.End),
		}
		if defined {
			return place
		}
		if declared == nil {
			declared = place
		}
	}
	return declared
}
