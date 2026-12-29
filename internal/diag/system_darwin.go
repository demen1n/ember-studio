package diag

import "syscall"

func osName() string {
	v, err := syscall.Sysctl("kern.osproductversion")
	if err != nil {
		return "macOS"
	}
	return "macOS " + v
}

// webViewVersion is for Windows only: here the WebView is a part of the system.
func webViewVersion() string { return "" }
