package api

import (
	"context"
	"fmt"
	"time"

	"github.com/demen1n/ember-studio/internal/config"
)

// scriptWait limits how long the tabs wait for script files: a network
// drive that is gone may take minutes to say so.
const scriptWait = 3 * time.Second

// Drafts returns the saved tabs of a profile, with the texts of script files
// as they are now.
func (a *App) Drafts(profileID string) ([]config.Draft, error) {
	drafts, err := a.drafts.Load(profileID)
	if err != nil {
		a.log.Error("drafts not read", fileErrAttrs(err)...)
		return nil, fmt.Errorf("вкладки прошлого сеанса не прочитаны, их файл сохраняется с расширением .broken: %w", err)
	}
	return a.fillScripts(drafts, readScript, scriptWait), nil
}

// SaveDrafts keeps the tabs of a profile for the next start.
func (a *App) SaveDrafts(profileID string, drafts []config.Draft) error {
	if err := a.drafts.Save(profileID, drafts); err != nil {
		a.log.Error("drafts not saved", fileErrAttrs(err)...)
		return err
	}
	return nil
}

// fillScripts reads the files of the script tabs, all at once and no longer
// than wait. A tab with edits stays even without its file; one without edits
// has nothing to show then and goes.
func (a *App) fillScripts(drafts []config.Draft, read func(string) (*ScriptFile, error), wait time.Duration) []config.Draft {
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	files := make([]chan *ScriptFile, len(drafts))
	for i, d := range drafts {
		files[i] = make(chan *ScriptFile, 1)
		if d.Script != nil && d.Script.Path != "" {
			go func() {
				defer a.logPanic("read script draft")
				defer close(files[i])
				if f, err := read(d.Script.Path); err == nil {
					files[i] <- f
				}
			}()
		}
	}

	out := make([]config.Draft, 0, len(drafts))
	for i, d := range drafts {
		if d.Script == nil || d.Script.Path == "" {
			out = append(out, d)
			continue
		}
		f := waitFile(ctx, files[i])
		if f == nil {
			a.log.Warn("script of a saved tab is not read", "edited", d.Script.Edited, "late", ctx.Err() != nil)
		} else {
			fillScript(d.Script, f)
		}
		if f != nil || d.Script.Edited {
			out = append(out, d)
		}
	}
	return out
}

// waitFile returns a file that is read, nil if it is not when ctx ends.
func waitFile(ctx context.Context, c <-chan *ScriptFile) *ScriptFile {
	select {
	case f := <-c:
		return f
	case <-ctx.Done():
	}
	select {
	case f := <-c: // both were ready
		return f
	default:
		return nil
	}
}

// fillScript puts the text of the file into a draft; edits stay.
func fillScript(s *config.ScriptDraft, f *ScriptFile) {
	s.Saved = f.Text
	if !s.Edited {
		s.Text, s.Encoding = f.Text, f.Encoding
	}
}
