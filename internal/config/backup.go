package config

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sync"
	"time"
)

// How many copies stay: one of each of the last days with a copy, and one of
// each of the last months.
const (
	backupDays   = 7
	backupMonths = 12
)

const backupStamp = "20060102-150405"

var (
	backupNameRe = regexp.MustCompile(`^ember-studio-(\d{8}-\d{6})\.zip$`)
	// backupFileRe is what a copy may hold. Passwords of connections are in
	// the keyring of the system and never in these files.
	backupFileRe = regexp.MustCompile(`^(?:connections\.json|settings\.json|` +
		`(?:history|versions)/[0-9a-f]{1,64}\.jsonl|drafts/[0-9a-f]{1,64}\.json)$`)
)

var (
	// ErrNothingToCopy is returned when the program has no data yet.
	ErrNothingToCopy = errors.New("nothing to copy")
	// ErrBadBackup is returned for a file that is not a copy of our data.
	ErrBadBackup = errors.New("not a backup")
)

// Backup is a copy of the local data in a folder.
type Backup struct {
	Name string    `json:"name"`
	Time time.Time `json:"time"`
	Size int64     `json:"size"`
}

// section is a file, or a folder with files, that one store writes. It is
// read under the lock of that store: on Windows a file that is being read
// cannot be replaced.
type section struct {
	name string
	mu   *sync.Mutex
}

// Backups copies the local data of the program to zip files: connections,
// settings, histories, drafts and versions.
type Backups struct {
	base     string
	sections []section
	mu       sync.Mutex // one copy at a time
}

// NewBackups returns the backups of the stores that keep their files in base.
func NewBackups(base string, p *Store, s *SettingsFile, h *History, d *Drafts, v *Versions) *Backups {
	return &Backups{base: base, sections: []section{
		{"connections.json", &p.mu},
		{"settings.json", &s.mu},
		{"history", &h.mu},
		{"drafts", &d.mu},
		{"versions", &v.mu},
	}}
}

// closedBackups is for the time before the stores are open.
func closedBackups(base string) *Backups {
	return NewBackups(base, &Store{}, &SettingsFile{}, &History{}, &Drafts{}, &Versions{})
}

// DefaultDir is where the copies go when no folder is chosen.
func (b *Backups) DefaultDir() string { return filepath.Join(b.base, "backups") }

// Create writes a copy to dir and removes the copies that are too old.
func (b *Backups) Create(dir string, now time.Time) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	data, err := b.pack(now)
	if err != nil {
		return err
	}
	if err := WriteFile(filepath.Join(dir, "ember-studio-"+now.Format(backupStamp)+".zip"), data); err != nil {
		return fmt.Errorf("write backup: %w", err)
	}
	list, err := b.List(dir)
	if err != nil {
		return err
	}
	for _, old := range outdated(list, now) {
		_ = os.Remove(filepath.Join(dir, old.Name)) // tried again after the next copy
	}
	return nil
}

// Daily writes a copy to dir unless there is one of today.
func (b *Backups) Daily(dir string, now time.Time) (made bool, err error) {
	list, err := b.List(dir)
	if err != nil {
		return false, err
	}
	if len(list) > 0 && day(list[0].Time) == day(now) {
		return false, nil
	}
	err = b.Create(dir, now)
	if errors.Is(err, ErrNothingToCopy) {
		return false, nil
	}
	return err == nil, err
}

// List returns the copies in dir, the newest first.
func (b *Backups) List(dir string) ([]Backup, error) {
	files, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("list backups: %w", err)
	}
	out := []Backup{}
	for _, f := range files {
		m := backupNameRe.FindStringSubmatch(f.Name())
		if m == nil {
			continue
		}
		at, err := time.ParseInLocation(backupStamp, m[1], time.Local)
		if err != nil {
			continue
		}
		info, err := f.Info()
		if err != nil {
			continue // removed meanwhile
		}
		out = append(out, Backup{Name: f.Name(), Time: at, Size: info.Size()})
	}
	slices.SortFunc(out, func(a, b Backup) int { return b.Time.Compare(a.Time) })
	return out, nil
}

func day(t time.Time) string { return t.Format("20060102") }

// outdated picks the copies to remove from a list with the newest first. All
// copies of today stay: one may have been made before a restore.
func outdated(list []Backup, now time.Time) []Backup {
	days, months := map[string]bool{}, map[string]bool{}
	var out []Backup
	for _, b := range list {
		d, m := day(b.Time), b.Time.Format("200601")
		keep := d == day(now)
		if !days[d] && len(days) < backupDays {
			days[d], keep = true, true
		}
		if !months[m] && len(months) < backupMonths {
			months[m], keep = true, true
		}
		if !keep {
			out = append(out, b)
		}
	}
	return out
}

// pack puts the data into a zip.
func (b *Backups) pack(now time.Time) ([]byte, error) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	n := 0
	for _, s := range b.sections {
		files, err := s.read(b.base)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			w, err := z.CreateHeader(&zip.FileHeader{Name: f.name, Method: zip.Deflate, Modified: now})
			if err != nil {
				return nil, fmt.Errorf("pack backup: %w", err)
			}
			if _, err := w.Write(f.data); err != nil {
				return nil, fmt.Errorf("pack backup: %w", err)
			}
			n++
		}
	}
	if err := z.Close(); err != nil {
		return nil, fmt.Errorf("pack backup: %w", err)
	}
	if n == 0 {
		return nil, ErrNothingToCopy
	}
	return buf.Bytes(), nil
}

// localFile is a file of the program, by its name in a backup.
type localFile struct {
	name string
	data []byte
}

func (s section) read(base string) ([]localFile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	names := []string{s.name}
	entries, err := os.ReadDir(filepath.Join(base, s.name))
	if err == nil {
		names = names[:0]
		for _, e := range entries {
			names = append(names, path.Join(s.name, e.Name()))
		}
	}
	var out []localFile
	for _, name := range names {
		if !backupFileRe.MatchString(name) {
			continue // unread files put aside, temporary ones
		}
		data, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(name))) //nolint:gosec // our own files
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read for backup: %w", err)
		}
		out = append(out, localFile{name: name, data: data})
	}
	return out, nil
}
