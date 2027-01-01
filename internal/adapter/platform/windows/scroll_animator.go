//go:build windows

package windows

import (
	"math"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/scrollanim"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// maxFrameNotches is the most notches an animation frame sends one by one. More
// go out as one record, or the waits between them would slow down long scrolls.
const maxFrameNotches = 4

// sendInputScrollSession injects wheel events through SendInput, holding a
// modifier for the whole animation.
type sendInputScrollSession struct {
	hold modifierHold
}

func newSendInputScrollSession(modifiers action.Modifiers) (scrollanim.Session, error) {
	hold, err := holdModifiers(modifiers)
	if err != nil {
		return nil, err
	}

	return &sendInputScrollSession{hold: hold}, nil
}

// Granularity is one notch (see wheelNotches).
func (s *sendInputScrollSession) Granularity() float64 { return scrollPixelsPerNotch }

// Inject sends one chunk.
func (s *sendInputScrollSession) Inject(deltaX, deltaY float64) error {
	return sendWheelRecords(frameEvents(
		int(math.Round(deltaX/scrollPixelsPerNotch)),
		int(math.Round(deltaY/scrollPixelsPerNotch)),
	), sendMouseInput)
}

// frameEvents returns the wheel records of one animation frame.
func frameEvents(notchesX, notchesY int) []wheelEvent {
	maxRecords := 1
	if max(notchesX, -notchesX, notchesY, -notchesY) <= maxFrameNotches {
		maxRecords = maxFrameNotches
	}

	return wheelEvents(notchesX, notchesY, maxRecords)
}

// Close releases the modifier hold.
func (s *sendInputScrollSession) Close() {
	s.hold.release()
}

// scrollAnim spreads every animated scroll over time.
var scrollAnim = scrollanim.New(
	newSendInputScrollSession,
	func() int { return maxWheelNotches },
)

// ScrollDone returns a channel that closes once every scroll has gone out.
func ScrollDone() <-chan struct{} {
	return scrollAnim.Done()
}
