package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Types of drafts that are more than their type; the others are tools with
// one tab per connection, such as the search.
const (
	DraftSQL    = "" // also every draft saved before the other types
	DraftObject = "object"
	DraftScript = "script"
)

// Draft is a tab of the workspace kept across restarts: an SQL editor with
// its query tabs, an object, a script or a tool.
type Draft struct {
	ID   string `json:"id"`
	Type string `json:"type,omitempty"`
	Open bool   `json:"open,omitempty"` // the tab that was shown

	// Kind and Name are the object of an object tab.
	Kind string `json:"kind,omitempty"`
	Name string `json:"name,omitempty"`

	Script *ScriptDraft `json:"script,omitempty"`

	Title  string     `json:"title"`
	Tabs   []DraftTab `json:"tabs,omitempty"`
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

// ScriptDraft is the text of a script tab. A script without edits is only a
// path: the file has the text.
type ScriptDraft struct {
	Path     string `json:"path"`
	Encoding string `json:"encoding"`
	Edited   bool   `json:"edited"`
	Text     string `json:"text"`
	// Saved is the text of the file now. It is filled on load, not stored.
	Saved string `json:"saved,omitempty"`
}

// Drafts keeps the tabs of each profile in dir/<profileID>.json.
type Drafts struct {
	dir string
}

// NewDrafts returns a drafts store in dir.
func NewDrafts(dir string) *Drafts {
	return &Drafts{dir: dir}
}

// Load returns the saved tabs of a profile; none if nothing was saved. A
// file that cannot be decoded is set aside: the next save would replace it.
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
		return nil, errors.Join(fmt.Errorf("decode drafts: %w", err), os.Rename(path, path+".broken"))
	}
	for i := range out {
		out[i].normalize()
	}
	return out, nil
}

// normalize gives every editor at least one tab and a valid open tab.
func (d *Draft) normalize() {
	if d.Type != DraftSQL {
		return
	}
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
