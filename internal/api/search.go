package api

import (
	"context"
	"time"

	"github.com/demen1n/ember-studio/internal/fb"
	"github.com/demen1n/ember-studio/internal/search"
)

// searchTimeout bounds a metadata search over all its connections.
const searchTimeout = 5 * time.Minute

// SearchResult is an object with matches on a connection: search.Result
// with its connection. Fields are listed, not embedded: Wails would not
// generate search.Hit for an embedded struct.
type SearchResult struct {
	ConnID string       `json:"connId"`
	Kind   string       `json:"kind"`
	Name   string       `json:"name"`
	Part   string       `json:"part"`
	Hits   []search.Hit `json:"hits"`
	Total  int          `json:"total"`
	Lines  int          `json:"lines"`
}

// SearchMetadata finds text in the metadata of connections: sources of
// routines, packages, triggers and views, column expressions, exception
// messages and descriptions. searchID names the search for CancelSearch.
func (a *App) SearchMetadata(searchID string, connIDs []string, o search.Options) (out []SearchResult, err error) {
	sp := a.op("meta.search", "", "connections", len(connIDs), "regex", o.Regex, "kinds", len(o.Kinds))
	defer func() { sp.Add("results", len(out)); sp.End(err, errAttrs) }()

	if _, err := search.NewMatcher(o); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(a.ctx, searchTimeout)
	a.mu.Lock()
	a.running[searchID] = cancel
	a.mu.Unlock()
	defer func() {
		cancel()
		a.mu.Lock()
		delete(a.running, searchID)
		a.mu.Unlock()
	}()

	out = []SearchResult{}
	for _, id := range connIDs {
		rs, err := a.searchConn(ctx, id, o)
		if err != nil {
			return nil, err
		}
		for _, r := range rs {
			out = append(out, SearchResult{
				ConnID: id, Kind: r.Kind, Name: r.Name, Part: r.Part,
				Hits: r.Hits, Total: r.Total, Lines: r.Lines,
			})
		}
	}
	return out, nil
}

func (a *App) searchConn(ctx context.Context, connID string, o search.Options) ([]search.Result, error) {
	sess, err := a.session(connID)
	if err != nil {
		return nil, err
	}
	s, err := sess.meta.Schema(ctx)
	if err != nil {
		return nil, err
	}
	rs, err := search.Run(ctx, s, sess.meta, o)
	if err != nil && fb.ConnLost(err) && ctx.Err() == nil {
		rs, err = search.Run(ctx, s, sess.meta, o)
	}
	return rs, userErr(err)
}

// CancelSearch stops a running search; SearchMetadata returns the error.
func (a *App) CancelSearch(searchID string) {
	a.cancelRun(searchID)
}

// cancelRun stops a running search or comparison.
func (a *App) cancelRun(id string) {
	a.mu.Lock()
	cancel := a.running[id]
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}
