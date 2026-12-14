package api

import (
	"context"
	"time"

	"github.com/demen1n/ember-studio/internal/search"
)

// searchTimeout bounds a metadata search over all its connections.
const searchTimeout = 5 * time.Minute

// SearchResult is an object with matches on a connection.
type SearchResult struct {
	ConnID string `json:"connId"`
	search.Result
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
	a.searches[searchID] = cancel
	a.mu.Unlock()
	defer func() {
		cancel()
		a.mu.Lock()
		delete(a.searches, searchID)
		a.mu.Unlock()
	}()

	out = []SearchResult{}
	for _, id := range connIDs {
		rs, err := a.searchConn(ctx, id, o)
		if err != nil {
			return nil, err
		}
		for _, r := range rs {
			out = append(out, SearchResult{ConnID: id, Result: r})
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
	return search.Run(ctx, s, sess.meta, o)
}

// CancelSearch stops a running search; SearchMetadata returns the error.
func (a *App) CancelSearch(searchID string) {
	a.mu.Lock()
	cancel := a.searches[searchID]
	a.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}
