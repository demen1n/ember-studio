//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

// alert shows a message in a window of its own and waits until it is closed.
// Without a program to show it the message stays in the output only.
func alert(title, text string) {
	var tries []*exec.Cmd
	if runtime.GOOS == "darwin" {
		// The texts are arguments, not a part of the script.
		tries = append(tries, exec.Command("osascript", //nolint:gosec // our own texts
			"-e", "on run argv",
			"-e", "display alert (item 1 of argv) message (item 2 of argv) as critical",
			"-e", "end run", title, text))
	} else {
		tries = append(tries,
			exec.Command("zenity", "--error", "--no-markup", "--title", title, "--text", text), //nolint:gosec // our own texts
			exec.Command("kdialog", "--title", title, "--error", text),                         //nolint:gosec // our own texts
			exec.Command("xmessage", "-center", title+"\n\n"+text))                             //nolint:gosec // our own texts
	}
	for _, cmd := range tries {
		if cmd.Run() == nil {
			return
		}
	}
}
