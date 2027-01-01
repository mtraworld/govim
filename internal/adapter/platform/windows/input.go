//go:build windows

package windows

import (
	"errors"
	"fmt"
	"image"
	"math"
	"time"
	"unsafe"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/mousestate"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// heldButtons tracks the mouse buttons Neru holds. A cursor move while any is
// down must go out as drag motion (see moveCursorTo).
var heldButtons mousestate.Tracker

// Mouse and keyboard synthesis via SendInput.
const (
	inputMouse    = 0
	inputKeyboard = 1

	mouseeventfMove        = 0x0001
	mouseeventfLeftDown    = 0x0002
	mouseeventfLeftUp      = 0x0004
	mouseeventfRightDown   = 0x0008
	mouseeventfRightUp     = 0x0010
	mouseeventfMiddleDown  = 0x0020
	mouseeventfMiddleUp    = 0x0040
	mouseeventfWheel       = 0x0800
	mouseeventfHWheel      = 0x1000
	mouseeventfAbsolute    = 0x8000
	mouseeventfVirtualDesk = 0x4000

	// absoluteCoordinateRange spans the virtual desktop in absolute mouse
	// coordinates. Windows maps a value to floor(value * width / 65536).
	absoluteCoordinateRange = 65536

	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCxVirtualScreen = 78
	smCyVirtualScreen = 79

	// dragGlideSteps and dragGlideInterval spread a warp into interpolated
	// motion while a button is held (dragGlidePath). A single jump selects
	// nothing in Notepad and only sometimes in Edge.
	dragGlideSteps    = 20
	dragGlideInterval = 6 * time.Millisecond

	// dragLandingApproach is the length of the short relative move that ends
	// each drag step (dragApproachPoint). Windows doubles relative moves past
	// the first threshold (6 px by default), and a warp can't correct the
	// final move the app reads, so it stays under the threshold on each axis.
	dragLandingApproach = 4

	// dragReleaseSettle lets the app process the last move before the button
	// up. Only Neru's own drags pay it, on mode exit, never on a keystroke.
	dragReleaseSettle    = 20 * time.Millisecond
	keyeventfExtendedKey = 0x0001
	keyeventfKeyUp       = 0x0002

	// neruInjectedTag goes in dwExtraInfo on every keyboard event Neru sends,
	// so the keyboard hook can skip it. LLKHF_INJECTED would also hide other
	// tools' input.
	neruInjectedTag = 0x4E455255 // 'N','E','R','U'

	wheelDelta = 120

	// scrollPixelsPerNotch is how far one notch scrolls Chromium with Windows'
	// default of three lines.
	scrollPixelsPerNotch = 100
	// maxRecordNotches is the most notches that fit the signed 16 bit wheel
	// delta. Larger values wrap and scroll short or backwards.
	maxRecordNotches = math.MaxInt16 / wheelDelta
	// maxWheelRecords is the most records one scroll sends on an axis. They take
	// 0.15 s and move a browser about 437,000 px.
	maxWheelRecords = 16
	maxWheelNotches = maxRecordNotches * maxWheelRecords
	// wheelRecordGap separates two records. Windows adds up the ones an app
	// hasn't read yet. WPF then scrolls one step for both, and two full ones wrap
	// to a small scroll the other way. WPF still lost steps at 5 ms.
	wheelRecordGap = 10 * time.Millisecond
)

// mouseInput and input mirror Win32 MOUSEINPUT/INPUT on 64-bit Windows (40 bytes).
// SendInput rejects the wrong size with ERROR_INVALID_PARAMETER.
type mouseInput struct {
	dx          int32
	dy          int32
	mouseData   uint32
	dwFlags     uint32
	time        uint32
	_           uint32
	dwExtraInfo uintptr
}

type input struct {
	inputType uint32
	_         uint32
	mi        mouseInput
}

// keyboardInput and keyInput mirror Win32 KEYBDINPUT/INPUT. The trailing pad
// keeps the struct at the 40 bytes SendInput's cbSize demands.
type keyboardInput struct {
	wVk         uint16
	wScan       uint16
	dwFlags     uint32
	time        uint32
	dwExtraInfo uintptr
}

type keyInput struct {
	inputType uint32
	_         uint32
	ki        keyboardInput
	_         [8]byte
}

// INPUT must be 40 bytes on 64 bit Windows for either union arm.
var (
	_ [40 - unsafe.Sizeof(input{})]byte
	_ [40 - unsafe.Sizeof(keyInput{})]byte
)

var procSendInput = user32.NewProc("SendInput")

var errSendInputFailed = errors.New("SendInput failed")

// sendOneInput posts one filled INPUT record, for either union arm.
func sendOneInput(event unsafe.Pointer, size uintptr) error {
	ret, _, err := procSendInput.Call(1, uintptr(event), size)
	if ret == 0 {
		if err != nil {
			return fmt.Errorf("SendInput: %w", err)
		}

		return errSendInputFailed
	}

	return nil
}

func sendMouseInput(flags uint32, data uint32) error {
	var event input

	event.inputType = inputMouse
	event.mi.dwFlags = flags
	event.mi.mouseData = data

	return sendOneInput(unsafe.Pointer(&event), unsafe.Sizeof(event))
}

// sendKeyboardInput presses or releases one virtual key.
func sendKeyboardInput(virtualKey uint16, isUp bool) error {
	flags := keyUpFlag(isUp)

	// Without the extended flag Windows reads right Ctrl and right Alt as the
	// left key.
	if extendedVirtualKeys[virtualKey] {
		flags |= keyeventfExtendedKey
	}

	return sendKeyEvent(virtualKey, 0, flags)
}

// sendKeyEvent posts one KEYBDINPUT record tagged with neruInjectedTag.
func sendKeyEvent(virtualKey uint16, scanCode uint16, flags uint32) error {
	var event keyInput

	event.inputType = inputKeyboard
	event.ki.wVk = virtualKey
	event.ki.wScan = scanCode
	event.ki.dwFlags = flags
	event.ki.dwExtraInfo = neruInjectedTag

	return sendOneInput(unsafe.Pointer(&event), unsafe.Sizeof(event))
}

func keyUpFlag(isUp bool) uint32 {
	if isUp {
		return keyeventfKeyUp
	}

	return 0
}

// MoveMouseTo moves the cursor to the given screen point.
func MoveMouseTo(point image.Point) error {
	return moveCursorTo(point)
}

// buttonFlags holds the SendInput flags that press and release one mouse button.
type buttonFlags struct {
	down uint32
	up   uint32
}

// flagsForButton returns the SendInput flags for button.
func flagsForButton(button action.MouseButton) buttonFlags {
	switch button {
	case action.ButtonRight:
		return buttonFlags{down: mouseeventfRightDown, up: mouseeventfRightUp}
	case action.ButtonMiddle:
		return buttonFlags{down: mouseeventfMiddleDown, up: mouseeventfMiddleUp}
	case action.ButtonLeft:
		fallthrough
	default:
		return buttonFlags{down: mouseeventfLeftDown, up: mouseeventfLeftUp}
	}
}

// ClickAt presses and releases button at point with exactly modifiers held.
// SendInput button events have no modifier field, so this takes the same hold
// as scrollWheelNow. A chord still held from the hotkey won't turn the click
// into a ctrl+click.
func ClickAt(point image.Point, button action.MouseButton, modifiers action.Modifiers) error {
	hold, err := holdModifiers(modifiers)
	if err != nil {
		return err
	}

	defer hold.release()

	flags := flagsForButton(button)

	err = buttonEventAt(point, flags.down)
	if err != nil {
		return err
	}

	return sendMouseInput(flags.up, 0)
}

// buttonEventAt moves the cursor to point and posts one button event there.
func buttonEventAt(point image.Point, flags uint32) error {
	err := moveCursorTo(point)
	if err != nil {
		return err
	}

	return sendMouseInput(flags, 0)
}

// MouseDown presses button at point and holds modifiers until the matching
// MouseUp. They stay down for the drag. A failed press undoes its hold.
func MouseDown(point image.Point, button action.MouseButton, modifiers action.Modifiers) error {
	hold, err := holdModifiers(modifiers)
	if err != nil {
		return err
	}

	err = buttonEventAt(point, flagsForButton(button).down)
	if err != nil {
		hold.release()

		return err
	}

	hold.keepForRelease(button)
	heldButtons.SetDown(button, point, modifiers)

	return nil
}

// IsMouseButtonDown returns whether Neru is holding the given button down.
func IsMouseButtonDown(button action.MouseButton) bool {
	return heldButtons.IsDown(button)
}

// HeldMouseButtons returns every button Neru is holding down.
func HeldMouseButtons() []action.MouseButton {
	return heldButtons.HeldButtons()
}

// EnsureMouseUp releases every button Neru is holding down, at the cursor.
func EnsureMouseUp() {
	for _, button := range HeldMouseButtons() {
		_ = mouseUpAtCursor(button)
	}
}

// mouseUpAtCursor releases the given button at the current cursor position.
func mouseUpAtCursor(button action.MouseButton) error {
	pos, err := CurrentCursorPosition()
	if err != nil {
		return err
	}

	return MouseUp(pos, button, 0)
}

// MouseUp releases button at point and drops the press's modifier hold. With
// no Neru press behind it, modifiers are held for the release only. The
// release goes out even if the move fails (dragReleaseAt).
func MouseUp(point image.Point, button action.MouseButton, modifiers action.Modifiers) error {
	hold, err := resumeModifierHold(button, modifiers)
	if err != nil {
		return err
	}

	defer hold.release()

	var released bool

	flags := flagsForButton(button).up
	if heldButtons.IsDown(button) {
		released, err = dragReleaseAt(point, flags)
	} else {
		err = buttonEventAt(point, flags)
		released = err == nil
	}

	// Track the button up even on error. A stale held button turns every later
	// click into a drag.
	if released {
		heldButtons.Clear(button)
	}

	return err
}

// dragGlideTo moves the pointer to target along the glide path, one step per
// dragGlideInterval, ending exactly on target.
func dragGlideTo(target image.Point) error {
	from, err := cursorPosition()
	if err != nil {
		return warpCursor(target)
	}

	path := dragGlidePath(from, target, dragGlideSteps)
	for index, step := range path {
		err = dragStepTo(step)
		if err != nil {
			return err
		}

		if index < len(path)-1 {
			time.Sleep(dragGlideInterval)
		}
	}

	return nil
}

// dragStepTo moves the pointer one drag step onto point. With nothing held it
// just warps.
//
// WinUI text controls (Windows Terminal too) extend a selection only on
// relative motion. Absolute moves select just the character under the press.
// Win32 controls read the endpoints, so absolute works there.
//
// The step is two relative moves, the second at most dragLandingApproach,
// since it may end the drag. The smooth cursor animator also calls this.
func dragStepTo(point image.Point) error {
	if !heldButtons.AnyDown() {
		return warpCursor(point)
	}

	from, err := cursorPosition()
	if err != nil {
		return warpCursor(point)
	}

	approach, split := dragApproachPoint(from, point)
	if split {
		err = dragMotionOnto(from, approach)
		if err != nil {
			return err
		}

		from = approach
	}

	return dragMotionOnto(from, point)
}

// dragMotionOnto posts relative motion between two pixels, then warps to undo
// pointer acceleration so error doesn't accumulate.
//
// A failed relative move is returned, since the drag is made of it. The
// redraw from warpCursor is cosmetic and isn't.
func dragMotionOnto(from, onto image.Point) error {
	if from != onto {
		err := dragMotionBy(onto.Sub(from))
		if err != nil {
			return err
		}
	}

	return warpCursor(onto)
}

// dragApproachPoint returns the pixel a drag step passes before target,
// leaving dragLandingApproach for the final move. False when the step is
// already that short or the approach rounds onto an endpoint.
func dragApproachPoint(from, target image.Point) (image.Point, bool) {
	total := math.Hypot(float64(target.X-from.X), float64(target.Y-from.Y))
	if total <= dragLandingApproach {
		return image.Point{}, false
	}

	approach := pointAlong(from, target, (total-dragLandingApproach)/total)
	if approach == from || approach == target {
		return image.Point{}, false
	}

	return approach, true
}

// dragGlidePath returns the glide points from one point to another in even
// steps, target last. Zero distance gives no path.
func dragGlidePath(from, target image.Point, steps int) []image.Point {
	if from == target || steps < 1 {
		return nil
	}

	points := make([]image.Point, 0, steps)

	for i := 1; i < steps; i++ {
		points = appendGlideStep(
			points,
			from,
			pointAlong(from, target, float64(i)/float64(steps)),
		)
	}

	return appendGlideStep(points, from, target)
}

// appendGlideStep adds a glide step unless it repeats the last pixel. Short
// glides round several steps onto one pixel, each costing a dragGlideInterval.
func appendGlideStep(points []image.Point, from, step image.Point) []image.Point {
	current := from
	if len(points) > 0 {
		current = points[len(points)-1]
	}

	if step == current {
		return points
	}

	return append(points, step)
}

// pointAlong returns the point fraction of the way between two points, rounded
// to the nearest pixel.
func pointAlong(from, target image.Point, fraction float64) image.Point {
	return image.Point{
		X: from.X + int(math.Round(float64(target.X-from.X)*fraction)),
		Y: from.Y + int(math.Round(float64(target.Y-from.Y)*fraction)),
	}
}

// dragMotionBy posts one relative MOUSEEVENTF_MOVE of delta. See dragStepTo.
func dragMotionBy(delta image.Point) error {
	return sendMouseMove(mouseeventfMove, int32(delta.X), int32(delta.Y))
}

// dragMotionTo posts one absolute MOUSEEVENTF_MOVE at point.
//
// While Neru holds a button, SetCursorPos moves the pointer but doesn't redraw
// it. This injected move at the same pixel redraws it. The coordinate floors
// back to the exact pixel.
func dragMotionTo(point image.Point) error {
	desktop := virtualScreenMetrics()

	return sendMouseMove(
		mouseeventfMove|mouseeventfAbsolute|mouseeventfVirtualDesk,
		absoluteCoordinate(point.X, desktop.Min.X, desktop.Dx()),
		absoluteCoordinate(point.Y, desktop.Min.Y, desktop.Dy()),
	)
}

// sendMouseMove posts one MOUSEEVENTF_MOVE. flags decide whether dx and dy are
// absolute virtual desktop coordinates or a relative delta.
func sendMouseMove(flags uint32, deltaX, deltaY int32) error {
	var event input

	event.inputType = inputMouse
	event.mi.dwFlags = flags
	event.mi.dx = deltaX
	event.mi.dy = deltaY

	return sendOneInput(unsafe.Pointer(&event), unsafe.Sizeof(event))
}

// virtualScreenMetrics reads the virtual desktop rectangle Windows maps
// absolute mouse coordinates against.
func virtualScreenMetrics() image.Rectangle {
	left, _, _ := procGetSystemMetrics.Call(smXVirtualScreen)
	top, _, _ := procGetSystemMetrics.Call(smYVirtualScreen)
	width, _, _ := procGetSystemMetrics.Call(smCxVirtualScreen)
	height, _, _ := procGetSystemMetrics.Call(smCyVirtualScreen)

	origin := image.Point{X: int(int32(left)), Y: int(int32(top))}

	return image.Rectangle{
		Min: origin,
		Max: origin.Add(image.Point{X: int(int32(width)), Y: int(int32(height))}),
	}
}

// absoluteCoordinate returns the smallest absolute value that Windows'
// floor(value * size / 65536) maps back to pixel.
func absoluteCoordinate(pixel, origin, size int) int32 {
	if size <= 0 {
		return 0
	}

	offset := min(max(pixel-origin, 0), size-1)
	value := (offset*absoluteCoordinateRange + size - 1) / size

	return int32(min(value, absoluteCoordinateRange-1))
}

// dragReleaseAt moves to point, waits dragReleaseSettle, then releases. It
// reports whether the button up went out, and the first error.
//
// A failed move doesn't block the release. A wrong selection is recoverable,
// a stuck button isn't, since EnsureMouseUp comes through here too. The
// release error outranks the move error.
func dragReleaseAt(point image.Point, flags uint32) (bool, error) {
	moveErr := moveCursorTo(point)

	time.Sleep(dragReleaseSettle)

	err := sendMouseInput(flags, 0)
	if err != nil {
		return false, err
	}

	return true, moveErr
}

// wheelEvent is one unposted MOUSEEVENTF_WHEEL or MOUSEEVENTF_HWHEEL record.
type wheelEvent struct {
	flags uint32
	data  uint32
}

// wheelNotches rounds delta pixels to whole notches, at least one unless it's 0.
//
// Only whole notches scroll every app as far as a real wheel. List views and
// rich text boxes do nothing for half a notch, and WPF scrolls a full step for
// any part of one.
func wheelNotches(delta int) int {
	notches := int(math.Round(float64(delta) / scrollPixelsPerNotch))

	switch {
	case notches == 0 && delta > 0:
		return 1
	case notches == 0 && delta < 0:
		return -1
	default:
		return notches
	}
}

// wheelEvents turns notches into wheel records (see appendWheelRecords).
// Positive notchesY is up and positive notchesX is left, as on macOS and X11.
// MOUSEEVENTF_HWHEEL reads positive as right, so horizontal is negated. A zero
// axis sends nothing.
func wheelEvents(notchesX, notchesY, maxRecords int) []wheelEvent {
	var events []wheelEvent

	events = appendWheelRecords(events, mouseeventfWheel, notchesY, maxRecords)
	events = appendWheelRecords(events, mouseeventfHWheel, -notchesX, maxRecords)

	return events
}

// appendWheelRecords sends each notch of one axis in its own record, up to
// maxRecords. Further notches share those records, and records are added only
// when they don't fit. It stops at maxWheelNotches.
func appendWheelRecords(events []wheelEvent, flags uint32, notches, maxRecords int) []wheelEvent {
	notches = min(max(notches, -maxWheelNotches), maxWheelNotches)
	distance := max(notches, -notches)
	records := max(min(distance, maxRecords), (distance+maxRecordNotches-1)/maxRecordNotches)

	for ; records > 0; records-- {
		step := notches / records
		events = append(events, wheelEvent{flags: flags, data: uint32(int32(step * wheelDelta))})
		notches -= step
	}

	return events
}

// sendWheelRecords passes events to send in order, wheelRecordGap apart. It
// stops at the first error.
func sendWheelRecords(events []wheelEvent, send func(flags, data uint32) error) error {
	for index, event := range events {
		if index > 0 {
			time.Sleep(wheelRecordGap)
		}

		err := send(event.flags, event.data)
		if err != nil {
			return err
		}
	}

	return nil
}

// ScrollWheel scrolls at the cursor on both axes with exactly modifiers held
// (see holdModifiers).
//
// With smooth_scroll.enabled the animator sends eased chunks of whole notches,
// as on Linux.
func ScrollWheel(deltaX, deltaY int, modifiers action.Modifiers) error {
	if deltaX == 0 && deltaY == 0 {
		return nil
	}

	notchesX, notchesY := wheelNotches(deltaX), wheelNotches(deltaY)

	anim, ok := currentAnimation()
	if ok && anim.Scroll.Enabled {
		scrollAnim.Animate(
			notchesX*scrollPixelsPerNotch,
			notchesY*scrollPixelsPerNotch,
			modifiers,
			anim.Scroll.Steps,
			anim.Scroll.MaxDuration,
			anim.Scroll.DurationPerPixel,
		)

		return nil
	}

	// Cancel chunks scheduled before animation was switched off.
	scrollAnim.Stop()

	return scrollWheelNow(notchesX, notchesY, modifiers)
}

// scrollWheelNow injects the whole scroll at once.
func scrollWheelNow(notchesX, notchesY int, modifiers action.Modifiers) error {
	hold, err := holdModifiers(modifiers)
	if err != nil {
		return err
	}

	defer hold.release()

	return sendWheelRecords(wheelEvents(notchesX, notchesY, maxWheelRecords), sendMouseInput)
}

// CurrentCursorPosition returns the current cursor location.
func CurrentCursorPosition() (image.Point, error) {
	return cursorPosition()
}
