//go:build linux

package inject

import (
	"math"
	"time"

	linuxplatform "github.com/y3owk1n/neru/v2/internal/adapter/platform/linux"
	"github.com/y3owk1n/neru/v2/internal/adapter/platform/scrollanim"
	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// hyprlandScrollSession injects an animated modified scroll, or a long
// unanimated one, on Hyprland as uinput notches, with any modifier held on the
// virtual keyboard. Hyprland drops virtual pointer scrolls while a virtual
// keyboard modifier is down (#1474). Granularity is one notch.
type hyprlandScrollSession struct {
	pressed action.Modifiers
	restore func()
	// answers waits for an answer from Hyprland, and returns false without one.
	answers func(timeout time.Duration) bool
	// unread counts the wheel events sent since Hyprland last answered.
	unread int
}

// newHyprlandScrollSession presses the modifiers and holds them for the whole
// animation.
func newHyprlandScrollSession(modifiers action.Modifiers) (scrollanim.Session, error) {
	err := waylandScrollBackendAvailable()
	if err != nil {
		return nil, err
	}

	restore := liftPhysicalModifiers(waitForScrollDelivery)

	pressed, err := pressWaylandModifiers(modifiers)
	if err != nil {
		restore()

		return nil, err
	}

	waitForWaylandModifierPress()
	waitForPointerMove()

	return &hyprlandScrollSession{
		pressed: pressed,
		restore: restore,
		answers: linuxplatform.WaylandSyncModifiers,
	}, nil
}

func (s *hyprlandScrollSession) Granularity() float64 { return scrollPixelsPerNotch }

func (s *hyprlandScrollSession) Inject(deltaX, deltaY float64) error {
	err := s.notchAxis(uinputScrollAxisVertical, deltaY)
	if err != nil {
		return err
	}

	return s.notchAxis(uinputScrollAxisHorizontal, deltaX)
}

// Close releases only what this session pressed.
func (s *hyprlandScrollSession) Close() {
	defer s.restore()

	if s.pressed == 0 {
		return
	}

	waitForScrollDelivery()

	_ = releaseWaylandModifiers(s.pressed)
}

// notchAxis emits one chunk as wheel notches. Chunks are whole notches, so
// rounding only absorbs float error.
func (s *hyprlandScrollSession) notchAxis(axis int, delta float64) error {
	if math.Abs(delta) < scrollPixelsPerNotch/2 {
		return nil
	}

	events := wheelEvents(int(math.Round(delta)), wheelPerFrame)

	// Hyprland reads input and answers on one thread, so an answer means that it
	// has read the earlier events. Without one, more events could make the kernel
	// drop them all.
	if s.unread+len(events) > maxUnreadWheelEvents {
		if !s.answers(inputSyncTimeout) {
			return derrors.New(derrors.CodeActionFailed, "Hyprland did not read the scroll in time")
		}

		s.unread = 0
	}

	s.unread += len(events)

	return uinputScrollBatch(axis, events)
}
