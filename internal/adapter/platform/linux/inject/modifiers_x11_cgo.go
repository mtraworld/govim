//go:build linux && cgo

package inject

/*
#cgo linux pkg-config: x11 xtst
#include "../x11_accessibility.h"
#include "../x11_physical_keys.h"
*/
import "C"

import (
	"github.com/y3owk1n/neru/v2/internal/adapter/platform/modifierstate"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// x11ModifierKeysyms lists every modifier keysym, canonical key first. Both
// sides are listed since either presents the modifier. Meta goes last because
// it usually shares a keycode with Super, and the plan reads each keycode once.
var x11ModifierKeysyms = []struct {
	keysym    C.KeySym
	modifier  action.Modifiers
	canonical bool
}{
	{C.XK_Shift_L, action.ModShift, true},
	{C.XK_Shift_R, action.ModShift, false},
	{C.XK_Control_L, action.ModCtrl, true},
	{C.XK_Control_R, action.ModCtrl, false},
	{C.XK_Alt_L, action.ModAlt, true},
	{C.XK_Alt_R, action.ModAlt, false},
	{C.XK_Super_L, action.ModCmd, true},
	{C.XK_Super_R, action.ModCmd, false},
	{C.XK_Meta_L, action.ModCmd, false},
	{C.XK_Meta_R, action.ModCmd, false},
}

// x11ModifierHold is the modifier state faked for one injection: keys
// released and keys pressed.
type x11ModifierHold struct {
	display *C.Display
	plan    modifierstate.Plan

	// unannounced skips announcing keys to the tap (FeedKeyX11).
	unannounced bool
}

// x11HoldModifiers makes the X server present exactly modifiers and returns
// the hold that undoes it. X button events carry the live modifier state, so
// a scroll bound to Ctrl+J would otherwise arrive as ctrl+scroll (zoom).
//
// Caller must release the hold on every path, including failure.
//
// A modifier with no key in the keymap (cmd with no Super) is skipped
// silently. Each hold costs a keymap round trip. With a key to suppress,
// the hold and its release also ask each real keyboard. With no grab active the key events reach the
// focused window.
func x11HoldModifiers(display *C.Display, modifiers action.Modifiers) x11ModifierHold {
	return x11HoldModifiersFor(display, modifiers, false)
}

// x11HoldModifiersFor is x11HoldModifiers with an unannounced option.
func x11HoldModifiersFor(
	display *C.Display,
	modifiers action.Modifiers,
	unannounced bool,
) x11ModifierHold {
	hold := x11ModifierHold{
		display:     display,
		plan:        modifierstate.PlanFor(x11ModifierKeys(display), modifiers),
		unannounced: unannounced,
	}

	if len(hold.plan.Suppress) > 0 {
		physical, _ := x11PhysicalKeycodes(display)

		// Plan again after asking the keyboards. A key let go of in between would
		// look like one that a program holds.
		hold.plan = modifierstate.PlanFor(x11ModifierKeys(display), modifiers)
		hold.plan.MarkPhysical(physical)
	}

	for _, edit := range hold.plan.Suppress {
		hold.inject(edit, false)
	}

	for _, edit := range hold.plan.Press {
		hold.inject(edit, true)
	}

	return hold
}

// inject presses or releases one plan key. It announces first, since the
// grab on another goroutine may see the event before a late announcement.
// XTest can't tag events, so an announcement matches by modifier and
// direction, and a user press in the gap can match it. The tap expires
// stale announcements.
func (h x11ModifierHold) inject(edit modifierstate.Edit, pressed bool) {
	if !h.unannounced {
		recordSyntheticModifier(edit.Modifier, pressed)
	}

	h.send(edit, pressed)
}

// send presses or releases one plan key without announcing it.
func (h x11ModifierHold) send(edit modifierstate.Edit, pressed bool) {
	state := C.int(0)
	if pressed {
		state = 1
	}

	C.neru_ax_key_event(h.display, C.uint(edit.Keycode), state)
}

// release lets go of pressed keys and presses back the suppressed ones the user
// still holds. The user may have changed keys meanwhile.
func (h x11ModifierHold) release() {
	for _, edit := range h.plan.Press {
		h.inject(edit, false)
	}

	if len(h.plan.Suppress) == 0 {
		return
	}

	plan := h.plan
	if physical, ok := x11PhysicalKeycodes(h.display); ok {
		plan = plan.WithoutReleased(physical)
	}

	restored := plan.Restore(x11HeldModifierKeycodes(h.display))
	if len(restored) == 0 {
		return
	}

	for _, edit := range restored {
		h.inject(edit, true)
	}

	// The user may have let go just before that press. The release isn't
	// announced, since the tap should take it as the user's.
	if physical, ok := x11PhysicalKeycodes(h.display); ok {
		for _, edit := range restored {
			if edit.LetGo(physical) {
				h.send(edit, false)
			}
		}
	}
}

// x11DragModifiers keeps a mouse down's hold for the mouse up. X keycodes
// belong to the server, so the plan replays on the release's own connection.
var x11DragModifiers modifierstate.Stash

// keepForRelease keeps this hold until button (the X11 button number) is
// released, so a shift+drag stays shifted. The release replays this plan so
// the drag's modifiers are decided once.
func (h x11ModifierHold) keepForRelease(button C.uint) {
	x11DragModifiers.Put(uint32(button), h.plan)
}

// x11ResumeModifierHold returns the hold the press of button kept. With no
// such press (a bare mouse up) it takes a fresh hold of modifiers.
func x11ResumeModifierHold(
	display *C.Display,
	button C.uint,
	modifiers action.Modifiers,
) x11ModifierHold {
	if plan, held := x11DragModifiers.Take(uint32(button)); held {
		return x11ModifierHold{display: display, plan: plan}
	}

	return x11HoldModifiers(display, modifiers)
}

// x11ModifierKeys reads the live keymap and reports every modifier key on it.
func x11ModifierKeys(display *C.Display) []modifierstate.Key {
	var keymap [C.NERU_AX_KEYMAP_BYTES]C.char

	C.neru_ax_query_keymap(display, &keymap[0])

	keys := make([]modifierstate.Key, 0, len(x11ModifierKeysyms))

	for _, entry := range x11ModifierKeysyms {
		keycode := uint32(C.neru_ax_keysym_to_keycode(display, entry.keysym))

		keys = append(keys, modifierstate.Key{
			Keycode:  keycode,
			Modifier: entry.modifier,
			Held: keycode != 0 &&
				C.neru_ax_keycode_is_held(&keymap[0], C.uint(keycode)) != 0,
			Canonical: entry.canonical,
		})
	}

	return keys
}

// x11HeldModifierKeycodes reports which modifier keycodes are down now.
func x11HeldModifierKeycodes(display *C.Display) []uint32 {
	var held []uint32

	for _, key := range x11ModifierKeys(display) {
		if key.Held {
			held = append(held, key.Keycode)
		}
	}

	return held
}

// x11PhysicalKeycodes returns the keycodes real keyboards hold now, or false when
// the server can't tell.
func x11PhysicalKeycodes(display *C.Display) ([]uint32, bool) {
	var keymap [C.NERU_AX_KEYMAP_BYTES]C.char

	if C.neru_x11_physical_keymap(display, &keymap[0]) == 0 {
		return nil, false
	}

	var held []uint32

	for keycode := range uint32(C.NERU_AX_KEYMAP_BITS) {
		if C.neru_ax_keycode_is_held(&keymap[0], C.uint(keycode)) != 0 {
			held = append(held, keycode)
		}
	}

	return held, true
}
