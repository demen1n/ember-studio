package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"time"
)

// HistoryQuery selects entries of the history. Zero fields select everything.
type HistoryQuery struct {
	Text     string    // a part of the statement, in any case
	From, To time.Time // From is included, To is not
	Unique   bool      // only the last run of every statement
}

// HistoryRow is an entry found, with the profile it was run in.
type HistoryRow struct {
	HistoryEntry
	ProfileID string `json:"profileId"`
}

// ProfileIDs lists the profiles that have a history, deleted ones too.
func (h *History) ProfileIDs() ([]string, error) {
	files, err := os.ReadDir(h.dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("list history: %w", err)
	}
	var out []string
	for _, f := range files {
		id, ok := strings.CutSuffix(f.Name(), ".jsonl")
		if ok && profileIDRe.MatchString(id) {
			out = append(out, id)
		}
	}
	return out, nil
}

// Find returns the newest entries of the profiles that match q, up to limit,
// and how many match in all.
func (h *History) Find(profileIDs []string, q HistoryQuery, limit int) (rows []HistoryRow, total int, err error) {
	q.Text = strings.ToLower(q.Text)
	rows = []HistoryRow{}
	for _, id := range profileIDs {
		list, err := h.snapshot(id)
		if err != nil {
			return nil, 0, err
		}
		for _, e := range slices.Backward(list) {
			if q.matches(e) {
				rows = append(rows, HistoryRow{HistoryEntry: e, ProfileID: id})
			}
		}
	}
	if len(profileIDs) > 1 {
		slices.SortStableFunc(rows, func(a, b HistoryRow) int { return b.Time.Compare(a.Time) })
	}
	if q.Unique {
		seen := map[string]bool{}
		rows = slices.DeleteFunc(rows, func(r HistoryRow) bool {
			was := seen[r.SQL]
			seen[r.SQL] = true
			return was
		})
	}
	total = len(rows)
	return rows[:min(total, max(limit, 0))], total, nil
}

// snapshot returns the entries of a profile. They are only ever appended to,
// so the search does not hold back the statements being run.
func (h *History) snapshot(profileID string) ([]HistoryEntry, error) {
	path, err := profileFile(h.dir, profileID, ".jsonl")
	if err != nil {
		return nil, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.load(profileID, path)
}

func (q HistoryQuery) matches(e HistoryEntry) bool {
	if !q.From.IsZero() && e.Time.Before(q.From) || !q.To.IsZero() && !e.Time.Before(q.To) {
		return false
	}
	return q.Text == "" || strings.Contains(strings.ToLower(e.SQL), q.Text)
}
