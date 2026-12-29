package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// ErrBadProfileID is returned for an ID that cannot name a file.
var ErrBadProfileID = errors.New("bad profile id")

var profileIDRe = regexp.MustCompile(`^[0-9a-f]{1,64}$`)

// profileFile returns dir/<profileID><ext>, refusing IDs that are not ours.
func profileFile(dir, profileID, ext string) (string, error) {
	if !profileIDRe.MatchString(profileID) {
		return "", fmt.Errorf("%w: %q", ErrBadProfileID, profileID)
	}
	return filepath.Join(dir, profileID+ext), nil
}

// HistoryEntry is one executed statement.
type HistoryEntry struct {
	Time    time.Time `json:"time"`
	SQL     string    `json:"sql"`
	Elapsed int64     `json:"elapsedMs"`
	Rows    int64     `json:"rows"` // affected or fetched rows, -1 if unknown
	Error   string    `json:"error,omitempty"`
	// Stats is the work on the server; nil for entries written before it
	// was recorded or when the server did not report it.
	Stats *ExecStats `json:"stats,omitempty"`
}

// ExecStats is the work of a statement on the server: pages and records.
type ExecStats struct {
	Reads    int64 `json:"reads"`
	Writes   int64 `json:"writes"`
	Fetches  int64 `json:"fetches"`
	Marks    int64 `json:"marks"`
	SeqReads int64 `json:"seqReads"` // records read without an index
	IdxReads int64 `json:"idxReads"` // records read through an index
	Inserts  int64 `json:"inserts"`
	Updates  int64 `json:"updates"`
	Deletes  int64 `json:"deletes"`
}

// History keeps executed statements per profile in JSON-lines files.
type History struct {
	dir   string
	limit int

	mu      sync.Mutex
	entries map[string][]HistoryEntry // loaded files, oldest first
}

// DefaultHistoryLimit is how many entries a profile keeps.
const DefaultHistoryLimit = 5000

// NewHistory returns a history store in dir keeping limit entries per profile.
func NewHistory(dir string, limit int) *History {
	return &History{dir: dir, limit: limit, entries: map[string][]HistoryEntry{}}
}

// Add appends an entry to the profile history.
func (h *History) Add(profileID string, e HistoryEntry) error {
	path, err := profileFile(h.dir, profileID, ".jsonl")
	if err != nil {
		return err
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	list, err := h.load(profileID, path)
	if err != nil {
		return err
	}
	list = append(list, e)

	if len(list) > h.limit*2 {
		list = append([]HistoryEntry(nil), list[len(list)-h.limit:]...)
		h.entries[profileID] = list
		return h.rewrite(path, list)
	}
	h.entries[profileID] = list
	return appendLine(path, e)
}

// Search returns up to limit entries whose text contains q (any case),
// newest first. An empty q matches everything.
func (h *History) Search(profileID, q string, limit int) ([]HistoryEntry, error) {
	path, err := profileFile(h.dir, profileID, ".jsonl")
	if err != nil {
		return nil, err
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	list, err := h.load(profileID, path)
	if err != nil {
		return nil, err
	}

	q = strings.ToLower(q)
	out := []HistoryEntry{}
	for i := len(list) - 1; i >= 0 && len(out) < limit; i-- {
		if q == "" || strings.Contains(strings.ToLower(list[i].SQL), q) {
			out = append(out, list[i])
		}
	}
	return out, nil
}

// Clear removes the history of a profile.
func (h *History) Clear(profileID string) error {
	path, err := profileFile(h.dir, profileID, ".jsonl")
	if err != nil {
		return err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("clear history: %w", err)
	}
	delete(h.entries, profileID)
	return nil
}

// load reads the profile file once. Callers hold h.mu.
func (h *History) load(profileID, path string) ([]HistoryEntry, error) {
	if list, ok := h.entries[profileID]; ok {
		return list, nil
	}

	data, err := os.ReadFile(path) //nolint:gosec // the path is built from a checked profile ID
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read history: %w", err)
	}

	var list []HistoryEntry
	for line := range bytes.Lines(data) {
		var e HistoryEntry
		if json.Unmarshal(line, &e) == nil { // a torn line is skipped
			list = append(list, e)
		}
	}
	h.entries[profileID] = list
	return list, nil
}

func (h *History) rewrite(path string, list []HistoryEntry) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	for _, e := range list {
		if err := enc.Encode(e); err != nil {
			return fmt.Errorf("encode history: %w", err)
		}
	}
	return WriteFile(path, b.Bytes())
}

func appendLine(path string, e any) error {
	line, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("encode history: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create history dir: %w", err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0o600) //nolint:gosec // checked profile ID
	if err != nil {
		return fmt.Errorf("open history: %w", err)
	}
	line = append(line, '\n')
	torn, err := endsTorn(f)
	if err != nil {
		_ = f.Close()
		return fmt.Errorf("read history: %w", err)
	}
	if torn { // glued to it, this line would be lost too
		line = append([]byte{'\n'}, line...)
	}
	if _, err := f.Write(line); err != nil {
		_ = f.Close()
		return fmt.Errorf("write history: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("write history: %w", err)
	}
	return nil
}
