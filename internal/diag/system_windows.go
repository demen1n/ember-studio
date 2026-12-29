package diag

import (
	"fmt"

	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

// firstWindows11 is the build where Windows 11 begins: it calls itself 10.0.
const firstWindows11 = 22000

func osName() string {
	v := windows.RtlGetVersion()
	name := "Windows"
	if v.MajorVersion == 10 {
		name = "Windows 10"
		if v.BuildNumber >= firstWindows11 {
			name = "Windows 11"
		}
	}
	return fmt.Sprintf("%s (%d.%d.%d)", name, v.MajorVersion, v.MinorVersion, v.BuildNumber)
}

func webViewVersion() string {
	v, err := webviewloader.GetAvailableCoreWebView2BrowserVersionString("")
	if err != nil {
		return ""
	}
	return v
}
