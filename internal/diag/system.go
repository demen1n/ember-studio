package diag

import "runtime"

// System is what a report of a fault needs to know about the computer.
type System struct {
	OS      string `json:"os"` // with its version
	Arch    string `json:"arch"`
	Go      string `json:"go"`
	WebView string `json:"webView"` // version of WebView2, "" on other systems
}

// ReadSystem describes the computer. What cannot be read is left out.
func ReadSystem() System {
	return System{OS: osName(), Arch: runtime.GOARCH, Go: runtime.Version(), WebView: webViewVersion()}
}
