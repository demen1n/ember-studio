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
		seq     uint64 // connections made so far
		prepare func(a *App)
		prevent bool
		asks    int
	}{
		{name: "no connection yet", prepare: func(*App) {}},
		{name: "asks the frontend", seq: 1, prepare: func(*App) {}, prevent: true, asks: 1},
		{
			name: "asks again while waiting", seq: 1,
			prepare: func(a *App) { a.BeforeClose(t.Context()) }, prevent: true, asks: 2,
		},
		{name: "frontend agreed", seq: 1, prepare: func(a *App) { a.Quit() }},
		{
			name: "frontend does not answer", seq: 1,
			prepare: func(a *App) { a.closeAsked = time.Now().Add(-2 * closeAnswerIn) },
		},
		{
			name: "user cancelled long ago", seq: 1,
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
			app.seq = tt.seq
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
