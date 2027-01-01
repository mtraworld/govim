//go:build linux

package inject

import (
	"image"
	"slices"
	"sync"
	"time"

	"go.uber.org/zap"

	eventtaplinux "github.com/y3owk1n/neru/v2/internal/adapter/eventtap/linux"
	"github.com/y3owk1n/neru/v2/internal/adapter/platform"
	linuxplatform "github.com/y3owk1n/neru/v2/internal/adapter/platform/linux"
	"github.com/y3owk1n/neru/v2/internal/adapter/platform/mousestate"
	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// linuxHeldButtons records which mouse buttons Neru is holding down.
var linuxHeldButtons mousestate.Tracker

func abs(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

// IsMouseButtonDown returns whether the given mouse button is held down.
func IsMouseButtonDown(button action.MouseButton) bool {
	return linuxHeldButtons.IsDown(button)
}

// EnsureMouseUp releases every mouse button Neru is holding down.
func EnsureMouseUp() {
	for _, button := range linuxHeldButtons.HeldButtons() {
		_ = MouseUp(button)
	}
}

// MoveMouseToPoint moves the cursor to point.
func MoveMouseToPoint(point image.Point) error {
	switch currentLinuxBackend() {
	case linuxBackendX11:
		return x11MoveMouseToPoint(point)
	case linuxBackendWayland:
		return wlrootsMoveMouseToPoint(point)
	case linuxBackendUnknown:
	}

	return noMouseBackend("move")
}

// noMouseBackend is the error for a mouse action with no X11 or Wayland
// backend, so a click that never happened isn't reported as done.
func noMouseBackend(what string) error {
	return derrors.Newf(derrors.CodeNotSupported, "%s requires an X11 or Wayland backend", what)
}

// clickMu keeps a scroll from starting while a click waits for scrolls or holds
// its modifiers.
var clickMu sync.Mutex

// scrollWaitTimeout caps how long a click waits for scrolls, about seven
// long ones.
const scrollWaitTimeout = 2 * time.Second

// waitForScrolls waits for the scrolls that would share modifiers with a click.
// A scroll holds its modifier until its last frame, so a click would carry it
// too. A plain scroll would carry the modifiers of a click. Caller must hold
// clickMu.
func waitForScrolls(modifiers action.Modifiers) error {
	timeout := scrollWaitTimeout
	if anim, ok := linuxplatform.CurrentAnimation(); ok && anim.Scroll.Enabled {
		timeout += time.Duration(anim.Scroll.MaxDuration) * time.Millisecond
	}

	return waitForScrollers(modifiers, timeout, pacedScrolls, scrollAnim)
}

// scroller sends scrolls that go out over time.
type scroller interface {
	Busy() bool
	HoldsModifier() bool
}

// waitForScrollers is waitForScrolls for the given scrollers. At the timeout it
// returns an error only when the click would get a scroll's modifier.
func waitForScrollers(
	modifiers action.Modifiers,
	timeout time.Duration,
	scrollers ...scroller,
) error {
	blocks := scroller.HoldsModifier
	if modifiers != 0 {
		blocks = scroller.Busy
	}

	deadline := time.Now().Add(timeout)
	for slices.ContainsFunc(scrollers, blocks) && time.Now().Before(deadline) {
		time.Sleep(pacedFrameMs * time.Millisecond)
	}

	if slices.ContainsFunc(scrollers, scroller.HoldsModifier) {
		return derrors.New(derrors.CodeTimeout, "a scroll is still holding its modifier")
	}

	return nil
}

// ClickAtPoint clicks button at the point.
func ClickAtPoint(point image.Point, button action.MouseButton, modifiers action.Modifiers) error {
	clickMu.Lock()
	defer clickMu.Unlock()

	err := waitForScrolls(modifiers)
	if err != nil {
		return err
	}

	if currentLinuxBackend() == linuxBackendX11 {
		return x11ClickAtPoint(point, button, modifiers)
	}

	if currentLinuxBackend() == linuxBackendWayland {
		return wlrootsClickAtPoint(point, button, modifiers)
	}

	return noMouseBackend(button.String() + " click")
}

// MouseDownAtPoint presses and holds the given mouse button at the point.
func MouseDownAtPoint(
	point image.Point,
	button action.MouseButton,
	modifiers action.Modifiers,
) error {
	clickMu.Lock()
	defer clickMu.Unlock()

	err := waitForScrolls(modifiers)
	if err != nil {
		return err
	}

	if currentLinuxBackend() == linuxBackendX11 {
		err = x11MouseDownAtPoint(point, button, modifiers)
		if err == nil {
			linuxHeldButtons.SetDown(button, point, modifiers)
		}

		return err
	}

	if currentLinuxBackend() == linuxBackendWayland {
		err = wlrootsMouseDownAtPoint(point, button, modifiers)
		if err == nil {
			linuxHeldButtons.SetDown(button, point, modifiers)
		}

		return err
	}

	return noMouseBackend("mouse down")
}

// MouseUpAtPoint releases the given mouse button at the point. It undoes the
// modifiers recorded at press time, so a bare "up" after a modified press
// doesn't leave the modifier held.
func MouseUpAtPoint(
	point image.Point,
	button action.MouseButton,
	modifiers action.Modifiers,
) error {
	clickMu.Lock()
	defer clickMu.Unlock()

	// Release the button even after a timeout, or it stays down.
	_ = waitForScrolls(modifiers)

	if currentLinuxBackend() == linuxBackendX11 {
		if heldModifiers, wasHeld := linuxHeldButtons.DownModifiers(button); wasHeld {
			modifiers = heldModifiers
		}

		err := x11MouseUpAtPoint(point, button, modifiers)
		if err == nil {
			linuxHeldButtons.Clear(button)
		}

		return err
	}

	if currentLinuxBackend() == linuxBackendWayland {
		err := wlrootsMouseUpAtPoint(point, button, modifiers)
		if err == nil {
			linuxHeldButtons.Clear(button)
		}

		return err
	}

	return noMouseBackend("mouse up")
}

// MouseUp releases the given mouse button at the cursor along with the
// modifiers its press holds. Used by idle cleanup.
func MouseUp(button action.MouseButton) error {
	clickMu.Lock()
	defer clickMu.Unlock()

	// Release the button even after a timeout, or it stays down.
	_ = waitForScrolls(0)

	if currentLinuxBackend() == linuxBackendX11 {
		heldModifiers, _ := linuxHeldButtons.DownModifiers(button)

		err := x11MouseUp(button, heldModifiers)
		if err == nil {
			linuxHeldButtons.Clear(button)
		}

		return err
	}

	if currentLinuxBackend() == linuxBackendWayland {
		err := wlrootsMouseUp(button)
		if err == nil {
			linuxHeldButtons.Clear(button)
		}

		return err
	}

	return noMouseBackend("mouse up")
}

// scrollPixelsPerNotch is the pixels per wheel notch, shared by every Linux
// backend. A real notch scrolls Chromium 120 px and Firefox 132 px.
const scrollPixelsPerNotch = 120

// scrollNotches converts delta pixels to wheel notches, rounded to nearest,
// at least one.
func scrollNotches(delta int) int {
	return max((abs(delta)+scrollPixelsPerNotch/2)/scrollPixelsPerNotch, 1)
}

// notchPixels rounds delta pixels to whole notches, at least one unless it's 0.
func notchPixels(delta int) int {
	return sign(delta) * scrollNotches(delta) * scrollPixelsPerNotch
}

// wholeNotches rounds delta pixels to the distance one scroll in whole notches
// travels.
func wholeNotches(delta int) float64 {
	return float64(sign(delta) * min(scrollNotches(delta), maxScrollNotches) * scrollPixelsPerNotch)
}

// The kernel holds 256 input events for a reader, three for each wheel event,
// and drops them all when more come.
const (
	// wheelAtOnce caps the wheel events of a scroll that goes out in one write.
	wheelAtOnce = 10
	// wheelPerFrame caps the wheel events of one frame of a longer scroll.
	wheelPerFrame = 5
	// maxWheelEvents caps the events of one whole scroll. Past it each event
	// carries more notches. A browser scrolls at most one page per event, so this
	// is also the pages one go_bottom can travel.
	maxWheelEvents = 160
	// maxUnreadWheelEvents is how many can wait in the kernel without a drop.
	maxUnreadWheelEvents = 80
	// maxNotchesAtOnce is the longest scroll that goes out in one write, up to
	// five notches an event. Browsers scroll at most one page per event.
	maxNotchesAtOnce = 50
)

const (
	// maxWaylandEvents caps the events of one scroll on the virtual pointer or
	// libei. Past it each event carries more notches, so go_bottom doesn't leave
	// Firefox seconds behind.
	maxWaylandEvents = 1000
	// waylandPerFrame caps the events of one frame of a longer scroll. On KDE a
	// larger burst left the next scrolls landing late or not at all.
	waylandPerFrame = 50
)

// wheelEvents splits delta pixels into the notches of each wheel event, signed
// like delta. One each, or more when that would take over maxEvents.
func wheelEvents(delta, maxEvents int) []int {
	notches := scrollNotches(delta)
	events := make([]int, min(notches, maxEvents))

	for index := range events {
		events[index] = notches / len(events)
		if index < notches%len(events) {
			events[index]++
		}

		if delta < 0 {
			events[index] = -events[index]
		}
	}

	return events
}

// ScrollAtCursor scrolls at the cursor with modifiers held.
//
// deltaX is positive left. Every Linux layer below reads positive as right,
// so it's negated here once.
//
// Wayland scrolls go through the wlroots virtual pointer, or libei on KDE and
// GNOME, since the compositor applies natural scrolling to the uinput wheel.
// Hyprland drops virtual pointer scrolls (#1474), so it uses uinput. So does KDE
// for short plain scrolls (see scrollsOnKDEWheel).
//
// With smooth scroll on, the backend is checked before handing off, since an
// error on the animation goroutine can't be returned.
func ScrollAtCursor(deltaX, deltaY int, modifiers action.Modifiers) error {
	clickMu.Lock()
	defer clickMu.Unlock()

	// Whole notches from the start. Otherwise a scroll of less than half a notch
	// is rounded away when it joins another one.
	deltaX, deltaY = -notchPixels(deltaX), notchPixels(deltaY)

	// A scroll sent while a long paced scroll goes out waits its turn, even
	// when a reload turned smooth scroll on meanwhile.
	if pacedScrolls.Busy() {
		return queuePacedScroll(deltaX, deltaY, modifiers)
	}

	anim, ok := linuxplatform.CurrentAnimation()
	if ok && anim.Scroll.Enabled {
		err := scrollBackendAvailable()
		if err != nil {
			return err
		}

		if deltaX == 0 && deltaY == 0 {
			return nil
		}

		scrollAnim.Animate(
			deltaX,
			deltaY,
			modifiers,
			anim.Scroll.Steps,
			anim.Scroll.MaxDuration,
			anim.Scroll.DurationPerPixel,
		)

		return nil
	}

	// Drop chunks scheduled before a reload turned animation off.
	scrollAnim.Stop()

	if scrollFrames(deltaX, deltaY) > 0 {
		return queuePacedScroll(deltaX, deltaY, modifiers)
	}

	return scrollAtCursorNow(deltaX, deltaY, modifiers)
}

// ScrollDone returns a channel that closes once every scroll has gone out.
func ScrollDone() <-chan struct{} {
	sent := scrollAnim.Done()

	// Scrolls sent while a paced one runs join its queue, so only one of the two
	// has work.
	if pacedScrolls.Busy() {
		sent = pacedScrolls.Done()
	}

	if !scrollsOnUinputWheel() && !scrollsOnKDEWheel() {
		return sent
	}

	// The pointer moves through another device, so a move sent now could arrive
	// before the last notch. The wheel is a uinput device like the keyboard, so
	// the same wait covers it.
	done := make(chan struct{})

	go func() {
		<-sent
		waitForKeyboardRead()
		close(done)
	}()

	return done
}

func queuePacedScroll(deltaX, deltaY int, modifiers action.Modifiers) error {
	err := scrollBackendAvailable()
	if err != nil {
		return err
	}

	pacedScrolls.add(pacedScroll{deltaX: deltaX, deltaY: deltaY, modifiers: modifiers})

	return nil
}

// scrollAtCursorNow injects the whole scroll at once.
func scrollAtCursorNow(deltaX, deltaY int, modifiers action.Modifiers) error {
	if currentLinuxBackend() == linuxBackendX11 {
		return x11ScrollAtCursor(deltaX, deltaY, modifiers)
	}

	if currentLinuxBackend() == linuxBackendWayland {
		// Not at the top, so the fallback below still refuses a modified scroll.
		if deltaX == 0 && deltaY == 0 {
			return nil
		}

		// Release the held chord first, or a ctrl+j scroll goes out as ctrl+scroll.
		if !hyprlandKeepsUinputScroll() {
			restore := liftPhysicalModifiers(waitForKeyboardRead)
			defer restore()

			return wlrootsScrollAtCursor(deltaX, deltaY, modifiers)
		}

		restore := liftPhysicalModifiers(waitForScrollDelivery)
		defer restore()

		if modifiers != 0 {
			pressed, err := pressWaylandModifiers(modifiers)
			if err != nil {
				return err
			}

			// ScrollDeviceScrollBatch returns when the kernel takes the write, so
			// wait before releasing or notches in flight lose the modifier.
			defer func() {
				waitForScrollDelivery()

				_ = releaseWaylandModifiers(pressed)
			}()

			waitForWaylandModifierPress()
		}

		waitForPointerMove()

		// fallbackCause is the uinput error, for the warning below.
		var fallbackCause error

		// Returns what is left for the virtual pointer to send.
		sendScaledScroll := func(axis int, delta int) int {
			if delta == 0 {
				return 0
			}

			err := uinputScrollBatch(axis, wheelEvents(delta, wheelAtOnce))
			if err != nil {
				fallbackCause = err

				return delta
			}

			return 0
		}

		remainY := sendScaledScroll(uinputScrollAxisVertical, deltaY)
		remainX := sendScaledScroll(uinputScrollAxisHorizontal, deltaX)

		if remainY == 0 && remainX == 0 {
			return nil
		}

		warnUinputScrollFallback(fallbackCause)

		return wlrootsScrollNotches(remainX, remainY, maxWaylandEvents)
	}

	// No backend. A plain scroll is a no-op. A modified one is refused so a
	// missing zoom doesn't look like a broken binding.
	if modifiers != 0 {
		return derrors.Newf(
			derrors.CodeNotSupported,
			"modified scroll (%s) is not supported without an X11 or Wayland backend",
			modifiers,
		)
	}

	return nil
}

// uinputScrollFallbackOnce limits the fallback warning to once per process.
var uinputScrollFallbackOnce sync.Once

// warnUinputScrollFallback warns once that scrolling fell back to the
// virtual pointer. Chromium and Electron on Hyprland ignore it, so a
// /dev/uinput only root can write shows up as scroll working in Firefox but
// failing in Discord.
func warnUinputScrollFallback(cause error) {
	uinputScrollFallbackOnce.Do(func() {
		currentLogger().Warn(
			"Scrolling through the wlroots virtual pointer instead of uinput; "+
				"some clients ignore that path (grant write access to /dev/uinput, "+
				"see docs/guide/linux.md)",
			zap.Error(cause),
		)
	})
}

// hyprlandKeepsUinputScroll reports whether this session scrolls through the
// uinput wheel.
func hyprlandKeepsUinputScroll() bool {
	return currentLinuxBackend() == linuxBackendWayland && platform.IsHyprlandSession()
}

// uinput scroll axes, in the vocabulary ScrollDeviceScrollBatch takes.
const (
	uinputScrollAxisVertical   = 0
	uinputScrollAxisHorizontal = 1
)

// The virtual keyboard and uinput scroll device aren't ordered, so both sides
// of a modifier hold wait.
const (
	// modifierSyncTimeout caps how long a stalled compositor can block the
	// press barrier.
	modifierSyncTimeout = 100 * time.Millisecond
	// inputSyncTimeout caps the wait for one answer after a lift or a pointer
	// move. niri answered 400 ms late on a busy machine.
	inputSyncTimeout = 500 * time.Millisecond
	// modifierSettleDelay is the fixed wait where no barrier exists.
	modifierSettleDelay = 5 * time.Millisecond
)

// waitForWaylandModifierPress blocks until the compositor has applied the
// modifier, using wl_display.sync. Falls back to a fixed delay with no cgo, a
// stalled compositor, or no virtual keyboard.
func waitForWaylandModifierPress() {
	if linuxplatform.WaylandSyncModifiers(modifierSyncTimeout) {
		return
	}

	time.Sleep(modifierSettleDelay)
}

// waitForPointerMove blocks until the compositor has applied a pointer move sent
// just before. Otherwise uinput notches can arrive first and scroll the window
// the pointer left.
func waitForPointerMove() {
	if linuxplatform.WaylandSyncMove(inputSyncTimeout) {
		return
	}

	time.Sleep(modifierSettleDelay)
}

// waitForKeyboardRead blocks until the compositor has read the keys the proxy
// wrote. Otherwise a Shift+G scroll can arrive as Shift+scroll. The first answer
// can come before the compositor reads them in the same turn of its loop, the
// second can't. KWin and Mutter read keys on another thread, so there the fixed
// delay has to do.
func waitForKeyboardRead() {
	time.Sleep(modifierSettleDelay)

	for range 2 {
		if !linuxplatform.WaylandSyncModifiers(inputSyncTimeout) {
			return
		}
	}
}

// waitForScrollDelivery gives written uinput notches time to be read before
// the modifier is released. A fixed guess, since evdev has no barrier.
func waitForScrollDelivery() {
	time.Sleep(modifierSettleDelay)
}

// Test seams for the virtual keyboard event and the uinput scroll write.
var (
	waylandModifierEvent = linuxplatform.WaylandModifierEvent
	uinputScrollBatch    = eventtaplinux.ScrollDeviceScrollBatch
)

// waylandModifierKeys lists virtual keyboard modifiers in press order.
// Release walks it backwards.
var waylandModifierKeys = []struct {
	modifier action.Modifiers
	name     string
}{
	{action.ModShift, "shift"},
	{action.ModCtrl, "ctrl"},
	{action.ModAlt, "alt"},
	{action.ModCmd, "cmd"},
}

// pressWaylandModifiers presses each requested modifier and returns the set
// that went down, which the caller must release. On failure it unwinds only
// that set, since WaylandModifierEvent is refcounted and an extra release
// would lift a key the user holds.
func pressWaylandModifiers(modifiers action.Modifiers) (action.Modifiers, error) {
	var pressed action.Modifiers

	for _, key := range waylandModifierKeys {
		if !modifiers.Has(key.modifier) {
			continue
		}

		err := waylandModifierEvent(key.name, true)
		if err != nil {
			_ = releaseWaylandModifiers(pressed)

			return 0, err
		}

		pressed |= key.modifier
	}

	return pressed, nil
}

// releaseWaylandModifiers releases the set pressWaylandModifiers returned. It
// keeps going past a failure and returns the first error.
func releaseWaylandModifiers(pressed action.Modifiers) error {
	_, err := releaseWaylandModifiersRemaining(pressed)

	return err
}

// releaseWaylandModifiersRemaining is releaseWaylandModifiers that also
// returns the modifiers whose release failed.
func releaseWaylandModifiersRemaining(pressed action.Modifiers) (action.Modifiers, error) {
	var (
		firstErr  error
		remaining action.Modifiers
	)

	for _, key := range slices.Backward(waylandModifierKeys) {
		if !pressed.Has(key.modifier) {
			continue
		}

		err := waylandModifierEvent(key.name, false)
		if err != nil {
			remaining |= key.modifier

			if firstErr == nil {
				firstErr = err
			}
		}
	}

	return remaining, firstErr
}

type linuxBackend string

const (
	linuxBackendUnknown linuxBackend = "unknown"
	linuxBackendX11     linuxBackend = "x11"
	linuxBackendWayland linuxBackend = "wayland"
)

// currentLinuxBackend maps platform.DetectLinuxBackend to this package's
// backends.
func currentLinuxBackend() linuxBackend {
	switch platform.DetectLinuxBackend() {
	case platform.BackendX11:
		return linuxBackendX11
	case platform.BackendWaylandWlroots, platform.BackendWaylandKDE, platform.BackendWaylandCOSMIC,
		platform.BackendWaylandGNOME:
		return linuxBackendWayland
	case platform.BackendUnknown, platform.BackendWaylandOther:
		return linuxBackendUnknown
	}

	return linuxBackendUnknown
}
