package compositorcli

import "sync/atomic"

// overlayHasKeyboard is set while Neru's overlay holds the keyboard. niri and
// Sway then report no focused window, and the one that had focus last is the
// answer. With another surface such as a launcher it is not.
var overlayHasKeyboard atomic.Bool

// SetOverlayHasKeyboard records whether Neru's overlay holds the keyboard.
func SetOverlayHasKeyboard(has bool) {
	overlayHasKeyboard.Store(has)
}
