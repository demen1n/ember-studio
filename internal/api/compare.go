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

// CompareKinds lists the object kinds a comparison takes, in report order.
func (a *App) CompareKinds() []meta.Kind {
	return compare.Kinds
}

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

	ctx, cancel := context.WithTimeout(a.ctx, compareTimeout)
	a.mu.Lock()
	a.running[compareID] = cancel
	a.mu.Unlock()
	defer func() {
		cancel()
		a.mu.Lock()
		delete(a.running, compareID)
		a.mu.Unlock()
	}()

	var (
		wg             sync.WaitGroup
		srcS, dstS     *meta.Schema
		srcErr, dstErr error
	)
	wg.Go(func() { srcS, srcErr = src.meta.Full(ctx) })
	wg.Go(func() { dstS, dstErr = dst.meta.Full(ctx) })
	wg.Wait()
	if err := errors.Join(srcErr, dstErr); err != nil {
		return compare.Report{}, err
	}
	rep, err := compare.Run(ctx, srcS, dstS, o)
	sp.Add("objects", len(rep.Items))
	return rep, err
}

// CancelCompare stops a running comparison; CompareSchemas returns the error.
func (a *App) CancelCompare(compareID string) {
	a.cancelRun(compareID)
}
