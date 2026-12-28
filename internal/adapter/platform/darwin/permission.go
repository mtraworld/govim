//go:build darwin

package darwin

import (
	"context"
	"os"
	"os/exec"
	"time"
)

const (
	// permissionPollInterval is how often an open permission alert looks for
	// the permission.
	permissionPollInterval = time.Second
	// permissionCheckTimeout bounds the check in a new process.
	permissionCheckTimeout = 5 * time.Second
)

// PermissionCheckCommand is the hidden CLI command that takes a Permission and
// exits 0 when Neru has it.
const PermissionCheckCommand = "check-permission"

// Permission is a macOS permission Neru asks for in an alert.
type Permission string

const (
	// PermissionAccessibility lets Neru read keys, find elements and click.
	PermissionAccessibility Permission = "accessibility"
	// PermissionScreenRecording lets Neru capture the screen.
	PermissionScreenRecording Permission = "screen_recording"
)

// Granted reports whether this process has the permission, without prompting.
func (p Permission) Granted() bool {
	switch p {
	case PermissionAccessibility:
		return CheckAccessibilityPermissions()
	case PermissionScreenRecording:
		return CheckScreenCapturePermissions()
	default:
		return false
	}
}

// grantedToNewProcess reports whether a new Neru process has the permission.
// macOS may not tell a running process about a new grant.
func (p Permission) grantedToNewProcess(ctx context.Context) bool {
	path, err := os.Executable()
	if err != nil {
		return false
	}

	ctx, cancel := context.WithTimeout(ctx, permissionCheckTimeout)
	defer cancel()

	//nolint:gosec // this binary
	return exec.CommandContext(ctx, path, PermissionCheckCommand, string(p)).Run() == nil
}

// watchPermission calls granted once Neru has the permission. The returned stop
// ends the watch and waits for it, so granted never runs after stop.
func watchPermission(permission Permission, granted func()) func() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		defer close(done)

		ticker := time.NewTicker(permissionPollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}

			if permission.Granted() || permission.grantedToNewProcess(ctx) {
				granted()

				return
			}
		}
	}()

	return func() {
		cancel()
		<-done
	}
}
