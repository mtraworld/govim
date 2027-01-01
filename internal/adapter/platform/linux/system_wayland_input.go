//go:build linux

package linux

import (
	"context"
	"image"
	"os"
	"slices"
	"time"

	"github.com/y3owk1n/neru/v2/internal/derrors"
)

// evdev KEY_* codes for the libei modifier keyboard path.
const (
	keycodeLeftShift = 42  // KEY_LEFTSHIFT
	keycodeLeftCtrl  = 29  // KEY_LEFTCTRL
	keycodeLeftAlt   = 56  // KEY_LEFTALT
	keycodeLeftMeta  = 125 // KEY_LEFTMETA
	keycodeF15       = 185 // KEY_F15
)

// Modifier names for key injection.
const (
	modNameShift = "shift"
	modNameCtrl  = "ctrl"
	modNameAlt   = "alt"
	modNameCmd   = "cmd"
)

// libeiModifierKeycodes maps modifier names to evdev keycodes for libei. KWin's
// portal often grants only a pointer, so libeiKey may still refuse them.
var libeiModifierKeycodes = map[string]int{
	modNameShift: keycodeLeftShift,
	modNameCtrl:  keycodeLeftCtrl,
	modNameAlt:   keycodeLeftAlt,
	modNameCmd:   keycodeLeftMeta,
}

// Release retry backoff for libei clicks. A device KWin paused between press
// and release needs time to resume.
const (
	libeiReleaseRetries = 5
	libeiReleaseBackoff = 100 * time.Millisecond
)

// libeiButtonRelease emits a button release, retrying while the device is
// paused. A lost release turns the next move into a drag.
func libeiButtonRelease(button int) error {
	err := libeiButton(button, false)

	for attempt := 0; err != nil && attempt < libeiReleaseRetries; attempt++ {
		time.Sleep(libeiReleaseBackoff)

		err = libeiButton(button, false)
	}

	return err
}

// WarmWaylandInput sets up the input backend at daemon startup. Without a
// virtual pointer (KWin, cosmic-comp, Mutter) it runs the portal consent
// prompt now, so the first action doesn't block past the IPC timeout. No-op on
// wlroots and X11. Best effort. A session without a keyboard still succeeds.
func WarmWaylandInput() error {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return nil
	}

	warmFeedKeymap()

	hasVirtualPointer, err := wlrootsHasVirtualPointer()
	if err != nil {
		return err
	}

	if hasVirtualPointer {
		return nil
	}

	return libeiEnsure()
}

// HasKeyboard reports whether keyboard events can be injected. True on wlroots
// and X11. On KWin it's whether the portal grant has a keyboard, false before
// any session.
func HasKeyboard() bool {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return true
	}

	// The virtual keyboard needs no portal grant, so check it first.
	hasVKB, err := wlrootsHasVirtualKeyboard()
	if err == nil && hasVKB {
		return true
	}

	has, _ := libeiHasKeyboard()

	return has
}

// WaylandMoveCursorToPoint moves the pointer to an absolute position, through
// zwlr_virtual_pointer or libei.
func WaylandMoveCursorToPoint(point image.Point) error {
	hasVirtualPointer, err := wlrootsHasVirtualPointer()
	if err != nil {
		return err
	}

	if hasVirtualPointer {
		return wlrootsMoveCursorToPoint(point)
	}

	err = libeiMoveAbs(point.X, point.Y)
	if err != nil {
		return err
	}

	return wlrootsSetCursor(point)
}

func waylandCursorPosition() (image.Point, error) {
	// The wlroots client holds the cache for both backends.
	return wlrootsCursorPosition()
}

// waylandRefreshCursorPosition relearns the cursor position after unseen mouse
// movement. It asks compositor IPC (Hyprland) first (#1279), then the compositor
// over Wayland.
func waylandRefreshCursorPosition(ctx context.Context) error {
	if point, ok := waylandCompositorCursorPosition(ctx); ok {
		return wlrootsSetCursor(point)
	}

	// Don't give discovery a second budget. This can run under the mode
	// handler's lock.
	if ctx.Err() != nil {
		return ctx.Err()
	}

	return wlrootsRefreshCursorPosition()
}

