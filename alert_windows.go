package main

import (
	"syscall"
	"unsafe"
)

const (
	mbIconError     = 0x10
	mbSetForeground = 0x10000
)

// alert shows a message in a window of its own and waits until it is closed.
func alert(title, text string) {
	t, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	m, err := syscall.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	_, _, _ = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0,
		uintptr(unsafe.Pointer(m)), //nolint:gosec // the call takes pointers to strings
		uintptr(unsafe.Pointer(t)), //nolint:gosec // the same
		mbIconError|mbSetForeground)
}
