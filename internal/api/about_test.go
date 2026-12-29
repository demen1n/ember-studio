package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// urlUI remembers the addresses opened in the browser.
type urlUI struct {
	noUI
	urls []string
}

func (u *urlUI) OpenURL(url string) { u.urls = append(u.urls, url) }

func TestAbout(t *testing.T) {
	t.Parallel()

	got := newTestApp(t).About()
	assert.NotEmpty(t, got.Version)
	assert.NotEmpty(t, got.System.OS)
	assert.NotEmpty(t, got.System.Arch)
	assert.NotEmpty(t, got.System.Go)
}

func TestCheckUpdate(t *testing.T) {
	t.Parallel()

	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"tag_name":"v999.0.0"}`))
	}))
	defer srv.Close()
	app := newTestApp(t)
	app.updateURL = srv.URL

	got, err := app.CheckUpdate()
	require.NoError(t, err)
	assert.Equal(t, "v999.0.0", got.Latest)
	assert.Equal(t, got.Known, got.Newer, "newer than any build that has a version")

	status = http.StatusForbidden
	_, err = app.CheckUpdate()
	require.ErrorContains(t, err, "GitHub не сообщил версию")

	srv.Close()
	_, err = app.CheckUpdate()
	require.ErrorContains(t, err, "не удалось узнать версию")
}

func TestOpenPage(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	ui := &urlUI{}
	app.ui = ui
	for name, url := range pages {
		require.NoError(t, app.OpenPage(name))
		assert.Equal(t, url, ui.urls[len(ui.urls)-1])
	}
	require.ErrorIs(t, app.OpenPage("https://example.com"), ErrUnknownPage)
	assert.Len(t, ui.urls, len(pages))
}

func TestPreviousCrash(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	assert.Empty(t, app.PreviousCrash())
	app.crashed = time.Date(2026, 12, 28, 22, 34, 15, 0, time.UTC)
	assert.Equal(t, "2026-12-28T22:34:15Z", app.PreviousCrash())
	assert.Empty(t, app.PreviousCrash(), "told once")
}
