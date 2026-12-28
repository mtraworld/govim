//go:build linux

package platform

import (
	"os"
	"strings"

	"github.com/y3owk1n/neru/v2/internal/derrors"
)

// OSVersion names the running distribution, from PRETTY_NAME in os-release.
func OSVersion() (string, error) {
	// The two paths os-release(5) names, in its order.
	content, err := os.ReadFile("/etc/os-release")
	if err != nil {
		content, err = os.ReadFile("/usr/lib/os-release")
	}

	if err != nil {
		return "", derrors.Wrap(err, derrors.CodeInternal, "failed to read os-release")
	}

	for line := range strings.Lines(string(content)) {
		name, found := strings.CutPrefix(strings.TrimSpace(line), "PRETTY_NAME=")
		name = strings.Trim(name, `"'`)

		if found && name != "" {
			return name, nil
		}
	}

	return "", derrors.New(derrors.CodeInternal, "os-release has no PRETTY_NAME")
}