// WaylandClick presses and releases button at point.
func WaylandClick(point image.Point, button int) error {
	hasVirtualPointer, err := wlrootsHasVirtualPointer()
	if err != nil {
		return err
	}

	if hasVirtualPointer {
		return wlrootsClick(point, button)
	}

	err = WaylandMoveCursorToPoint(point)
	if err != nil {
		return err
	}

	err = libeiButton(button, true)
	if err != nil {
		return err
	}

	// The press landed, so the release must not be lost.
	return libeiButtonRelease(button)
}

// WaylandButtonEvent presses or releases a button at the given position.
func WaylandButtonEvent(point image.Point, button int, pressed bool) error {
	hasVirtualPointer, err := wlrootsHasVirtualPointer()
	if err != nil {
		return err
	}

	if hasVirtualPointer {
		return wlrootsButtonEvent(point, button, pressed)
	}

	err = WaylandMoveCursorToPoint(point)
	if err != nil {
		return err
	}

	if !pressed {
		// LeftMouseUpAtPoint and drag release land here. Retry like WaylandClick.
		return libeiButtonRelease(button)
	}

	return libeiButton(button, true)
}

// WaylandButtonRelease releases a button at the current cursor position.
func WaylandButtonRelease(button int) error {
	hasVirtualPointer, err := wlrootsHasVirtualPointer()
	if err != nil {
		return err
	}

	if hasVirtualPointer {
		return wlrootsButtonRelease(button)
	}

	return libeiButtonRelease(button)
}

// waylandScrollBatch caps the events per wlroots flush so the socket isn't
// flooded.
const waylandScrollBatch = 50

// libeiNotchDistance is the distance that scrolls a GTK4 app as far as a notch.
// Browsers scroll further for it.
const libeiNotchDistance = 40

// WaylandScrollNotches sends one wheel event per entry on the virtual pointer,
// or on libei without one. Positive scrolls down or right.
//
// Only whole notches scroll every app as far as a real wheel does. An app
// scales any other distance its own way (Firefox 13 times as far as asked, GTK4
// 2.5 times), and GNOME holds back part of a notch.
//
// splitsNotches says that the compositor turns one event of several notches into
// one event each, as GNOME does. Thousands of them kept Firefox busy for ten
// seconds, so such an event goes to libei as a distance. Only the longest
// scrolls have them, where the exact distance doesn't matter.
func WaylandScrollNotches(axis int, notches []int, splitsNotches bool) error {
	onLibei, err := ScrollsOnLibei()
	if err != nil {
		return err
	}

	if !onLibei {
		for batch := range slices.Chunk(notches, waylandScrollBatch) {
			err = wlrootsScrollNotches(axis, batch)
			if err != nil {
				return err
			}
		}

		return nil
	}

	// Stop at the first failure. Without a session each event would wait out
	// the connect timeout.
	for _, count := range notches {
		if splitsNotches && max(count, -count) > 1 {
			err = libeiScrollDistance(axis, float64(count*libeiNotchDistance))
		} else {
			err = libeiScrollNotches(axis, count)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

// ScrollsOnLibei reports whether scrolls go through libei, because the
// compositor has no virtual pointer.
func ScrollsOnLibei() (bool, error) {
	hasVirtualPointer, err := wlrootsHasVirtualPointer()

	return !hasVirtualPointer, err
}

func waylandModifierEvent(modifier string, isDown bool) error {
	hasVirtualPointer, err := wlrootsHasVirtualPointer()
	if err != nil {
		return err
	}

	if hasVirtualPointer {
		return wlrootsModifierEvent(modifier, isDown)
	}

	keycode, ok := libeiModifierKeycodes[modifier]
	if !ok {
		return derrors.Newf(
			derrors.CodeNotSupported,
			"unsupported modifier %q for libei keyboard injection",
			modifier,
		)
	}

	if isDown {
		return libeiKey(keycode, true)
	}

	// KWin and Mutter open the launcher on a lone Super press and release, so a
	// F15 tap goes in first, as the evdev proxy does (ADR 0014). The tap is best
	// effort, so only the release's result is returned.
	if libeiKey(keycodeF15, true) == nil {
		_ = libeiKey(keycodeF15, false)
	}

	return libeiKey(keycode, false)
}
