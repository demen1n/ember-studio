package api

import "github.com/demen1n/ember-studio/internal/meta"

// ExtractOptions tell what to extract and where to.
type ExtractOptions struct {
	Grants bool `json:"grants"`
	ToFile bool `json:"toFile"` // ask for a file; else the text is returned
}

// Extracted is the script of a database: its text or the file it is in.
// Both are empty when the user chose no file.
type Extracted struct {
	Text     string   `json:"text"`
	Path     string   `json:"path"`
	Warnings []string `json:"warnings"` // what the script cannot recreate
}

// ExtractSchema makes the script that creates the structure of the
// database. The schema is read whole, past the cache. runID names the run
// for CancelExtract.
func (a *App) ExtractSchema(runID, connID string, o ExtractOptions) (_ Extracted, err error) {
	s, err := a.session(connID)
	if err != nil {
		return Extracted{}, err
	}
	out := Extracted{Warnings: []string{}}
	if o.ToFile {
		out.Path, err = a.ui.SaveFile("Извлечь структуру", "structure.sql", "*.sql")
		if err != nil || out.Path == "" {
			return out, err
		}
	}

	sp := a.op("meta.extract", connID, "grants", o.Grants, "file", o.ToFile)
	defer func() { sp.End(err, errAttrs) }()
	ctx, done := a.startCompare(runID)
	defer done()
	schema, err := s.meta.Full(ctx)
	if err != nil {
		return Extracted{}, err
	}
	return extracted(out, schema, o)
}

// extracted puts the script where the options say.
func extracted(out Extracted, schema *meta.Schema, o ExtractOptions) (Extracted, error) {
	out.Warnings = nonNil(schema.Gaps())
	text := schema.Extract(o.Grants)
	if !o.ToFile {
		out.Text = text
		return out, nil
	}
	if err := writeScript(out.Path, text, EncodingUTF8); err != nil {
		return Extracted{}, err
	}
	return out, nil
}

// CancelExtract stops a running extraction; ExtractSchema returns the error.
func (a *App) CancelExtract(runID string) {
	a.cancelRun(runID)
}
