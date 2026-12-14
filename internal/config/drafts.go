package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Draft is an SQL editor kept across restarts: its query tabs.
type Draft struct {
	ID     string     `json:"id"`
	Title  string     `json:"title"`
	Tabs   []DraftTab `json:"tabs"`
	Active int        `json:"active"` // index of the open tab
	// Text is the editor text of drafts saved before query tabs: Load
	// turns it into the only tab.
	Text string `json:"text,omitempty"`
}

// DraftTab is a query tab of an editor.
type DraftTab struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// Drafts keeps the SQL tabs of each profile in dir/<profileID>.json.
type Drafts struct {
	dir string
}

// NewDrafts returns a drafts store in dir.
func NewDrafts(dir string) *Drafts {
	return &Drafts{dir: dir}
}

// Load returns the saved tabs of a profile; none if nothing was saved.
func (d *Drafts) Load(profileID string) ([]Draft, error) {
	path, err := profileFile(d.dir, profileID, ".json")
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path) //nolint:gosec // the path is built from a checked profile ID
	if errors.Is(err, fs.ErrNotExist) {
		return []Draft{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read drafts: %w", err)
	}

	var out []Draft
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("decode drafts: %w", err)
	}
	for i := range out {
		out[i].normalize()
	}
	return out, nil
}

// normalize gives every editor at least one tab and a valid open tab.
func (d *Draft) normalize() {
	if len(d.Tabs) == 0 {
		d.Tabs = []DraftTab{{Text: d.Text}}
	}
	d.Text = ""
	if d.Active < 0 || d.Active >= len(d.Tabs) {
		d.Active = 0
	}
}

// Save replaces the saved tabs of a profile.
func (d *Drafts) Save(profileID string, drafts []Draft) error {
	path, err := profileFile(d.dir, profileID, ".json")
	if err != nil {
		return err
	}
	data, err := json.Marshal(drafts)
	if err != nil {
		return fmt.Errorf("encode drafts: %w", err)
	}
	if err := writeFile(path, data); err != nil {
		return fmt.Errorf("save drafts: %w", err)
	}
	return nil
}
