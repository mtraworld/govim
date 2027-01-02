//go:build !windows

package procattr

import "os/exec"

// HideConsole is a no-op outside Windows.
func HideConsole(command *exec.Cmd) {}

// KeepQuotes is a no-op outside Windows.
func KeepQuotes(command *exec.Cmd) {}
