//go:build darwin

package cli

import (
	"github.com/spf13/cobra"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/darwin"
	"github.com/y3owk1n/neru/v2/internal/derrors"
)

// checkPermissionCmd is how a running daemon asks a new process whether it has
// a permission. The exit status is the answer.
var checkPermissionCmd = &cobra.Command{
	Use:    darwin.PermissionCheckCommand,
	Short:  "Exit 0 if Neru has a macOS permission",
	Hidden: true,
	Args:   cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	ValidArgs: []string{
		string(darwin.PermissionAccessibility),
		string(darwin.PermissionScreenRecording),
	},
	RunE: func(_ *cobra.Command, args []string) error {
		if darwin.Permission(args[0]).Granted() {
			return nil
		}

		return &silentError{
			err: derrors.New(derrors.CodeAccessibilityDenied, args[0]+" is not granted"),
		}
	},
}

func init() {
	RootCmd.AddCommand(checkPermissionCmd)
}
