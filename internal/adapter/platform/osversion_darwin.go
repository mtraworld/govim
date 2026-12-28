//go:build darwin

package platform

import (
	"golang.org/x/sys/unix"

	"github.com/y3owk1n/neru/v2/internal/derrors"
)

// OSVersion names the running OS release, such as "macOS 15.3.1 (24D70)".
func OSVersion() (string, error) {
	version, err := unix.Sysctl("kern.osproductversion")
	if err != nil {
		return "", derrors.Wrap(err, derrors.CodeInternal, "failed to read the macOS version")
	}

	build, err := unix.Sysctl("kern.osversion")
	if err != nil {
		return "", derrors.Wrap(err, derrors.CodeInternal, "failed to read the macOS build")
	}

	return "macOS " + version + " (" + build + ")", nil
}
