package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/demen1n/ember-studio/internal/diag"
	"github.com/demen1n/ember-studio/internal/update"
)

// About is the build and the computer it runs on, for a report of a fault.
type About struct {
	Version string      `json:"version"`
	System  diag.System `json:"system"`
}

// About describes the program and the computer.
func (a *App) About() About {
	return About{Version: BuildVersion(), System: diag.ReadSystem()}
}

// UpdateCheck is the answer about a new version.
type UpdateCheck struct {
	Latest string `json:"latest"`
	Newer  bool   `json:"newer"` // than this build
	// Known is false for a build without a version: there is nothing to compare.
	Known bool `json:"known"`
}

// updateTimeout bounds the wait for GitHub: a closed network may not answer.
const updateTimeout = 15 * time.Second

// CheckUpdate asks GitHub for the latest release. Only the button calls it.
func (a *App) CheckUpdate() (_ UpdateCheck, err error) {
	sp := a.ops.Start("update.check")
	defer func() { sp.End(err, errAttrs) }()
	ctx, cancel := context.WithTimeout(a.ctx, updateTimeout)
	defer cancel()
	latest, err := update.Latest(ctx, http.DefaultClient, a.updateURL)
	if err != nil {
		return UpdateCheck{}, updateError(err)
	}
	v := BuildVersion()
	return UpdateCheck{
		Latest: latest,
		Newer:  update.Newer(latest, v),
		Known:  update.Known(v),
	}, nil
}

func updateError(err error) error {
	var status *update.StatusError
	switch {
	case errors.As(err, &status):
		return fmt.Errorf("GitHub не сообщил версию: %w", err)
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("GitHub не ответил за %d с: %w", int(updateTimeout.Seconds()), err)
	}
	return fmt.Errorf("не удалось узнать версию на GitHub: %w", err)
}

// Pages of the project that the program opens in the browser. The frontend
// names a page and never an address.
var pages = map[string]string{
	"releases": "https://github.com/demen1n/ember-studio/releases",
	"issue":    "https://github.com/demen1n/ember-studio/issues/new/choose",
}

// ErrUnknownPage is returned for a page that is not of the project.
var ErrUnknownPage = errors.New("unknown page")

// OpenPage opens a page of the project in the browser.
func (a *App) OpenPage(name string) error {
	url, ok := pages[name]
	if !ok {
		return fmt.Errorf("%w: %q", ErrUnknownPage, name)
	}
	a.ui.OpenURL(url)
	return nil
}

// PreviousCrash tells when the previous run crashed, "" if it did not. It
// answers once: a reload of the window is not news.
func (a *App) PreviousCrash() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	at := a.crashed
	a.crashed = time.Time{}
	if at.IsZero() {
		return ""
	}
	return at.Format(time.RFC3339)
}
