package mouse

import (
	"context"
	"image"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
	"github.com/y3owk1n/neru/v2/internal/domain/event"
	"github.com/y3owk1n/neru/v2/internal/ports"
)

// Backend is one platform's mouse injection. The simulation supplies its own.
type Backend struct {
	// HeldButtons returns the buttons this process holds, in release order.
	HeldButtons func() []action.MouseButton
	ReleaseAll  func()
	Click       func(point image.Point, button action.MouseButton, modifiers action.Modifiers) error
	Down        func(point image.Point, button action.MouseButton, modifiers action.Modifiers) error
	Up          func(point image.Point, button action.MouseButton, modifiers action.Modifiers) error
	Move        func(point image.Point) error
	Scroll      func(deltaX, deltaY int, modifiers action.Modifiers) error
	ScrollDone  func() <-chan struct{}
}

// Adapter implements ports.MousePort.
type Adapter struct {
	logger  *zap.Logger
	backend Backend
	events  *event.Bus

	// mu lets one button action run at a time, so a press can't land inside a
	// click and changes publish in order.
	mu sync.Mutex

	// published is the held set after the last finished action. Status reads
	// it without mu, so it never waits for a post.
	published atomic.Pointer[string]
}

// NewAdapter creates the mouse adapter for this platform. A nil logger is
// replaced with a no-op.
func NewAdapter(logger *zap.Logger) *Adapter {
	return NewAdapterWithBackend(logger, platformBackend())
}

// NewAdapterWithBackend is NewAdapter with the injection supplied, for tests.
func NewAdapterWithBackend(logger *zap.Logger, backend Backend) *Adapter {
	if logger == nil {
		logger = zap.NewNop()
	}

	a := &Adapter{logger: logger.Named("mouse"), backend: backend}
	a.published.Store(new(buttonNames(backend.HeldButtons())))

	return a
}

// PublishTo implements ports.MousePort.
func (a *Adapter) PublishTo(bus *event.Bus) {
	a.events = bus
}

// HeldMouseButtons implements ports.MousePort.
func (a *Adapter) HeldMouseButtons() string {
	return *a.published.Load()
}

// PerformActionAtPoint executes a mouse action at the specified point.
func (a *Adapter) PerformActionAtPoint(
	ctx context.Context,
	actionType action.Type,
	point image.Point,
	modifiers action.Modifiers,
) error {
	err := checkContext(ctx)
	if err != nil {
		return err
	}

	if ce := a.logger.Check(zap.DebugLevel, "Performing action at point"); ce != nil {
		ce.Write(
			zap.String("action", actionType.String()),
			zap.Int("x", point.X),
			zap.Int("y", point.Y),
			zap.String("modifiers", modifiers.String()),
		)
	}

	err = a.perform(actionType, point, modifiers)
	if err != nil {
		return derrors.Wrap(err, derrors.CodeActionFailed, "failed to perform action at point")
	}

	return nil
}

// Scroll performs a scroll action at the current cursor position.
func (a *Adapter) Scroll(
	_ context.Context,
	deltaX, deltaY int,
	modifiers action.Modifiers,
) error {
	if ce := a.logger.Check(zap.DebugLevel, "Performing scroll"); ce != nil {
		ce.Write(
			zap.Int("delta_x", deltaX),
			zap.Int("delta_y", deltaY),
			zap.String("modifiers", modifiers.String()),
		)
	}

	a.releaseAll()

	err := a.backend.Scroll(deltaX, deltaY, modifiers)
	if err != nil {
		// derrors matches only the outermost code, so pass CodeNotSupported
		// through unwrapped.
		if derrors.IsNotSupported(err) {
			return err
		}

		return derrors.Wrap(err, derrors.CodeActionFailed, "failed to scroll")
	}

	return nil
}

// ScrollDone returns a channel that closes once every scroll has gone out.
func (a *Adapter) ScrollDone() <-chan struct{} {
	return a.backend.ScrollDone()
}

// ReleaseHeldButtons releases any mouse button this process still holds down.
func (a *Adapter) ReleaseHeldButtons(ctx context.Context) error {
	err := checkContext(ctx)
	if err != nil {
		return err
	}

	a.releaseAll()

	return nil
}

func buttonNames(buttons []action.MouseButton) string {
	names := make([]string, len(buttons))
	for i, button := range buttons {
		names[i] = button.String()
	}

	return strings.Join(names, ",")
}

// publishHeldButtons publishes the held set if it changed. Run it after a
// failure too, since that can still press or release a button. Caller must
// hold mu.
func (a *Adapter) publishHeldButtons() {
	held := buttonNames(a.backend.HeldButtons())
	if held == a.HeldMouseButtons() {
		return
	}

	a.published.Store(new(held))
	a.events.Publish(event.Event{Name: event.HeldMouseButtons, HeldMouseButtons: held})
}

// releaseAll releases every held button. Mode exit calls it under the mode
// lock, so with nothing held it must not wait for another action's post.
func (a *Adapter) releaseAll() {
	if len(a.backend.HeldButtons()) == 0 {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	a.backend.ReleaseAll()
	a.publishHeldButtons()
}

func (a *Adapter) perform(
	actionType action.Type,
	point image.Point,
	modifiers action.Modifiers,
) error {
	var err error

	button, phase, isButton := actionType.MouseButtonPhase()
	switch {
	case isButton:
		err = a.performButton(button, phase, point, modifiers)
	case actionType == action.TypeMoveMouse || actionType == action.TypeMoveMouseRelative:
		err = a.backend.Move(point)
	case actionType == action.TypeScroll:
		return derrors.Newf(
			derrors.CodeInvalidInput,
			"scroll actions should use Scroll method: %s",
			actionType,
		)
	default:
		return derrors.Newf(derrors.CodeInvalidInput, "unsupported action type: %s", actionType)
	}

	if err != nil {
		return derrors.Wrap(err, derrors.CodeActionFailed, "failed to perform action")
	}

	return nil
}

func (a *Adapter) performButton(
	button action.MouseButton,
	phase action.MousePhase,
	point image.Point,
	modifiers action.Modifiers,
) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	defer a.publishHeldButtons()

	held := slices.Contains(a.backend.HeldButtons(), button)

	switch {
	case phase == action.PhaseClick:
		return a.click(button, held, point, modifiers)
	case phase == action.PhaseUp, phase == action.PhaseToggle && held:
		return a.backend.Up(point, button, modifiers)
	default:
		return a.backend.Down(point, button, modifiers)
	}
}

// click releases every held button, then clicks. Caller must hold mu.
func (a *Adapter) click(
	button action.MouseButton,
	held bool,
	point image.Point,
	modifiers action.Modifiers,
) error {
	// With left held, a left click ends the drag like --state up.
	if button == action.ButtonLeft && held {
		err := a.backend.Up(point, button, modifiers)
		a.backend.ReleaseAll()

		return err
	}

	a.backend.ReleaseAll()

	// Clicking a button that did not release would end its drag and leave it
	// recorded as held.
	if slices.Contains(a.backend.HeldButtons(), button) {
		return derrors.Newf(
			derrors.CodeActionFailed,
			"failed to release %s before click",
			button,
		)
	}

	return a.backend.Click(point, button, modifiers)
}

func checkContext(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return derrors.Wrap(ctx.Err(), derrors.CodeContextCanceled, "operation canceled")
	default:
		return nil
	}
}

var _ ports.MousePort = (*Adapter)(nil)
