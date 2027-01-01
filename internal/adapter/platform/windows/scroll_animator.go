//go:build windows

package windows

import (
	"math"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/scrollanim"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// scrollGranularity is the smallest wheel step in caller pixels: one wheel
// unit (1/120 of a notch), a quarter pixel. It lets scrolls animate below a
// notch like Wayland, which X11 can't.
const scrollGranularity = 1.0 / wheelUnitsPerPixel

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

// Granularity is one wheel unit, so chunks convert to mouseData exactly.
func (s *sendInputScrollSession) Granularity() float64 { return scrollGranularity }

// Inject sends one chunk as wheel records.
func (s *sendInputScrollSession) Inject(deltaX, deltaY float64) error {
	// Same signs as wheelEvents. Positive deltaY is up, positive deltaX is
	// left, so only X is negated.
	return sendWheelRecords(wheelRecords(
		int(math.Round(deltaY*wheelUnitsPerPixel)),
		int(math.Round(-deltaX*wheelUnitsPerPixel)),
	), sendMouseInput)
}

// Close releases the modifier hold.
func (s *sendInputScrollSession) Close() {
	s.hold.release()
}

// scrollAnim spreads every animated scroll over time.
var scrollAnim = scrollanim.New(
	newSendInputScrollSession,
	func() int { return maxWheelUnits },
)

// ScrollDone returns a channel that closes once every scroll has gone out.
func ScrollDone() <-chan struct{} {
	return scrollAnim.Done()
}
