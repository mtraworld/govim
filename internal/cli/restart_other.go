//go:build !darwin

package cli

import "github.com/y3owk1n/neru/v2/internal/derrors"

// restartDaemon is macOS only. No other platform needs a new process for a
// permission.
func restartDaemon() error {
	return derrors.New(derrors.CodeNotSupported, "restarting the daemon is only supported on macOS")
}
