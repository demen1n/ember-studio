package api

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/demen1n/ember-studio/internal/diag"
)

// rejectUI records rejected calls.
type rejectUI struct {
	noUI
	id, msg string
}

func (u *rejectUI) RejectCall(id, msg string) { u.id, u.msg = id, msg }

// dispatch does what the dispatcher of Wails does with a call.
func dispatch(l *WailsLogger, message string, call func() error) {
	var err error
	defer func() {
		if e := recover(); e != nil {
			err = fmt.Errorf("%v", e)
		}
		if err != nil {
			l.Error(fmt.Sprintf("process message error: %s -> %s", message, err))
		}
	}()
	err = call()
}

func TestWailsLoggerPanic(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	ui := &rejectUI{}
	app.ui = ui
	const call = `C{"name":"api.App.Connect","args":["p1","s3cret -> {"],"callbackID":"api.App.Connect-42"}`
	l := NewWailsLogger(app.App)
	dispatch(l, call, func() error { panic("value Иванов") })
	l.Error("value Иванов") // the window logs the error once more

	assert.Equal(t, "api.App.Connect-42", ui.id, "the frontend gets an answer")
	assert.NotEmpty(t, ui.msg)
	log := app.logs.String()
	assert.Contains(t, log, "where=api.App.Connect")
	assert.Contains(t, log, "TestWailsLoggerPanic", "the stack shows where it happened")
	assert.Empty(t, l.failed)
	for _, leak := range []string{"s3cret", "Иванов"} {
		assert.NotContains(t, log+ui.msg, leak)
	}
}

func TestWailsLoggerOther(t *testing.T) {
	t.Parallel()

	tests := []struct{ name, message, has string }{
		{"answered call", `process message error: C{"name":"api.App.X","args":["s3cret"],"callbackID":"1"} -> bad s3cret`, "call=api.App.X"},
		{"broken call", `process message error: C{"name":s3cret`, "call=unknown"},
		{"other message", `process message error: EX{"s3cret"} -> bad`, "process message error"},
		{"other error", `cannot open '/home/s3cret'`, "cannot open ?"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			app := newTestApp(t)
			ui := &rejectUI{}
			app.ui = ui
			NewWailsLogger(app.App).Error(tt.message)
			assert.Contains(t, app.logs.String(), tt.has)
			assert.NotContains(t, app.logs.String(), "s3cret")
			assert.Empty(t, ui.id)
		})
	}
}

func TestErrAttrsPanic(t *testing.T) {
	t.Parallel()

	explode := func() (err error) {
		defer diag.Recover(&err)
		panic("value Иванов")
	}
	line := logLine(errAttrs(fmt.Errorf("load: %w", explode())))
	assert.Contains(t, line, "panic=string")
	assert.Contains(t, line, "TestErrAttrsPanic")
	assert.NotContains(t, line, "Иванов")
}

func TestLogPanic(t *testing.T) {
	t.Parallel()

	app := newTestApp(t)
	require.NotPanics(t, func() {
		defer app.logPanic("summary")
		panic("value Иванов")
	})
	assert.Contains(t, app.logs.String(), "where=summary")
	assert.NotContains(t, app.logs.String(), "Иванов")
}
