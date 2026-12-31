package services

import (
	"context"
	"image"

	"github.com/y3owk1n/neru/v2/internal/ports"
)

// FocusedArea is where the focused window is. Both are empty when that isn't
// known.
type FocusedArea struct {
	// Window is the window's bounds, which may reach past Screen. It's empty when
	// the platform says only which display the window is on.
	Window image.Rectangle
	// Screen is the display the window is on.
	Screen image.Rectangle
}

// FocusedWindow finds the focused window, given the pointer's display. The
// error is why it isn't known, and nil when nothing has focus.
func FocusedWindow(
	ctx context.Context,
	system ports.SystemPort,
	pointerScreen image.Rectangle,
) (FocusedArea, error) {
	window, focused, err := system.FocusedWindowBounds(ctx)
	if err == nil && focused {
		screen, found := windowScreen(ctx, system, window, pointerScreen)
		if found {
			return FocusedArea{Window: window, Screen: screen}, nil
		}
	}

	reporter, ok := system.(ports.FocusedScreenReporter)
	if ok {
		screen, found := reporter.FocusedWindowScreen(ctx)
		if found {
			return FocusedArea{Screen: screen}, nil
		}
	}

	return FocusedArea{}, err
}

// windowScreen returns the display a window is on, given the pointer's
// display. A window across several displays is on the pointer's if the pointer
// is inside the window, else on the one showing most of it. False when the
// window is on no display.
func windowScreen(
	ctx context.Context,
	system ports.SystemPort,
	window, pointerScreen image.Rectangle,
) (image.Rectangle, bool) {
	if window.Empty() {
		return image.Rectangle{}, false
	}

	if window.In(pointerScreen) {
		return pointerScreen, true
	}

	if window.Overlaps(pointerScreen) {
		pointer, err := system.CursorPosition(ctx)
		if err == nil && pointer.In(window) {
			return pointerScreen, true
		}
	}

	screens, err := system.Screens(ctx)
	if err != nil || len(screens) == 0 {
		return pointerScreen, window.Overlaps(pointerScreen)
	}

	screen, found := ports.ScreenShowing(screens, window)

	return screen.Bounds, found
}
