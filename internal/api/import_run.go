package api

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/demen1n/ember-studio/internal/diag"
	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/importer"
)

// Import events.
const (
	// EventImportProgress carries an ImportProgress.
	EventImportProgress = "import:progress"
	// EventImportDone carries an ImportDone.
	EventImportDone = "import:done"
)

// doneErrors is how many failed rows the done event lists.
const doneErrors = 100

// ImportProgress is the state of a running load.
type ImportProgress struct {
	RunID string `json:"runId"`
	importer.Progress
}

// ImportDone ends a load.
type ImportDone struct {
	RunID string `json:"runId"`
	importer.Progress
	Committed int   `json:"committed"`
	Cleared   int64 `json:"cleared"` // rows deleted before the load, -1 without it
	// Unknown and UnknownRows are as in importer.Result.
	Unknown     bool                `json:"unknown"`
	UnknownRows int                 `json:"unknownRows"`
	DryRun      bool                `json:"dryRun"`
	Canceled    bool                `json:"canceled"`
	Error       string              `json:"error"`
	ElapsedMs   float64             `json:"elapsedMs"`
	Errors      []importer.RowError `json:"errors"` // the first failed rows
	Kept        int                 `json:"kept"`   // failed rows in the report
}

// importReport keeps the failed rows of a finished load for its report.
type importReport struct {
	columns []string
	errors  []importer.RowError
}

// StartImport loads a file into a table on a connection of its own and
// returns at once; progress comes in import:progress events and the end
// in import:done. runID names the run for the events, CancelImport and
// SaveImportReport. The fields of the job are read from the schema.
func (a *App) StartImport(connID, runID string, file importer.FileOptions, job importer.Job) error {
	sess, err := a.session(connID)
	if err != nil {
		return err
	}
	if sess.conn.ReadOnly() {
		return ErrReadOnlyProfile
	}
	s, err := a.schema(connID, false)
	if err != nil {
		return err
	}
	t, err := importTarget(s, job.Table)
	if err != nil {
		return err
	}
	job.Fields = t.Fields
	charset := sess.conn.Charset()
	job.CheckText = func(v string) error { return fb.CheckText(charset, v) }
	src, err := importer.Open(file)
	if err != nil {
		return err
	}
	if _, err := importer.SQL(job, len(src.Columns())); err != nil {
		_ = src.Close()
		return err
	}

	ctx, cancel := context.WithCancel(sess.ctx)
	sess.mu.Lock()
	if sess.runs == nil {
		sess.runs = map[string]context.CancelFunc{}
	}
	sess.runs[runID] = cancel
	sess.mu.Unlock()
	go func() {
		defer func() {
			_ = src.Close()
			cancel()
			sess.mu.Lock()
			delete(sess.runs, runID)
			sess.mu.Unlock()
		}()
		defer a.logPanic("import.run")
		a.runImport(ctx, sess, runID, job, src)
	}()
	return nil
}

func (a *App) runImport(ctx context.Context, sess *session, runID string, job importer.Job, src importer.Source) {
	sp := a.op("import.run", sess.view.ID, "run", runID)
	res := a.load(ctx, sess, runID, job, src)
	defer func() {
		sp.Add("read", res.Read, "loaded", res.Loaded, "failed", res.Failed, "committed", res.Committed,
			"dryRun", res.DryRun, "canceled", res.Canceled, "commitUnknown", res.Unknown)
		sp.End(res.Err, errAttrs)
	}()
	sess.mu.Lock()
	if sess.imports == nil {
		sess.imports = map[string]*importReport{}
	}
	sess.imports[runID] = &importReport{columns: src.Columns(), errors: res.Errors}
	sess.mu.Unlock()

	done := ImportDone{
		RunID: runID, Progress: res.Progress, Committed: res.Committed, Cleared: res.Cleared, DryRun: res.DryRun,
		Unknown: res.Unknown, UnknownRows: res.UnknownRows,
		Canceled: res.Canceled, ElapsedMs: ms(res.Elapsed), Kept: len(res.Errors),
		Errors: append([]importer.RowError{}, res.Errors[:min(len(res.Errors), doneErrors)]...),
	}
	if res.Err != nil {
		done.Error = res.Err.Error()
	}
	a.ui.Emit(EventImportDone, done)
}

