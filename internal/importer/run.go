package importer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/demen1n/ember-studio/internal/fbtypes"
)

// Load modes.
const (
	ModeInsert = "insert"
	ModeMerge  = "merge" // UPDATE OR INSERT ... MATCHING
)

// Job is a load: the table, where its fields come from and how.
type Job struct {
	Table           string              `json:"table"`
	Fields          []Field             `json:"fields"`
	Map             []FieldMap          `json:"map"`
	Mode            string              `json:"mode"`
	Match           []string            `json:"match"` // MATCHING fields of ModeMerge
	BatchSize       int                 `json:"batchSize"`
	DryRun          bool                `json:"dryRun"` // one transaction, rolled back
	ContinueOnError bool                `json:"continueOnError"`
	EmptyNull       bool                `json:"emptyNull"` // an empty text is NULL
	// Clear deletes all rows of the table in the transaction of the first
	// batch, before its rows: a dry run rolls it back with them.
	Clear bool `json:"clear"`
	Format          fbtypes.ParseFormat `json:"format"`
	// CheckText refuses text the connection cannot carry.
	CheckText func(string) error `json:"-"`
}

// DefaultBatch is the number of rows per commit.
const DefaultBatch = 1000

// maxErrors is how many failed rows the result keeps with their values.
const maxErrors = 10000

// RowError is a row that was not loaded.
type RowError struct {
	Line   int      `json:"line"`
	Values []string `json:"values"`
	Error  string   `json:"error"`
}

// Progress of a load.
type Progress struct {
	Read   int `json:"read"`
	Loaded int `json:"loaded"`
	Failed int `json:"failed"`
}

// Result of a load. Committed is the number of loaded rows that stay in
// the database: none for a dry run, the finished batches on a stop.
type Result struct {
	Progress
	Committed int           `json:"committed"`
	// Cleared is the number of rows Clear deleted for good (for a dry run:
	// would delete); 0 when it was rolled back, -1 without Clear.
	Cleared int64 `json:"cleared"`
	DryRun    bool          `json:"dryRun"`
	Canceled  bool          `json:"canceled"`
	Err       error         `json:"-"`
	Errors    []RowError    `json:"-"`
	Elapsed   time.Duration `json:"-"`
}

// Tx is a load transaction; *sql.Tx satisfies it.
type Tx interface {
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
	Commit() error
	Rollback() error
}

// Beginner starts the transactions of a load.
type Beginner interface {
	BeginTx(ctx context.Context) (Tx, error)
}

// ErrJob is returned for a job that cannot run.
var ErrJob = errors.New("bad import job")

// param is how a statement parameter gets its value.
type param struct {
	field   fbtypes.Type
	name    string
	notNull bool
	column  int // -1 for a constant
	value   any // the converted constant
}

// SQL returns the statements a job runs for a source with n columns: the
// DELETE of Clear, if any, and the statement for a row.
func SQL(job Job, columns int) (string, error) {
	sql, _, err := statement(job, columns, false)
	if err == nil && job.Clear {
		sql = clearSQL(job.Table) + ";\n" + sql
	}
	return sql, err
}

func clearSQL(table string) string {
	return "DELETE FROM " + fbtypes.QuoteIdent(table)
}

// statement builds the statement of a job and its parameters. For a
// batch, castText sends parameters of types the driver cannot put in a
// batch message as text, for the server to convert.
func statement(job Job, columns int, castText bool) (string, []param, error) {
	fields := map[string]Field{}
	for _, f := range job.Fields {
		fields[f.Name] = f
	}
	var names, values []string
	var params []param
	for _, m := range job.Map {
		f, ok := fields[m.Field]
		if !ok {
			return "", nil, fmt.Errorf("field %s: %w", m.Field, ErrJob)
		}
		value, p, err := source(m, f, job, columns)
		if err != nil {
			return "", nil, err
		}
		if p != nil && castText && !native(f.Type) {
			value = "CAST(? AS VARCHAR(100))"
		}
		if value == "" {
			continue
		}
		names, values = append(names, fbtypes.QuoteIdent(f.Name)), append(values, value)
		if p != nil {
			params = append(params, *p)
		}
	}
	if len(names) == 0 {
		return "", nil, fmt.Errorf("no field is mapped: %w", ErrJob)
	}
	verb, tail, err := mode(job, names)
	if err != nil {
		return "", nil, err
	}
	sql := verb + fbtypes.QuoteIdent(job.Table) + " (" + strings.Join(names, ", ") + ") VALUES (" +
		strings.Join(values, ", ") + ")" + tail
	return sql, params, nil
}

