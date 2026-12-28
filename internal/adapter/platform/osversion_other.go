//go:build !darwin && !linux && !windows

package platform

import "github.com/y3owk1n/neru/v2/internal/derrors"

// OSVersion is the non-target fallback.
func OSVersion() (string, error) {
	return "", derrors.New(derrors.CodeNotSupported, "reading the OS version is not supported")
}
