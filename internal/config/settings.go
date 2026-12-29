package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"
)

// Settings are the choices that belong to the program, not to a profile.
// A zero value means that nothing was chosen: the frontend has the
// defaults. Fields of other versions are ignored.
type Settings struct {
	Theme string `json:"theme"` // light, dark or system
	// Scale is the size of the interface in percent; 0 is the default, 100.
	Scale    int      `json:"scale"`
	CodeFont CodeFont `json:"codeFont"`
	GridFont GridFont `json:"gridFont"`
	// DateFormat is how grids, the clipboard and export show dates: dmy
	// (dd.mm.yyyy, the default) or iso (yyyy-mm-dd).
	DateFormat string `json:"dateFormat"`
	// DecimalMark separates the fraction in numbers for a spreadsheet, in CSV
	// and copied as a table: comma (the default) or point.
	DecimalMark string `json:"decimalMark"`
	// TriggerView is how the trigger editor opens: text (the default), the
	// whole statement, or form, the header apart from the body.
	TriggerView string `json:"triggerView"`
	// EndIdleTx rolls back editor transactions without changes after some
	// minutes without use.
	EndIdleTx bool `json:"endIdleTx"`
	// Panels are sizes in pixels and flags (0, 1) of panels, by name.
	Panels map[string]int `json:"panels"`
	// Favorites are the objects kept at hand. A map by profile would be
	// natural, but the bindings of Wails break a map of lists.
	Favorites []Favorite `json:"favorites"`
	// Snippets are texts that completion offers by a short name.
	Snippets []Snippet `json:"snippets"`
	// BackupsOff stops the daily copies of the local data.
	BackupsOff bool `json:"backupsOff"`
	// BackupDir is the folder of the copies; empty for the default one.
	BackupDir string `json:"backupDir"`
}

// Snippet is a text with places to fill, $1 or ${1:default}.
type Snippet struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

// Favorite is an object of the database of a profile.
type Favorite struct {
	Profile string `json:"profile"` // ID
	Kind    string `json:"kind"`
	Name    string `json:"name"`
}

// CodeFont is the font of editors and other SQL texts.
type CodeFont struct {
	Family    string `json:"family"` // empty for the bundled font
	Size      int    `json:"size"`
	Ligatures bool   `json:"ligatures"`
}

// GridFont is the font of data grids.
type GridFont struct {
	Family string `json:"family"` // empty as the interface, "code" as the code
	Size   int    `json:"size"`
}

// SettingsFile keeps the settings in a JSON file.
type SettingsFile struct {
	path string
	mu   sync.Mutex
}

// NewSettingsFile returns the settings kept at path.
func NewSettingsFile(path string) *SettingsFile {
	return &SettingsFile{path: path}
}

// Load reads the settings; zero ones if there is no file. A file that is
// not valid JSON is put aside as <path>.bad, so that the next save does not
// destroy what somebody edited by hand, and the error is returned once.
func (f *SettingsFile) Load() (Settings, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	empty := Settings{Panels: map[string]int{}, Favorites: []Favorite{}, Snippets: []Snippet{}}
	data, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return empty, nil
	}
	if err != nil {
		return empty, fmt.Errorf("read settings: %w", err)
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return empty, errors.Join(fmt.Errorf("parse settings: %w", err), os.Rename(f.path, f.path+".bad"))
	}
	if s.Panels == nil {
		s.Panels = empty.Panels
	}
	if s.Favorites == nil {
		s.Favorites = empty.Favorites
	}
	if s.Snippets == nil {
		s.Snippets = empty.Snippets
	}
	return s, nil
}

// Save replaces the settings.
func (f *SettingsFile) Save(s Settings) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	if err := WriteFile(f.path, append(data, '\n')); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	return nil
}
