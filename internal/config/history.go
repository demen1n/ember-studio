package config

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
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

// History keeps executed statements per profile in JSON-lines files. No text
// is ever dropped: of old entries only the repeated runs are, see fold.
type History struct {
	dir    string
	foldAt int

	mu      sync.Mutex
	entries map[string][]HistoryEntry // loaded files, oldest first
}

// DefaultHistoryFold is how many entries a profile has before the repeats
// among the old ones are folded.
const DefaultHistoryFold = 10000

// foldAfter is how long every run is kept.
const foldAfter = 90 * 24 * time.Hour

// NewHistory returns a history store in dir that folds a file of more than
// foldAt entries.
func NewHistory(dir string, foldAt int) *History {
	return &History{dir: dir, foldAt: foldAt, entries: map[string][]HistoryEntry{}}
}

// Add appends an entry to the profile history. It does not read the file: the
// statement that was run would wait for that.
func (h *History) Add(profileID string, e HistoryEntry) error {
	path, err := profileFile(h.dir, profileID, ".jsonl")
	if err != nil {
		return err
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	if list, ok := h.entries[profileID]; ok {
		h.entries[profileID] = append(list, e)
	}
	return appendLine(path, e)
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

	list, err := readHistory(path)
	if err != nil {
		return nil, err
	}
	if len(list) > h.foldAt {
		if short := fold(list, time.Now().Add(-foldAfter)); len(short) < len(list) {
			// When it fails the file stays as it was, and is folded next time.
			if h.rewrite(path, short) == nil {
				list = short
			}
		}
	}
	h.entries[profileID] = list
	return list, nil
}

// readHistory reads a file line by line: whole, it would take as much memory
// again as its entries.
func readHistory(path string) ([]HistoryEntry, error) {
	f, err := os.Open(path) //nolint:gosec // the path is built from a checked profile ID
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read history: %w", err)
	}
	defer func() { _ = f.Close() }()
	var list []HistoryEntry
	for r := bufio.NewReaderSize(f, 1<<16); ; {
		line, err := r.ReadBytes('\n')
		var e HistoryEntry
		if json.Unmarshal(line, &e) == nil { // a torn line is skipped
			list = append(list, e)
		}
		if errors.Is(err, io.EOF) {
			return list, nil
		}
		if err != nil {
			return nil, fmt.Errorf("read history: %w", err)
		}
	}
}

// fold drops the entries before a time whose statement was run again later:
// the last run of every text stays.
func fold(list []HistoryEntry, before time.Time) []HistoryEntry {
	seen := make(map[string]bool, len(list))
	out := make([]HistoryEntry, 0, len(list))
	for _, e := range slices.Backward(list) {
		if !seen[e.SQL] || !e.Time.Before(before) {
			out = append(out, e)
		}
		seen[e.SQL] = true
	}
	slices.Reverse(out)
	return out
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
