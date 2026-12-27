//go:build !windows

package main

// allowForeground is needed on Windows only.
func allowForeground() {}