// source gives the SQL of a field value: "?" with its parameter, NEXT
// VALUE FOR a sequence, or "" for a skipped field.
func source(m FieldMap, f Field, job Job, columns int) (string, *param, error) {
	p := param{field: f.Type, name: f.Name, column: -1, notNull: f.NotNull}
	switch m.Source {
	case FromSkip, "":
		return "", nil, nil
	case FromGenerator:
		if m.Generator == "" {
			return "", nil, fmt.Errorf("%s: no sequence: %w", f.Name, ErrJob)
		}
		return "NEXT VALUE FOR " + fbtypes.QuoteIdent(m.Generator), nil, nil
	case FromColumn:
		if m.Column < 0 || m.Column >= columns {
			return "", nil, fmt.Errorf("%s: column %d: %w", f.Name, m.Column+1, ErrJob)
		}
		p.column = m.Column
	case FromConst:
		v, err := convert(p, m.Value, job)
		if err != nil {
			return "", nil, fmt.Errorf("constant of %s: %w", f.Name, err)
		}
		p.value = v
	default:
		return "", nil, fmt.Errorf("%s: source %q: %w", f.Name, m.Source, ErrJob)
	}
	if f.ReadOnly {
		return "", nil, fmt.Errorf("%s is computed or generated always: %w", f.Name, ErrJob)
	}
	return "?", &p, nil
}

// mode gives the verb and the tail of the statement.
func mode(job Job, names []string) (verb, tail string, err error) {
	if job.Mode != ModeMerge {
		return "INSERT INTO ", "", nil
	}
	if len(job.Match) == 0 {
		return "", "", fmt.Errorf("UPDATE OR INSERT needs MATCHING fields: %w", ErrJob)
	}
	for _, k := range job.Match {
		if !slices.Contains(names, fbtypes.QuoteIdent(k)) {
			return "", "", fmt.Errorf("MATCHING field %s is not loaded: %w", k, ErrJob)
		}
	}
	return "UPDATE OR INSERT INTO ", " MATCHING (" + quoteList(job.Match) + ")", nil
}

func quoteList(names []string) string {
	q := make([]string, len(names))
	for i, n := range names {
		q[i] = fbtypes.QuoteIdent(n)
	}
	return strings.Join(q, ", ")
}

// convert turns a source text into a parameter value.
func convert(p param, s string, job Job) (any, error) {
	var v any
	if s != "" || !job.EmptyNull {
		var err error
		if v, err = p.field.Parse(s, job.Format); err != nil {
			return nil, err
		}
	}
	if v == nil && p.notNull {
		return nil, fmt.Errorf("%w: NULL in NOT NULL field", fbtypes.ErrValue)
	}
	if text, ok := v.(string); ok && job.CheckText != nil && p.field.IsText() {
		if err := job.CheckText(text); err != nil {
			return nil, err
		}
	}
	return v, nil
}

// native says whether the driver encodes a value of the type in a batch
// message itself. It does not scale NUMERIC and DECIMAL and has no binary
// form for INT128, DECFLOAT and time zones: those go as text.
func native(t fbtypes.Type) bool {
	switch t.Code {
	case fbtypes.CodeSmallint, fbtypes.CodeInteger, fbtypes.CodeInt64:
		return t.Scale == 0 && t.SubType == 0
	case fbtypes.CodeFloat, fbtypes.CodeDouble, fbtypes.CodeBoolean, fbtypes.CodeChar, fbtypes.CodeVarchar,
		fbtypes.CodeDate, fbtypes.CodeTime, fbtypes.CodeTimestamp:
		return true
	default:
		return false
	}
}
