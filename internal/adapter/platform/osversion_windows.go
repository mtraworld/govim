//go:build windows

package platform

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// firstWindows11Build tells Windows 11 from 10. Both report version 10.0.
const firstWindows11Build = 22000

// OSVersion names the running OS release, such as "Windows 11 (10.0.26100)".
func OSVersion() (string, error) {
	info := windows.RtlGetVersion()

	release := info.MajorVersion
	if release == 10 && info.BuildNumber >= firstWindows11Build {
		release = 11
	}

	return fmt.Sprintf("Windows %d (%d.%d.%d)",
		release, info.MajorVersion, info.MinorVersion, info.BuildNumber), nil
}
