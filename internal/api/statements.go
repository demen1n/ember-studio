package api

import (
	"fmt"
	"time"

	"github.com/demen1n/ember-studio/internal/config"
)

// HistoryFilter selects statements of the history.
type HistoryFilter struct {
	Text string `json:"text"`
	All  bool   `json:"all"` // of all connections, deleted ones too
	// From and To are days, yyyy-mm-dd, both included; empty for no bound.
	From   string `json:"from"`
	To     string `json:"to"`
	Unique bool   `json:"unique"` // only the last run of every statement
}

// HistoryItem is a statement of the history. Profile is the name of its
// connection, "" for a deleted one.
type HistoryItem struct {
	Entry   config.HistoryEntry `json:"entry"`
	Profile string              `json:"profile"`
}

// HistoryPage has the newest statements found and how many there are.
type HistoryPage struct {
	Items []HistoryItem `json:"items"`
	Total int           `json:"total"`
}

func (f HistoryFilter) query() (q config.HistoryQuery, err error) {
	q = config.HistoryQuery{Text: f.Text, Unique: f.Unique}
	if f.From != "" {
		if q.From, err = time.ParseInLocation(time.DateOnly, f.From, time.Local); err != nil {
			return q, fmt.Errorf("first day: %w", err)
		}
	}
	if f.To != "" {
		if q.To, err = time.ParseInLocation(time.DateOnly, f.To, time.Local); err != nil {
			return q, fmt.Errorf("last day: %w", err)
		}
		q.To = q.To.AddDate(0, 0, 1)
	}
	return q, nil
}

// History returns up to limit statements that match the filter, newest first.
func (a *App) History(profileID string, f HistoryFilter, limit int) (_ HistoryPage, err error) {
	sp := a.ops.Start("history.find", "all", f.All)
	defer func() { sp.End(err, fileErrAttrs) }()
	q, err := f.query()
	if err != nil {
		return HistoryPage{}, err
	}
	ids := []string{profileID}
	if f.All {
		if ids, err = a.history.ProfileIDs(); err != nil {
			return HistoryPage{}, err
		}
	}
	rows, total, err := a.history.Find(ids, q, limit)
	if err != nil {
		return HistoryPage{}, err
	}
	names := map[string]string{}
	for _, p := range a.profiles.List() {
		names[p.ID] = p.Name
	}
	out := HistoryPage{Items: make([]HistoryItem, 0, len(rows)), Total: total}
	for _, r := range rows {
		out.Items = append(out.Items, HistoryItem{Entry: r.HistoryEntry, Profile: names[r.ProfileID]})
	}
	return out, nil
}
