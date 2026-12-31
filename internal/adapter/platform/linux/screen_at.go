//go:build linux

package linux

import (
	"image"

	"github.com/y3owk1n/neru/v2/internal/ports"
)

// ScreenAt returns the bounds of the screen holding point, or the nearest one,
// from XRandR on the X11 backend and the Wayland outputs otherwise. It's empty
// when the screens can't be read.
func ScreenAt(backend string, point image.Point) image.Rectangle {
	list := wlrootsScreens
	if backend == backendX11 {
		list = x11Screens
	}

	screens, err := list()
	if err != nil {
		return image.Rectangle{}
	}

	screen, _ := ports.ScreenAt(screens, point)

	return screen.Bounds
}
