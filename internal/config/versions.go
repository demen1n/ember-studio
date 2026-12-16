package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"
	"time"
)

// ErrNoVersion is returned for a version that is not in the file.
var ErrNoVersion = errors.New("no such local version")

// Version is a compiled source kept on this computer because the database
// did not take it.
type Version struct {
	ID   int       `json:"-"` // line number in the file, from 1
	Time time.Time `json:"time"`
	User string    `json:"user"`
	Kind string    `json:"kind"`
	Name string    `json:"name"`
	Part int       `json:"part"`
	SQL  string    `json:"sql"`
}

// Versions keeps object versions per profile in JSON-lines files. Files
// are only appended to, so the ID of a version does not change.
type Versions struct {
	dir string
	mu  sync.Mutex
}

// NewVersions returns a version store in dir.
func NewVersions(dir string) *Versions {
	return &Versions{dir: dir}
}

// Add appends versions to the file of a profile.
func (s *Versions) Add(profileID string, list ...Version) error {
	path, err := profileFile(s.dir, profileID, ".jsonl")
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range list {
		if err := appendLine(path, v); err != nil {
			return err
		}
	}
	return nil
}

// List returns the versions of an object, the oldest first.
func (s *Versions) List(profileID, kind, name string) ([]Version, error) {
	all, err := s.read(profileID)
	if err != nil {
		return nil, err
	}
	var out []Version
	for _, v := range all {
		if v.Kind == kind && v.Name == name {
			out = append(out, v)
		}
	}
	return out, nil
}

// Get returns a version by its ID.
func (s *Versions) Get(profileID string, id int) (Version, error) {
	all, err := s.read(profileID)
	if err != nil {
		return Version{}, err
	}
	for _, v := range all {
		if v.ID == id {
			return v, nil
		}
	}
	return Version{}, fmt.Errorf("%w: %d", ErrNoVersion, id)
}

func (s *Versions) read(profileID string) ([]Version, error) {
	path, err := profileFile(s.dir, profileID, ".jsonl")
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	data, err := os.ReadFile(path) //nolint:gosec // the path is built from a checked profile ID
	s.mu.Unlock()
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read local versions: %w", err)
	}

	var out []Version
	id := 0
	for line := range bytes.Lines(data) {
		id++
		v := Version{}
		if json.Unmarshal(line, &v) != nil {
			continue // a torn line keeps its number
		}
		v.ID = id
		out = append(out, v)
	}
	return out, nil
}
