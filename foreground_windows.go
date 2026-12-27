package main

import "syscall"

// anyProcess is ASFW_ANY.
const anyProcess = ^uintptr(0)

// allowForeground lets the running copy bring its window to the front when
// this one turns out to be the second: Windows gives that right only to the
// program the user has just started, for others the taskbar button blinks.
func allowForeground() {
	// A refusal only costs the blinking.
	_, _, _ = syscall.NewLazyDLL("user32.dll").NewProc("AllowSetForegroundWindow").Call(anyProcess)
}
