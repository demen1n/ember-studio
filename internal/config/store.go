package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// ErrNotFound is returned when no profile has the requested ID.
var ErrNotFound = errors.New("profile not found")

// file is the on-disk layout of the profiles file.
type file struct {
	Profiles []Profile `json:"profiles"`
}

// Store keeps connection profiles in a JSON file. It is safe for concurrent use.
type Store struct {
	path string

	mu       sync.Mutex
	profiles []Profile
	// unread is why the profiles still in the file are not here: writing
	// would destroy them.
	unread error
}

// DefaultPath returns the profiles file in the user config directory.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("user config dir: %w", err)
	}
	return filepath.Join(dir, appDir, "connections.json"), nil
}

// Open loads the profiles file at path. A missing file means no profiles.
// With an error the store is empty but usable: a file that is not valid JSON
// is put aside as <path>.bad; one that cannot be read stays, and nothing is
// saved over it until the next start.
func Open(path string) (*Store, error) {
	s := &Store{path: path}

	data, err := os.ReadFile(path) //nolint:gosec // the path comes from the user config dir
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		s.unread = fmt.Errorf("read profiles: %w", err)
		return s, s.unread
	}

	var f file
	if err := json.Unmarshal(data, &f); err != nil {
		err = fmt.Errorf("parse profiles %s: %w", path, err)
		if rerr := os.Rename(path, path+".bad"); rerr != nil {
			err = errors.Join(err, rerr)
			s.unread = err
		}
		return s, err
	}
	s.profiles = f.Profiles
	return s, nil
}

// List returns all profiles sorted by name.
func (s *Store) List() []Profile {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := slices.Clone(s.profiles)
	slices.SortFunc(out, func(a, b Profile) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out
}

// Get returns the profile with the given ID.
func (s *Store) Get(id string) (Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.index(id)
	if i < 0 {
		return Profile{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	return s.profiles[i], nil
}

// Save normalizes and validates p, assigns an ID to a new profile, and writes
// the file. It returns the stored profile.
func (s *Store) Save(p Profile) (Profile, error) {
	p.Normalize()
	if err := p.Validate(); err != nil {
		return Profile{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	profiles := slices.Clone(s.profiles)
	if p.ID == "" {
		id, err := newID()
		if err != nil {
			return Profile{}, err
		}
		p.ID = id
		profiles = append(profiles, p)
	} else {
		i := s.index(p.ID)
		if i < 0 {
			return Profile{}, fmt.Errorf("%w: %s", ErrNotFound, p.ID)
		}
		profiles[i] = p
	}

	if err := s.write(profiles); err != nil {
		return Profile{}, err
	}
	s.profiles = profiles
	return p, nil
}

// Delete removes the profile with the given ID.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := s.index(id)
	if i < 0 {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}

	profiles := slices.Delete(slices.Clone(s.profiles), i, i+1)
	if err := s.write(profiles); err != nil {
		return err
	}
	s.profiles = profiles
	return nil
}

func (s *Store) index(id string) int {
	return slices.IndexFunc(s.profiles, func(p Profile) bool { return p.ID == id })
}

// write replaces the profiles file.
func (s *Store) write(profiles []Profile) error {
	if s.unread != nil {
		return fmt.Errorf("the profiles on disk are kept as they are: %w", s.unread)
	}
	data, err := json.MarshalIndent(file{Profiles: profiles}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode profiles: %w", err)
	}
	if err := WriteFile(s.path, append(data, '\n')); err != nil {
		return fmt.Errorf("write profiles: %w", err)
	}
	return nil
}

func newID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate id: %w", err)
	}
	return hex.EncodeToString(b), nil
}
