// Shared types for the Wayland evdev path: the event, held key state and
// device checks.

//go:build linux && cgo

package linux

import (
	"errors"
	"time"
)

const (
	waylandEvdevEventBufferSize = 256
	waylandEvdevHotplugBufSize  = 4096
	waylandEvdevRescanDelay     = 100 * time.Millisecond

	// waylandEvdevKeymapPollInterval is how often the proxy checks for a new
	// compositor keymap. Every mode start also checks.
	waylandEvdevKeymapPollInterval = 2 * time.Second

	// waylandEvdevTakeAttempts bounds the rounds of takeKeyboard.
	waylandEvdevTakeAttempts = 5

	// waylandEvdevProxyProbeInterval is how often probeOwnDevices checks for
	// another process grabbing a proxy device. It bounds how long the keyboard
	// is dead when a remapper closes the loop.
	waylandEvdevProxyProbeInterval = 500 * time.Millisecond

	// waylandEvdevSettle is how long the compositor may take to open a keyboard
	// that was just plugged in.
	waylandEvdevSettle = 2 * time.Second

	// waylandEvdevYieldGrace is how long a keyboard is left free for a remapper.
	// Kanata grabs 2s after creating its output device, plus its idle wait.
	// KMonad's service starts again 3s after a refused grab.
	waylandEvdevYieldGrace = 5 * time.Second

	// waylandEvdevIdleLimit is how long waitIdle waits for a key to come up.
	waylandEvdevIdleLimit = time.Second
)

var (
	errWaylandEvdevUnavailable  = errors.New("wayland evdev capture unavailable")
	errWaylandEvdevProxyStopped = errors.New("wayland evdev proxy stopped")
	errWaylandEvdevShortWrite   = errors.New("short write to the proxy device")
	errWaylandEvdevProxyGrabbed = errors.New("another process holds a proxy device")
	errWaylandEvdevPassive      = errors.New(
		"wayland evdev proxy is passive: /dev/uinput is not writable, so keys cannot be captured",
	)
	errWaylandEvdevYielded = errors.New(
		"wayland evdev proxy has yielded a keyboard to a remapper, " +
			"and takes it back in a moment if the remapper does not claim it",
	)
	errWaylandEvdevOwned   = errors.New("another process holds the keyboard")
	errWaylandEvdevKeyDown = errors.New("a key stayed down on the keyboard")
)

const waylandEvdevDeviceNameSize = 256

const (
	evdevEventSyn uint16 = 0x00
	evdevEventRel uint16 = 0x02
	evdevEventMsc uint16 = 0x04
	evdevEventLed uint16 = 0x11

	evdevSynReport uint16 = 0
)

type waylandEvdevEvent struct {
	eventType uint16
	code      uint16
	value     int32
	// shared is set when the compositor gets the event too.
	shared bool
	// letGo is set, and nothing else, once a keyboard went back to the
	// compositor.
	letGo *keyboardLetGo
}

// keyboardLetGo lists the keys that were down on a keyboard when it was let go.
// The proxy releases them, then closes released.
type keyboardLetGo struct {
	keys     []uint16
	released chan struct{}
}

// waylandEvdevKeyState tracks which keys and modifiers are down. Feed it every
// key event.
type waylandEvdevKeyState struct {
	modifiers evdevModifierState
	pressed   map[uint16]bool
}

func newWaylandEvdevKeyState() waylandEvdevKeyState {
	return waylandEvdevKeyState{pressed: make(map[uint16]bool)}
}

// modifierTransition is the result of tracking a modifier key event.
type modifierTransition int

const (
	// modifierHeld is a press, or a kernel repeat of one, counted once.
	modifierHeld modifierTransition = iota
	// modifierDropped is the release of a press this state saw.
	modifierDropped
	// modifierReleaseUnmatched is a release with no tracked press, so nothing
	// changes. Common for keys held before the daemon or mode started, such
	// as the activation chord.
	modifierReleaseUnmatched
)

// trackModifier records a modifier key event and reports what it meant. The
// count is per modifier name, so with both Shifts held, releasing one leaves
// Shift down. Kernel repeats are not counted again.
func (state *waylandEvdevKeyState) trackModifier(
	code uint16,
	modifier string,
	isDown bool,
) modifierTransition {
	switch {
	case isDown:
		alreadyTracked := state.pressed[code]
		state.trackKey(code, true)

		if !alreadyTracked {
			state.modifiers.update(modifier, true)
		}

		return modifierHeld
	case state.pressed[code]:
		state.trackKey(code, false)
		state.modifiers.update(modifier, false)

		return modifierDropped
	default:
		return modifierReleaseUnmatched
	}
}

func (state *waylandEvdevKeyState) trackKey(code uint16, isDown bool) {
	if state == nil {
		return
	}

	if state.pressed == nil {
		state.pressed = make(map[uint16]bool)
	}

	if isDown {
		state.pressed[code] = true

		return
	}

	delete(state.pressed, code)
}
