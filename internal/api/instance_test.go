package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v2/pkg/options"
)

type raiseUI struct {
	noUI
	raised int
}

func (u *raiseUI) Raise() { u.raised++ }

type panicUI struct{ noUI }

func (panicUI) Raise() { panic("no window") }

func TestSingleInstance(t *testing.T) {
	t.Parallel()

	t.Run("raises the window", func(t *testing.T) {
		t.Parallel()
		app := newTestApp(t)
		ui := &raiseUI{}
		app.ui = ui
		lock := SingleInstance(app.App)
		assert.NotEmpty(t, lock.UniqueId)
		lock.OnSecondInstanceLaunch(options.SecondInstanceData{})
		assert.Equal(t, 1, ui.raised)
	})
	t.Run("before startup", func(t *testing.T) {
		t.Parallel()
		app := newTestApp(t)
		assert.NotPanics(t, func() {
			SingleInstance(app.App).OnSecondInstanceLaunch(options.SecondInstanceData{})
		})
	})
	t.Run("a panic does not end the program", func(t *testing.T) {
		t.Parallel()
		app := newTestApp(t)
		app.ui = panicUI{}
		assert.NotPanics(t, func() {
			SingleInstance(app.App).OnSecondInstanceLaunch(options.SecondInstanceData{})
		})
	})
}
