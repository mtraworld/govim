package cli

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/y3owk1n/neru/v2/internal/adapter/ipc"
	"github.com/y3owk1n/neru/v2/internal/adapter/platform"
	"github.com/y3owk1n/neru/v2/internal/cli/cliutil"
	"github.com/y3owk1n/neru/v2/internal/config"
	"github.com/y3owk1n/neru/v2/internal/domain"
	"github.com/y3owk1n/neru/v2/internal/ports"
)

// healthConfigComponent is the health component that holds the config's
// validation error.
const healthConfigComponent = "config"

// runDoctorReport prints the checks as a Markdown list for a bug report. People
// post it in public, so it leaves out display names, user-written text and the
// home directory.
func runDoctorReport(cmd *cobra.Command) error {
	loadResult := doctorConfigLoad()

	var report strings.Builder

	line := func(format string, args ...any) { fmt.Fprintf(&report, format+"\n", args...) }

	osVersion, err := platform.OSVersion()
	if err != nil {
		osVersion = runtime.GOOS + " (version unknown: " + err.Error() + ")"
	}

	line("- Neru: %s", ipc.BuildVersion())
	line("- OS: %s, %s", osVersion, runtime.GOARCH)
	line("- Display server: %s", platform.CurrentProfile().DisplayServer)

	healthy := reportDaemon(line)

	reportConfig(line, loadResult)

	out := report.String()

	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		out = strings.ReplaceAll(out, home, "~")
	}

	cmd.Print(out)

	if !healthy || !checkClickableRoles(loadResult).Usable {
		return &silentError{err: cliutil.ErrUnhealthy}
	}

	return nil
}

// reportDaemon reports what the running daemon says and whether it is healthy.
func reportDaemon(line func(string, ...any)) bool {
	if !ipc.IsServerRunning() {
		state := "not running"
		if daemonStarting() {
			state = daemonStartingState()
		}

		line("- Daemon: %s", state)

		return false
	}

	communicator := cliutil.NewIPCCommunicator(timeoutSec)

	health, err := communicator.SendCommand(domain.CommandHealth, []string{})
	if err != nil {
		line("- Daemon: not responding")

		return false
	}

	var data struct {
		Version      string            `json:"version"`
		Components   map[string]string `json:"components"`
		Capabilities map[string]string `json:"capabilities"`
	}

	// A refusal, such as another version, sends only a message.
	if health.Data == nil || decodePayload(health.Data, &data) != nil {
		line("- Daemon: refused, %s", health.Message)

		return false
	}

	line("- Daemon: running, %s", data.Version)
	reportDisplays(line, communicator)

	failing := cliutil.FailingComponents(data.Components)
	line("- Checks: %d ok, %d not ok", len(data.Components)-len(failing), len(failing))

	for _, name := range failing {
		line("  - %s: %s", name, failingStatus(name, data.Components[name], data.Capabilities))
	}

	return health.Success
}

// failingStatus is the status of a failing component with its reason. A reason
// that can quote the config or name the focused app is left out.
func failingStatus(name, status string, capabilities map[string]string) string {
	switch name {
	case healthConfigComponent:
		return "invalid, see neru config validate"
	case "keyboard_layouts":
		return "the layout in general.kb_layout_to_use was not found"
	case "capability." + string(ports.CapabilityProcess):
		return status + " (neru doctor has the reason)"
	}

	detail := capabilities[strings.TrimPrefix(name, "capability.")+"_detail"]
	if detail == "" {
		return status
	}

	return status + " (" + detail + ")"
}

// reportDisplays lists the displays without their names, which can name a
// person.
func reportDisplays(line func(string, ...any), communicator *cliutil.IPCCommunicator) {
	response, err := communicator.SendCommand(domain.CommandQueryDisplays, []string{})
	if err != nil || !response.Success {
		line("- Displays: unknown")

		return
	}

	var data ipc.DisplaysData

	err = decodePayload(response.Data, &data)
	if err != nil {
		line("- Displays: unknown")

		return
	}

	line("- Displays: %d", len(data.Displays))

	for _, display := range data.Displays {
		line("  - %dx%d at %d,%d, scale %g",
			display.Width, display.Height, display.X, display.Y, display.Scale)
	}
}

// reportConfig reports whether the config loads and which options it changes.
func reportConfig(line func(string, ...any), loadResult *config.LoadResult) {
	path := loadResult.ConfigPath
	if path == "" {
		path = "none, using defaults"
	}

	line("- Config: %s", path)

	if loadResult.ValidationError != nil {
		// The error can quote the config.
		line("  - does not load, see neru config validate")

		return
	}

	if count := len(loadResult.Warnings); count > 0 {
		line("  - warnings: %d, see neru config validate", count)
	}

	if !checkClickableRoles(loadResult).Usable {
		line("  - no role in hints.clickable_roles applies here, see neru roles --explain")
	}

	inert := make([]string, 0, len(loadResult.Inert))
	for _, word := range loadResult.Inert {
		inert = append(inert, word.Written())
	}

	if len(inert) > 0 {
		slices.Sort(inert)
		line("  - does nothing here: %s", strings.Join(slices.Compact(inert), ", "))
	}

	changed := config.ChangedOptions(loadResult.Written)
	line("- Options changed from the defaults: %d", len(changed))

	var hidden []string

	for _, option := range changed {
		if option.Value == "" {
			hidden = append(hidden, option.Name)

			continue
		}

		line("  - %s: %s", option.Name, option.Value)
	}

	if len(hidden) > 0 {
		line("  - values not shown: %s", strings.Join(hidden, ", "))
	}
}
