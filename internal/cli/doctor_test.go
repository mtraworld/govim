package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/y3owk1n/neru/v2/internal/adapter/ipc"
)

// goosWindows keys Windows in the foreign roles table.
const goosWindows = "windows"

func TestDoctorCmd_JSONNoDaemon(t *testing.T) {
	// Point the socket lookup at an empty directory, away from a running daemon.
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	// The Windows pipe name doesn't use these variables. A running daemon is
	// still reachable there.
	if ipc.IsServerRunning() {
		t.Skip("a running daemon answers on this machine")
	}

	// Roles that belong to a platform other than the one running the test.
	foreign := map[string]string{
		"darwin":    `["atspi:push button", "uia:Button"]`,
		"linux":     `["ax:AXButton", "uia:Button"]`,
		goosWindows: `["ax:AXButton", "atspi:push button"]`,
	}

	tests := []struct {
		name        string
		roles       string
		wantUsable  bool
		wantHealthy bool
	}{
		{
			name:       "roles that apply here",
			roles:      `["button"]`,
			wantUsable: true,
		},
		{
			name:  "roles for other platforms only",
			roles: foreign[runtime.GOOS],
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			if testCase.roles == "" {
				t.Skipf("no foreign role set defined for %s", runtime.GOOS)
			}

			path := writeRolesConfig(t, testCase.roles)

			stdout, stderr, err := executeRoot(t, "doctor", "--json", "--config", path)

			var report struct {
				Healthy bool `json:"healthy"`
				Config  struct {
					Path string `json:"path"`
				} `json:"config"`
				ClickableRoles struct {
					Usable bool `json:"usable"`
				} `json:"clickable_roles"` //nolint:tagliatelle // the keys neru doctor --json prints.
				IPCEndpoint struct {
					Reachable bool `json:"reachable"`
				} `json:"ipc_endpoint"` //nolint:tagliatelle // the keys neru doctor --json prints.
				Daemon any `json:"daemon"`
			}

			decodeErr := json.Unmarshal([]byte(stdout), &report)
			if decodeErr != nil {
				t.Fatalf("neru doctor --json is not a JSON object: %v\n%s", decodeErr, stdout)
			}

			if stderr != "" {
				t.Errorf("neru doctor --json wrote to stderr:\n%s", stderr)
			}

			if report.Config.Path != path {
				t.Errorf("config.path = %q, want %q", report.Config.Path, path)
			}

			if report.ClickableRoles.Usable != testCase.wantUsable {
				t.Errorf("clickable_roles.usable = %v, want %v",
					report.ClickableRoles.Usable, testCase.wantUsable)
			}

			if report.IPCEndpoint.Reachable || report.Daemon != nil {
				t.Errorf("ipc_endpoint.reachable = %v, daemon = %v, want false and null",
					report.IPCEndpoint.Reachable, report.Daemon)
			}

			if report.Healthy != testCase.wantHealthy {
				t.Errorf("healthy = %v, want %v", report.Healthy, testCase.wantHealthy)
			}

			if (err == nil) != report.Healthy {
				t.Errorf("exit error = %v with healthy = %v, want an error exactly when unhealthy",
					err, report.Healthy)
			}
		})
	}
}

// The report is posted in public, so nothing the user typed may reach it.
func TestDoctorCmd_ReportHidesUserText(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())

	const secret = "sekret"

	foreignRole := "ax:AXButton"
	if runtime.GOOS == "darwin" {
		foreignRole = "uia:Button"
	}

	valid := `
[general]
excluded_apps = ["com.` + secret + `.app"]

[logging]
log_file = "/tmp/` + secret + `.log"

[hotkeys]
"Primary+Shift+F9" = "exec echo ` + secret + `"

[macros]
` + secret + ` = ["exec echo ` + secret + `"]

[modes.` + secret + `]
indicator = "` + secret + `"

[hints]
strategy = "vision"

[scroll]
scroll_step = 77

[[hints.app_configs]]
bundle_id = "com.` + secret + `.app"
strategy = "contour"
`

	tests := []struct {
		name     string
		contents string
		want     []string
	}{
		{
			name:     "a config that loads",
			contents: valid,
			want: []string{
				"general.excluded_apps: 1 set", "macros: 1 set", "modes: 1 set",
				"hints.app_configs: 1 set", "hints.strategy: vision",
				"scroll.scroll_step: 77", "logging.log_file",
			},
		},
		{
			name:     "a config that does not load",
			contents: "[hints]\nstrategy = \"" + secret + "\"\n",
			want:     []string{"does not load"},
		},
		{
			name:     "a known word in a disabled mode",
			contents: "grid.enabled = false\ngrid.capture_scope = \"window\"\n",
			want:     []string{"grid.capture_scope: window"},
		},
		{
			// Validation skips a disabled mode, so this loads.
			name:     "other text in a disabled mode",
			contents: "grid.enabled = false\ngrid.capture_scope = \"" + secret + "\"\n",
			want:     []string{"values not shown: grid.capture_scope"},
		},
		{
			name:     "roles for another platform only",
			contents: "[hints]\nclickable_roles = [\"" + foreignRole + "\"]\n",
			want:     []string{"no role in hints.clickable_roles applies here"},
		},
		{
			name: "an empty config",
			want: []string{"Options changed from the defaults: 0"},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.toml")

			err := os.WriteFile(path, []byte(testCase.contents), 0o600)
			if err != nil {
				t.Fatalf("failed to write config: %v", err)
			}

			stdout, _, _ := executeRoot(t, "doctor", "--report", "--config", path)

			if strings.Contains(stdout, secret) {
				t.Errorf("the report quotes text from the config:\n%s", stdout)
			}

			for _, want := range append(testCase.want, "- Neru: ", "- OS: ") {
				if !strings.Contains(stdout, want) {
					t.Errorf("the report is missing %q:\n%s", want, stdout)
				}
			}

			if strings.Contains(stdout, "version unknown") {
				t.Errorf("the report has no OS version:\n%s", stdout)
			}
		})
	}
}