// load runs the job on an attachment of its own and reports progress.
func (a *App) load(ctx context.Context, sess *session, runID string, job importer.Job, src importer.Source) (res importer.Result) {
	defer diag.Recover(&res.Err) // import:done must come in any case
	att, err := sess.conn.Attach(ctx)
	if err != nil {
		return importer.Result{Err: err}
	}
	defer func() { _ = att.Close() }()
	var last time.Time
	var mu sync.Mutex
	return importer.Run(ctx, attBatcher{att}, job, src, func(p importer.Progress) {
		mu.Lock()
		defer mu.Unlock()
		if time.Since(last) < progressEvery {
			return
		}
		last = time.Now()
		a.ui.Emit(EventImportProgress, ImportProgress{RunID: runID, Progress: p})
	})
}

// CancelImport stops a load; its open batch is rolled back.
func (a *App) CancelImport(connID, runID string) error {
	return a.CancelScript(connID, runID)
}

// SaveImportReport asks for a file and writes the failed rows of a
// finished load to it as CSV. It returns the path, "" if the user
// cancelled.
func (a *App) SaveImportReport(connID, runID string) (string, error) {
	sess, err := a.session(connID)
	if err != nil {
		return "", err
	}
	sess.mu.Lock()
	rep := sess.imports[runID]
	sess.mu.Unlock()
	if rep == nil {
		return "", fmt.Errorf("import %s: no report", runID)
	}
	path, err := a.ui.SaveFile("Отчёт об ошибках загрузки", "import-errors.csv", "*.csv")
	if err != nil || path == "" {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(path), ".csv") {
		path += ".csv"
	}
	if err := writeReport(path, rep); err != nil {
		return "", err
	}
	return path, nil
}

// ForgetImport drops the report of a finished load.
func (a *App) ForgetImport(connID, runID string) {
	if sess, err := a.session(connID); err == nil {
		sess.mu.Lock()
		delete(sess.imports, runID)
		sess.mu.Unlock()
	}
}

func writeReport(path string, rep *importReport) error {
	f, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+"-*.tmp")
	if err != nil {
		return fmt.Errorf("save report: %w", err)
	}
	defer os.Remove(f.Name()) //nolint:errcheck // renamed on success
	err = importer.WriteReport(f, rep.columns, rep.errors)
	if cerr := f.Close(); err == nil && cerr != nil {
		err = fmt.Errorf("save report: %w", cerr)
	}
	if err != nil {
		return err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return fmt.Errorf("save report: %w", err)
	}
	return nil
}

// attBatcher starts load transactions on an attachment and prepares
// batches in them.
type attBatcher struct{ att *fb.Attachment }

func (b attBatcher) BeginTx(ctx context.Context) (importer.Tx, error) {
	tx, err := b.att.BeginTx(ctx)
	if err != nil {
		return nil, err
	}
	return runTx{tx}, nil
}

func (b attBatcher) PrepareBatch(ctx context.Context, query string, continueOnError bool) (importer.Batch, error) {
	bt, err := b.att.PrepareBatch(ctx, query, continueOnError)
	if err != nil {
		return nil, err
	}
	return fbBatch{bt}, nil
}

type fbBatch struct{ b *fb.Batch }

func (b fbBatch) Add(args []any) error { return b.b.Add(args) }
func (b fbBatch) Close() error         { return b.b.Close() }

func (b fbBatch) Exec(ctx context.Context) ([]importer.BatchFailure, error) {
	errs, err := b.b.Exec(ctx)
	out := make([]importer.BatchFailure, len(errs))
	for i, e := range errs {
		out[i] = importer.BatchFailure{Row: e.Row, Err: e.Err}
	}
	return out, err
}
