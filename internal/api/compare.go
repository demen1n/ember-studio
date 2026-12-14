package api

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/demen1n/ember-studio/internal/compare"
	"github.com/demen1n/ember-studio/internal/meta"
)

// compareTimeout bounds loading and comparing two schemas.
const compareTimeout = 15 * time.Minute

// ErrSameConnection is returned for a database compared with itself.
var ErrSameConnection = errors.New("source and target are the same connection")

// CompareSchemas compares the structure of two open connections: the
// source is the model, the target the database to bring in line with it.
// Both schemas are read whole, with bodies, past the cache. compareID names
// the run for CancelCompare.
func (a *App) CompareSchemas(compareID, sourceID, targetID string, o compare.Options) (_ compare.Report, err error) {
	sp := a.op("meta.compare", sourceID, "kinds", len(o.Kinds))
	defer func() { sp.End(err, errAttrs) }()
	if sourceID == targetID {
		return compare.Report{}, ErrSameConnection
	}
	src, err := a.session(sourceID)
	if err != nil {
		return compare.Report{}, err
	}
	dst, err := a.session(targetID)
	if err != nil {
		return compare.Report{}, err
	}

	ctx, done := a.startCompare(compareID)
	defer done()
	srcS, dstS, err := loadPair(ctx, src, dst)
	if err != nil {
		return compare.Report{}, err
	}
	rep, err := compare.Run(ctx, srcS, dstS, o)
	sp.Add("objects", len(rep.Items))
	return rep, err
}

// SyncScript is the script that brings the target in line with the
// source, as text for the script runner, with what it holds.
type SyncScript struct {
	Text       string      `json:"text"`
	Statements int         `json:"statements"`
	Dangerous  int         `json:"dangerous"`
	Blocked    []string    `json:"blocked"`
	Warnings   []string    `json:"warnings"`
	Pending    []meta.Kind `json:"pending"`
}

// CompareScript builds the script that brings the target in line with the
// source, for the kinds of o. Both schemas are read again: the script
// follows the databases as they are now, not the last report. Nothing runs.
func (a *App) CompareScript(compareID, sourceID, targetID string, o compare.Options) (_ SyncScript, err error) {
	sp := a.op("meta.compare.script", sourceID, "kinds", len(o.Kinds))
	defer func() { sp.End(err, errAttrs) }()
	if sourceID == targetID {
		return SyncScript{}, ErrSameConnection
	}
	src, err := a.session(sourceID)
	if err != nil {
		return SyncScript{}, err
	}
	dst, err := a.session(targetID)
	if err != nil {
		return SyncScript{}, err
	}
	ctx, done := a.startCompare(compareID)
	defer done()
	srcS, dstS, err := loadPair(ctx, src, dst)
	if err != nil {
		return SyncScript{}, err
	}
	sc := compare.BuildScript(srcS, dstS, o, dst.conn.Info().Version.Major)
	out := SyncScript{
		Text: sc.Text(), Statements: len(sc.Statements),
		Blocked: nonNil(sc.Blocked), Warnings: nonNil(sc.Warnings), Pending: nonNil(sc.Pending),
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

// loadPair reads both schemas whole, in parallel.
func loadPair(ctx context.Context, src, dst *session) (srcS, dstS *meta.Schema, err error) {
	var (
		wg             sync.WaitGroup
		srcErr, dstErr error
	)
	wg.Go(func() { srcS, srcErr = src.meta.Full(ctx) })
	wg.Go(func() { dstS, dstErr = dst.meta.Full(ctx) })
	wg.Wait()
	if err := errors.Join(srcErr, dstErr); err != nil {
		return nil, nil, err
	}
	return srcS, dstS, nil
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
