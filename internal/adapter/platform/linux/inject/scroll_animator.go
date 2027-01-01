//go:build linux

package inject

import (
	"github.com/y3owk1n/neru/v2/internal/adapter/platform/scrollanim"
	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// maxScrollNotches caps the notches one scroll travels on X11, which sends a
// click per notch. Browsers handle 1000 of them in about 200 ms.
const maxScrollNotches = 1000

// maxAnimatedNotches caps an animated scroll. Wayland events carry several
// notches, so only X11 needs it.
func maxAnimatedNotches() int {
	if currentLinuxBackend() == linuxBackendX11 {
		return maxScrollNotches
	}

	return 0
}

// scrollBackendAvailable reports, without side effects, whether an animated
// scroll could ever inject here. Errors on the animation goroutine can't be
// returned, and a CGO_ENABLED=0 build reports Wayland with only stubs behind
// it (ADR 0013).
func scrollBackendAvailable() error {
	if currentLinuxBackend() == linuxBackendX11 {
		return x11ScrollBackendAvailable()
	}

	if currentLinuxBackend() == linuxBackendWayland {
		return waylandScrollBackendAvailable()
	}

	return derrors.New(
		derrors.CodeNotSupported,
		"animated scroll is not supported without an X11 or Wayland backend",
	)
}

// beginScrollSession opens a session on the live backend, read once so the
// whole animation and its modifiers use one backend.
func beginScrollSession(modifiers action.Modifiers) (scrollanim.Session, error) {
	if currentLinuxBackend() == linuxBackendX11 {
		return newX11ScrollSession(modifiers)
	}

	if currentLinuxBackend() == linuxBackendWayland {
		// Hyprland's own session is only for modified scrolls with uinput.
		// Otherwise the virtual pointer scrolls.
		if modifiers != 0 && scrollsOnUinputWheel() {
			return newHyprlandScrollSession(modifiers)
		}

		return newWaylandScrollSession(modifiers)
	}

	return nil, derrors.New(
		derrors.CodeNotSupported,
		"animated scroll is not supported without an X11 or Wayland backend",
	)
}

// scrollAnim runs every animated scroll on Linux.
var scrollAnim = scrollanim.New(beginScrollSession, maxAnimatedNotches)
