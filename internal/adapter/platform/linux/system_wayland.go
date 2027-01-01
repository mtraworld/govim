//go:build linux

package linux

import (
	"image"
	"sync/atomic"
	"time"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/compositorcli"
)

// libeiPending is set by a pointer move or scroll through libei, until
// WaylandSyncMove waits for it.
var libeiPending atomic.Bool

// wheelReadDelay is how long KWin gets to read the uinput wheel before the next
// libei event. It reads them on different threads, and nothing tells when it has.
const wheelReadDelay = 5 * time.Millisecond

// lastWheel is when the last scroll on KDE's uinput wheel went out, in Unix
// nanoseconds.
var lastWheel atomic.Int64

// MarkWheelScroll records a scroll on KDE's uinput wheel, so the next libei event
// doesn't arrive before it.
func MarkWheelScroll() { lastWheel.Store(time.Now().UnixNano()) }

// waitForWheel waits out what is left of wheelReadDelay. Otherwise Ctrl pressed
// for the next action could turn the scroll into a zoom.
func waitForWheel() {
	time.Sleep(wheelReadDelay - time.Since(time.Unix(0, lastWheel.Load())))
}

var globalWlrootsModifierDispatcher = newWlrootsModifierDispatcher(waylandModifierEvent)

// WaylandModifierEvent presses or releases a modifier key.
func WaylandModifierEvent(modifier string, isDown bool) error {
	return globalWlrootsModifierDispatcher.event(modifier, isDown)
}

// WaylandSyncModifiers waits until the compositor has handled the virtual
// keyboard modifiers sent so far and reports whether it answered within
// timeout. On false the caller waits a fixed period. libei events don't go over
// this connection, so the answer doesn't cover them.
func WaylandSyncModifiers(timeout time.Duration) bool {
	return wlrootsSync(timeout)
}

// WaylandSyncMove waits until the compositor has applied the last pointer move,
// or the last scroll on libei, and returns at once when there was none since the
// last call. On false the caller waits a fixed period.
func WaylandSyncMove(timeout time.Duration) bool {
	if libeiPending.Swap(false) {
		// The first answer can come before the compositor reads the libei event in
		// the same turn of its loop, the second can't.
		for range 2 {
			if !wlrootsSync(timeout) {
				return false
			}
		}

		return true
	}

	return wlrootsSyncMove(timeout)
}

// ModifierReportMark is the compositor's count of modifier bits turned on
// before a pointer action pressed its modifiers.
type ModifierReportMark struct {
	risen uint32
	ok    bool
}

// WaylandMarkModifierReports records the count for WaylandAwaitModifierReports.
// Only libei needs it. On wlroots modifiers and pointer events share one
// connection and stay in order.
func WaylandMarkModifierReports() ModifierReportMark {
	hasVirtualPointer, err := wlrootsHasVirtualPointer()
	if err == nil && hasVirtualPointer {
		return ModifierReportMark{}
	}

	risen, ok := libeiModifiersRisen()

	return ModifierReportMark{risen: risen, ok: ok}
}

// WaylandAwaitModifierReports waits briefly until the compositor reports count
// modifiers pressed after mark. libei doesn't order keyboard and pointer
// devices, and Mutter delivers the click first (#1912).
func WaylandAwaitModifierReports(mark ModifierReportMark, count int) {
	if !mark.ok || count <= 0 {
		return
	}

	libeiAwaitModifiersRisen(mark.risen, uint32(count))
}

// WaylandFocusedAppID returns the focused toplevel's app_id, which keys per-app
// config. wlroots and KWin use wlr-foreign-toplevel-management, cosmic-comp
// uses ext-foreign-toplevel-list and zcosmic_toplevel_info_v1. false on GNOME,
// with nothing focused, or without CGO.
func WaylandFocusedAppID() (string, bool) {
	return wlrootsFocusedAppID()
}

// WaylandFocusedAppIdentity returns the focused toplevel's app_id and title,
// read under one lock. false when nothing is focused.
func WaylandFocusedAppIdentity() (string, string, bool) {
	return wlrootsFocusedAppIdentity()
}

// KeepWaylandFocus keeps the focused app and title while the overlay holds the
// keyboard, when the compositor activates no window. Turn it on before the
// overlay takes the keyboard and off after it gives it back.
func KeepWaylandFocus(keep bool) {
	wlrootsKeepFocus(keep)
	compositorcli.SetOverlayHasKeyboard(keep)
}

// WaylandFocusedWindowGeometry returns the focused toplevel's global bounds in
// logical pixels on cosmic-comp, CodeNotSupported elsewhere. found=false with
// nil error means nothing focused or no position yet.
func WaylandFocusedWindowGeometry() (image.Rectangle, bool, error) {
	return wlrootsFocusedWindowGeometry()
}
