package main

import (
	"log/slog"
	"os"
	"runtime"
	"strings"
	"sync"
)

// showFailure tells in a window why the program does not start: a program
// with windows has no console to write to.
func showFailure(text string) {
	alert("Ember Studio не запускается", text)
}

// fatalLog is the output of the standard logger. Wails and WebView2 write
// there before they end the process with os.Exit: nothing returns to main
// then, and the user would see no window and no reason.
type fatalLog struct {
	log  *slog.Logger
	fail func() // shows the failure and ends the program
	once sync.Once
}

func (w *fatalLog) Write(p []byte) (int, error) {
	w.log.Warn("library", "msg", strings.TrimSpace(string(p)))
	if ending() {
		w.once.Do(w.fail)
	}
	return len(p), nil
}

// ending tells whether the caller is about to end the process: log.Fatal, or
// the handler of errors of WebView2, after which there is no window.
func ending() bool {
	pc := make([]uintptr, 32)
	frames := runtime.CallersFrames(pc[:runtime.Callers(2, pc)])
	for {
		f, more := frames.Next()
		if strings.HasPrefix(f.Function, "log.Fatal") || strings.HasSuffix(f.Function, "/edge.globalErrorHandler") {
			return true
		}
		if !more {
			return false
		}
	}
}

// failWindow is called when the window of the program cannot work.
func failWindow(logDir string) func() {
	return func() {
		showFailure("Не удалось открыть окно программы: ошибка компонента, который его показывает " +
			"(в Windows это WebView2 Runtime). Попробуйте перезагрузить компьютер или переустановить компонент.\n\n" +
			"Подробности в папке с логами:\n" + logDir)
		os.Exit(1)
	}
}
