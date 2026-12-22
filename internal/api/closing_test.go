package api

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// closeUI records events and quits.
type closeUI struct {
	noUI
	events []string
	quits  int
}

func (u *closeUI) Emit(event string, _ ...any) { u.events = append(u.events, event) }

func (u *closeUI) Quit() { u.quits++ }

func TestBeforeClose(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		conns   int
		prepare func(a *App)
		prevent bool
		asks    int
	}{
		{name: "no connections", prepare: func(*App) {}},
		{name: "asks the frontend", conns: 1, prepare: func(*App) {}, prevent: true, asks: 1},
		{
			name: "asks again while waiting", conns: 1,
			prepare: func(a *App) { a.BeforeClose(t.Context()) }, prevent: true, asks: 2,
		},
		{name: "frontend agreed", conns: 1, prepare: func(a *App) { a.Quit() }},
		{
			name: "frontend does not answer", conns: 1,
			prepare: func(a *App) { a.closeAsked = time.Now().Add(-2 * closeAnswerIn) },
		},
		{
			name: "user cancelled long ago", conns: 1,
			prepare: func(a *App) {
				a.closeAsked = time.Now().Add(-2 * closeAnswerIn)
				a.HoldClose()
			},
			prevent: true, asks: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			app := newTestApp(t)
			ui := &closeUI{}
			app.ui = ui
			if tt.conns > 0 {
				app.conns["c1"] = &session{}
			}
			tt.prepare(app.App)
			assert.Equal(t, tt.prevent, app.BeforeClose(t.Context()))
			assert.Len(t, ui.events, tt.asks)
		})
	}
}

func TestQuit(t *testing.T) {
	t.Parallel()
	app := newTestApp(t)
	ui := &closeUI{}
	app.ui = ui
	app.Quit()
	assert.Equal(t, 1, ui.quits)
}
