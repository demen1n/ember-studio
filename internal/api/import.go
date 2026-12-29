package api

import (
	"fmt"
	"slices"

	"github.com/demen1n/ember-studio/internal/importer"
	"github.com/demen1n/ember-studio/internal/meta"
)

// previewRows is how many rows of a file the wizard shows.
const previewRows = 50

// importPattern lists the files the import dialog offers.
const importPattern = "*.csv;*.tsv;*.txt;*.prn;*.xlsx;*.dbf"

// ImportTarget is the table a file is loaded into.
type ImportTarget struct {
	Table      string           `json:"table"`
	Fields     []importer.Field `json:"fields"`
	Key        []string         `json:"key"`        // primary key, the default of MATCHING
	Generators []string         `json:"generators"` // user sequences
}

// PickImportFile asks for a file to load and guesses its options; an
// empty path when the user cancels.
func (a *App) PickImportFile() (importer.FileOptions, error) {
	path, err := a.ui.OpenFile("Загрузка данных из файла", importPattern)
	if err != nil || path == "" {
		return importer.FileOptions{}, err
	}
	return importer.Guess(path)
}

// PreviewImport reads the first rows of a file with the given options.
func (a *App) PreviewImport(file importer.FileOptions) (importer.Preview, error) {
	return importer.ReadPreview(file, previewRows)
}

// ImportTarget describes a table for the mapping step.
func (a *App) ImportTarget(connID, table string) (ImportTarget, error) {
	s, err := a.schema(connID, false)
	if err != nil {
		return ImportTarget{}, err
	}
	return importTarget(s, table)
}

// AutoMapImport maps the fields of a table to file columns by name.
func (a *App) AutoMapImport(columns []string, fields []importer.Field) []importer.FieldMap {
	return importer.AutoMap(columns, fields)
}

// ImportSQL returns the statement a load would run, for the wizard to
// show before the start.
func (a *App) ImportSQL(connID string, job importer.Job, columns int) (string, error) {
	s, err := a.schema(connID, false)
	if err != nil {
		return "", err
	}
	t, err := importTarget(s, job.Table)
	if err != nil {
		return "", err
	}
	job.Fields = t.Fields
	return importer.SQL(job, columns)
}

func importTarget(s *meta.Schema, name string) (ImportTarget, error) {
	t, ok := s.Table(name)
	if !ok || t.System || t.Kind == meta.TableExternal {
		return ImportTarget{}, fmt.Errorf("%s: %w", name, ErrNotTable)
	}
	out := ImportTarget{Table: t.Name, Fields: make([]importer.Field, 0, len(t.Fields))}
	triggered := slices.ContainsFunc(s.TableTriggers(t.Name), firesBeforeInsert)
	for _, f := range t.Fields {
		field := importField(s, f)
		field.Triggered = triggered && !field.ReadOnly
		out.Fields = append(out.Fields, field)
	}
	for _, c := range t.Constraints {
		if c.Kind == meta.PrimaryKey {
			out.Key = c.Fields
		}
	}
	for _, g := range s.Generators {
		if !g.System {
			out.Generators = append(out.Generators, g.Name)
		}
	}
	return out, nil
}

// firesBeforeInsert tells whether a trigger may fill the fields of a new row.
// Which ones, only its body knows.
func firesBeforeInsert(t *meta.Trigger) bool {
	return !t.Inactive && t.Type.Kind == meta.TriggerDML && t.Type.Phase == "BEFORE" &&
		slices.Contains(t.Type.Events, "INSERT")
}

func importField(s *meta.Schema, f *meta.Field) importer.Field {
	notNull := f.NotNull
	def := f.Default
	if d, ok := s.Domain(f.Domain); ok {
		notNull = notNull || d.NotNull
		if def == "" {
			def = d.Default
		}
	}
	return importer.Field{
		Name: f.Name, Type: f.Type.Type, TypeSQL: f.Type.SQL(), NotNull: notNull && f.Identity == nil,
		Generated: f.Identity != nil || def != "",
		ReadOnly:  f.Computed != "" || f.Identity != nil && f.Identity.Always,
	}
}
