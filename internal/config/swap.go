package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// Files of a change of several files at once: the new ones, the replaced
// ones and the journal, which is there only while the files change places.
const (
	swapDir     = "restore"
	swapNew     = "new"
	swapOld     = "old"
	swapJournal = "journal.json"
)

// ErrRestoreInterrupted is returned when the program was stopped in the
// middle of a restore; the files are again as they were before it.
var ErrRestoreInterrupted = errors.New("restore was interrupted, the previous data are back")

// swapped is a file in the journal.
type swapped struct {
	Name    string `json:"name"`
	Existed bool   `json:"existed"` // there was one to put back
}

// swapper changes several files in base as one. rename is os.Rename; tests
// make it fail.
type swapper struct {
	base   string
	rename func(from, to string) error
}

func (s swapper) path(parts ...string) string {
	return filepath.Join(append([]string{s.base, swapDir}, parts...)...)
}

func (s swapper) target(name string) string { return filepath.Join(s.base, filepath.FromSlash(name)) }

// swap gives the files new contents, nil removes one. All is written before
// the first file is touched: a full disk is found then. After that files are
// only renamed, and an error puts back those that were.
func (s swapper) swap(files map[string][]byte) error {
	journal, err := s.prepare(files)
	if err != nil {
		_ = os.RemoveAll(s.path()) // nothing of value there yet
		return err
	}
	err = s.exchange(journal, files)
	if err == nil {
		err = os.Remove(s.path(swapJournal)) // from here on the new files stay
	}
	if err != nil {
		if back := s.putBack(journal); back != nil {
			return errors.Join(err, back) // the folder has what is not put back
		}
	}
	_ = os.RemoveAll(s.path()) // cleared before the next one too
	return err
}

// prepare writes the new files and the journal.
func (s swapper) prepare(files map[string][]byte) ([]swapped, error) {
	if err := os.RemoveAll(s.path()); err != nil {
		return nil, fmt.Errorf("clear restore folder: %w", err)
	}
	journal := make([]swapped, 0, len(files))
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if data := files[name]; data != nil {
			if err := WriteFile(s.path(swapNew, filepath.FromSlash(name)), data); err != nil {
				return nil, err
			}
		}
		_, err := os.Lstat(s.target(name))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("look at %s: %w", name, err)
		}
		journal = append(journal, swapped{Name: name, Existed: err == nil})
	}
	data, err := json.Marshal(journal)
	if err != nil {
		return nil, fmt.Errorf("encode restore journal: %w", err)
	}
	return journal, WriteFile(s.path(swapJournal), data)
}

func (s swapper) exchange(journal []swapped, files map[string][]byte) error {
	for _, f := range journal {
		if f.Existed {
			if err := s.move(s.target(f.Name), s.path(swapOld, filepath.FromSlash(f.Name))); err != nil {
				return err
			}
		}
		if files[f.Name] == nil {
			continue
		}
		if err := s.move(s.path(swapNew, filepath.FromSlash(f.Name)), s.target(f.Name)); err != nil {
			return err
		}
	}
	return nil
}

func (s swapper) move(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}
	if err := s.rename(from, to); err != nil {
		return fmt.Errorf("move: %w", err)
	}
	return nil
}

// putBack undoes an exchange stopped at any point. The journal goes in any
// case: a later start must not undo what is done after this one.
func (s swapper) putBack(journal []swapped) error {
	var errs []error
	for _, f := range journal {
		err := os.Rename(s.path(swapOld, filepath.FromSlash(f.Name)), s.target(f.Name))
		if errors.Is(err, fs.ErrNotExist) {
			err = nil // not moved yet, or there was none
			if !f.Existed {
				err = os.Remove(s.target(f.Name))
			}
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, fmt.Errorf("put back %s: %w", f.Name, err))
		}
	}
	if err := os.Remove(s.path(swapJournal)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		errs = append(errs, fmt.Errorf("remove restore journal: %w", err))
	}
	return errors.Join(errs...)
}

// recoverSwap puts the files back when the program was stopped in the middle
// of a swap, and tells of it by ErrRestoreInterrupted.
func (s swapper) recoverSwap() error {
	data, err := os.ReadFile(s.path(swapJournal))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read restore journal: %w", err)
	}
	var journal []swapped
	if err := json.Unmarshal(data, &journal); err != nil {
		return errors.Join(fmt.Errorf("decode restore journal: %w", err), os.Remove(s.path(swapJournal)))
	}
	if err := s.putBack(journal); err != nil {
		return err
	}
	_ = os.RemoveAll(s.path()) // cleared before the next one too
	return ErrRestoreInterrupted
}
