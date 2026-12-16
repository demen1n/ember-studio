package api

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/demen1n/ember-studio/internal/compare"
	"github.com/demen1n/ember-studio/internal/diag"
	"github.com/demen1n/ember-studio/internal/meta"
)

// compareTimeout bounds loading and comparing two schemas.
const compareTimeout = 15 * time.Minute

// ErrSameConnection is returned for a database compared with itself.
var ErrSameConnection = errors.New("source and target are the same connection")

// CompareSource is the model of a comparison: an open connection or, when
// ConnID is empty, the text of a script that creates a database.
type CompareSource struct {
	ConnID string `json:"connId"`
	Script string `json:"script"`
}

// CompareReport is a report with notes about a script as the source.
type CompareReport struct {
	Items   []compare.Item `json:"items"`
	Skipped int            `json:"skipped"` // statements of the script that are not structure
	Warning string         `json:"warning"` // a temporary database left on the server
}

// CompareSchemas compares the structure of a source, the model, with an
// open connection, the target to bring in line with it. Both schemas are
// read whole, with bodies, past the cache. A script runs in a temporary
// database on the server of the target. compareID names the run for
// CancelCompare.
func (a *App) CompareSchemas(compareID string, source CompareSource, targetID string, o compare.Options) (_ CompareReport, err error) {
	sp := a.op("meta.compare", targetID, "kinds", len(o.Kinds), "script", source.ConnID == "")
	defer func() { sp.End(err, errAttrs) }()
	ctx, done := a.startCompare(compareID)
	defer done()
	p, err := a.loadPair(ctx, source, targetID)
	if err != nil {
		return CompareReport{}, err
	}
	rep, err := compare.Run(ctx, p.src, p.dst, o)
	sp.Add("objects", len(rep.Items))
	return CompareReport{Items: rep.Items, Skipped: p.skipped, Warning: p.warning}, err
}

// SyncScript is the script that brings the target in line with the
// source, as text for the script runner, with what it holds.
type SyncScript struct {
	Text       string   `json:"text"`
	Statements int      `json:"statements"`
	Dangerous  int      `json:"dangerous"`
	Blocked    []string `json:"blocked"`
	Warnings   []string `json:"warnings"`
	Warning    string   `json:"warning"` // as in CompareReport
}

// CompareScript builds the script that brings the target in line with the
// source, for the kinds of o. Both schemas are read again: the script
// follows the databases as they are now, not the last report. Nothing runs.
func (a *App) CompareScript(compareID string, source CompareSource, targetID string, o compare.Options) (_ SyncScript, err error) {
	sp := a.op("meta.compare.script", targetID, "kinds", len(o.Kinds), "script", source.ConnID == "")
	defer func() { sp.End(err, errAttrs) }()
	ctx, done := a.startCompare(compareID)
	defer done()
	p, err := a.loadPair(ctx, source, targetID)
	if err != nil {
		return SyncScript{}, err
	}
	sc := compare.BuildScript(p.src, p.dst, o, p.major)
	out := SyncScript{
		Text: sc.Text(), Statements: len(sc.Statements),
		Blocked: nonNil(sc.Blocked), Warnings: nonNil(sc.Warnings), Warning: p.warning,
	}
	for _, st := range sc.Statements {
		if st.Danger != "" {
			out.Dangerous++
		}
	}
	sp.Add("statements", out.Statements, "dangerous", out.Dangerous, "blocked", len(out.Blocked))
	return out, nil
}

// startCompare registers a run for CancelCompare; done unregisters it.
func (a *App) startCompare(compareID string) (context.Context, func()) {
	ctx, cancel := context.WithTimeout(a.ctx, compareTimeout)
	a.mu.Lock()
	a.running[compareID] = cancel
	a.mu.Unlock()
	return ctx, func() {
		cancel()
		a.mu.Lock()
		delete(a.running, compareID)
		a.mu.Unlock()
	}
}

// schemaPair is what a comparison works on.
type schemaPair struct {
	src, dst *meta.Schema
	major    int // server version of the target
	skipped  int
	warning  string
}

// loadPair reads both schemas whole, in parallel.
func (a *App) loadPair(ctx context.Context, source CompareSource, targetID string) (p schemaPair, err error) {
	if source.ConnID == targetID {
		return p, ErrSameConnection
	}
	dst, err := a.session(targetID)
	if err != nil {
		return p, err
	}
	p.major = dst.conn.Info().Version.Major
	loadSource := func() (err error) {
		p.src, p.skipped, p.warning, err = a.scriptSchema(ctx, dst, source.Script)
		return err
	}
	if source.ConnID != "" {
		src, err := a.session(source.ConnID)
		if err != nil {
			return p, err
		}
		loadSource = func() (err error) {
			p.src, err = src.meta.Full(ctx)
			return err
		}
	}

	var (
		wg             sync.WaitGroup
		srcErr, dstErr error
	)
	wg.Go(func() {
		defer diag.Recover(&srcErr)
		srcErr = loadSource()
	})
	wg.Go(func() {
		defer diag.Recover(&dstErr)
		p.dst, dstErr = dst.meta.Full(ctx)
	})
	wg.Wait()
	return p, errors.Join(srcErr, dstErr)
}

// CancelCompare stops a running comparison; CompareSchemas returns the error.
func (a *App) CancelCompare(compareID string) {
	a.cancelRun(compareID)
}

// nonNil gives an empty slice for nil, so JSON has [] and not null.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
