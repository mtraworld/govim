package ports

import (
	"context"
	"image"

	"github.com/y3owk1n/neru/v2/internal/domain/action"
	"github.com/y3owk1n/neru/v2/internal/domain/event"
)

// MousePort synthesizes mouse button and wheel input at the OS level: clicks,
// presses and releases at a point, and scrolls at the cursor. Implementations
// live in internal/adapter/mouse.
//
// The mode handler calls it under its lock, so implementations take only leaf
// locks and never call back into the app.
//
// A platform with no injection path refuses every call, and the mouse_buttons
// and scroll capability entries must agree.
type MousePort interface {
	// PublishTo sets the bus that held_mouse_buttons goes to, each time the
	// held set changes for any reason. Call it before the first action.
	PublishTo(bus *event.Bus)

	// HeldMouseButtons returns the buttons this process holds, such as
	// left,middle, as held_mouse_buttons reports them. Never the user's own
	// presses. It must not wait for an action in progress.
	HeldMouseButtons() string

	// PerformActionAtPoint executes a mouse action at the specified point.
	//
	// A left click while left is held ends that drag at the point. Any other
	// click first releases every held button. A toggle releases a held button
	// or presses a free one, by what this process holds. move_mouse and
	// move_mouse_relative move the cursor there. Scroll actions are refused,
	// use Scroll. Every failure comes back as CodeActionFailed wrapping the
	// reason.
	PerformActionAtPoint(
		ctx context.Context,
		actionType action.Type,
		point image.Point,
		modifiers action.Modifiers,
	) error

	// Scroll scrolls at the cursor with modifiers held, so ctrl zooms where
	// plain pans. Releases every held button first. A backend that can't hold
	// modifiers returns derrors.CodeNotSupported for a non-empty set, since a
	// scroll that drops ctrl looks like a broken binding.
	Scroll(ctx context.Context, deltaX, deltaY int, modifiers action.Modifiers) error

	// ScrollDone returns a channel that closes once every scroll sent so far has
	// gone out. Smooth and long scrolls go out after Scroll returns, and each
	// part goes to the window under the cursor at that moment.
	ScrollDone() <-chan struct{}

	// ReleaseHeldButtons releases any button this process still holds, as when
	// a mode exit, pause or bailed chain interrupts a drag.
	//
	// Must be idempotent and safe with nothing held. It runs on every mode
	// exit.
	ReleaseHeldButtons(ctx context.Context) error
}
