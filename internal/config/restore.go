package config

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// restoreFile is a copy waiting to be restored: that happens at the start,
// before the stores read their files and the window writes its own.
const restoreFile = "restore.zip"

const settingsName = "settings.json"

// maxRestored bounds what is unpacked into memory.
const maxRestored = 2 << 30

// PlanRestore makes the next start restore a copy from dir.
func (b *Backups) PlanRestore(dir, name string) error {
	if !backupNameRe.MatchString(name) {
		return fmt.Errorf("%w: %q", ErrBadBackup, name)
	}
	data, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // the name is checked, the user chose the folder
	if err != nil {
		return fmt.Errorf("read backup: %w", err)
	}
	if _, err := unpack(data); err != nil {
		return err
	}
	if err := WriteFile(filepath.Join(b.base, restoreFile), data); err != nil {
		return fmt.Errorf("plan restore: %w", err)
	}
	return nil
}

// RestorePending tells whether ApplyRestore has something to do.
func RestorePending(base string) bool {
	for _, name := range []string{restoreFile, filepath.Join(swapDir, swapJournal)} {
		if _, err := os.Stat(filepath.Join(base, name)); err == nil {
			return true
		}
	}
	return false
}

// ApplyRestore restores the planned copy into base; done is false when there
// is none. Before that the present data are copied. Connections, settings and
// drafts become those of the copy, what it does not have is removed, but
// histories and versions are joined: what was run after the copy was made is
// not lost. After an error all files are as they were. It must run before the
// stores are opened, under LockData. A copy that cannot be restored is not
// tried again.
func ApplyRestore(base string, now time.Time) (done bool, err error) {
	return applyRestore(swapper{base: base, rename: os.Rename}, now)
}

func applyRestore(sw swapper, now time.Time) (done bool, err error) {
	if err := sw.recoverSwap(); err != nil {
		return false, err
	}
	base := sw.base
	planned := filepath.Join(base, restoreFile)
	data, err := os.ReadFile(planned) //nolint:gosec // our own file
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read planned restore: %w", err)
	}
	// First of all: a plan that stayed would undo later changes at every start.
	if err := os.Remove(planned); err != nil {
		return false, fmt.Errorf("take planned restore: %w", err)
	}
	files, err := unpack(data)
	if err != nil {
		return false, err
	}
	present, settingsErr := NewSettingsFile(filepath.Join(base, settingsName)).Load()

	b := closedBackups(base)
	err = b.Create(cmp.Or(present.BackupDir, b.DefaultDir()), now)
	if err != nil && !errors.Is(err, ErrNothingToCopy) && present.BackupDir != "" {
		err = b.Create(b.DefaultDir(), now) // the chosen folder may be on a disk that is away
	}
	if err != nil && !errors.Is(err, ErrNothingToCopy) {
		return false, fmt.Errorf("copy the present data before restore: %w", err)
	}

	changes, err := restored(base, files)
	if err != nil {
		return false, err
	}
	if settingsErr == nil {
		if changes[settingsName], err = keepBackupDir(changes[settingsName], present); err != nil {
			return false, err
		}
	}
	if err := sw.swap(changes); err != nil {
		return false, fmt.Errorf("restore: %w", err)
	}
	return true, nil
}

// restored is what the files in base become, nil for one to remove.
func restored(base string, files []localFile) (map[string][]byte, error) {
	out := map[string][]byte{}
	for _, s := range closedBackups(base).sections {
		present, err := s.read(base)
		if err != nil {
			return nil, err
		}
		for _, f := range present {
			if !strings.HasSuffix(f.name, ".jsonl") {
				out[f.name] = nil
			}
		}
	}
	for _, f := range files {
		out[f.name] = f.data
		if !strings.HasSuffix(f.name, ".jsonl") {
			continue
		}
		present, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(f.name))) //nolint:gosec // the name is checked by unpack
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("read for restore: %w", err)
		}
		out[f.name] = joinLines(present, f.data)
	}
	return out, nil
}

// keepBackupDir puts the present choice of where the copies go into restored
// settings: it belongs to this computer, not to the copy.
func keepBackupDir(data []byte, present Settings) ([]byte, error) {
	if data == nil && present.BackupDir == "" && !present.BackupsOff {
		return nil, nil
	}
	var s Settings
	if data != nil {
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, fmt.Errorf("%w: settings: %w", ErrBadBackup, err)
		}
	}
	s.BackupDir, s.BackupsOff = present.BackupDir, present.BackupsOff
	out, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode settings: %w", err)
	}
	return append(out, '\n'), nil
}

// joinLines joins two JSON-lines files by the time in the lines, each line
// once.
func joinLines(a, b []byte) []byte {
	type line struct {
		at   time.Time
		text string
	}
	var list []line
	seen := map[string]bool{}
	for _, data := range [][]byte{a, b} {
		for raw := range bytes.Lines(data) {
			text := string(bytes.TrimSpace(raw))
			var head struct {
				Time time.Time `json:"time"`
			}
			if seen[text] || json.Unmarshal([]byte(text), &head) != nil {
				continue // a torn line is of no use
			}
			seen[text] = true
			list = append(list, line{head.Time, text})
		}
	}
	slices.SortStableFunc(list, func(a, b line) int { return a.at.Compare(b.at) })
	var out bytes.Buffer
	for _, l := range list {
		out.WriteString(l.text)
		out.WriteByte('\n')
	}
	return out.Bytes()
}

// unpack reads a copy and checks that it is ours.
func unpack(data []byte) ([]localFile, error) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadBackup, err)
	}
	var out []localFile
	left := int64(maxRestored)
	for _, f := range z.File {
		if !backupFileRe.MatchString(f.Name) {
			return nil, fmt.Errorf("%w: unexpected file %q", ErrBadBackup, f.Name)
		}
		content, err := readZipped(f, left)
		if err != nil {
			return nil, err
		}
		left -= int64(len(content))
		if strings.HasSuffix(f.Name, ".json") && !json.Valid(content) {
			return nil, fmt.Errorf("%w: broken %s", ErrBadBackup, f.Name)
		}
		out = append(out, localFile{name: f.Name, data: content})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: it is empty", ErrBadBackup)
	}
	return out, nil
}

func readZipped(f *zip.File, limit int64) ([]byte, error) {
	r, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadBackup, err)
	}
	defer func() { _ = r.Close() }()
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadBackup, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%w: too large", ErrBadBackup)
	}
	return data, nil
}
