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
	// HeldButtons snapshots the process's tracker in release order.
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

	// A press between the down and up of a click would leave a phantom
	// hold. Mode exit takes only holdsMu so it never waits for a plain click.
	postMu  sync.Mutex
	holdsMu sync.Mutex

	// Status reads the last settled result under the mode lock. It must
	// neither wait for an in-flight post nor see a press that can roll back.
	published atomic.Pointer[string]
}

// NewAdapter creates the mouse adapter for this platform. A nil logger is
// replaced with a no-op.
func NewAdapter(logger *zap.Logger) *Adapter {
	return NewAdapterWithBackend(logger, platformBackend())
}

// NewAdapterWithBackend builds the same adapter around an injected backend.
func NewAdapterWithBackend(logger *zap.Logger, backend Backend) *Adapter {
	if logger == nil {
		logger = zap.NewNop()
	}

	a := &Adapter{logger: logger.Named("mouse"), backend: backend}
	a.published.Store(new(buttonNames(backend.HeldButtons())))

	return a
}

// PublishTo connects the event bus before the first action.
func (a *Adapter) PublishTo(bus *event.Bus) {
	a.events = bus
}

// HeldMouseButtons returns the same set hooks and watch receive.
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

// publishHeldButtons runs under holdsMu even on failure. A release can succeed
// despite an error, and cleanup can leave a button held for the next retry.
func (a *Adapter) publishHeldButtons() {
	held := buttonNames(a.backend.HeldButtons())
	if held == a.HeldMouseButtons() {
		return
	}

	a.published.Store(new(held))
	a.events.Publish(event.Event{Name: event.HeldMouseButtons, HeldMouseButtons: held})
}

func (a *Adapter) releaseAll() {
	a.holdsMu.Lock()
	defer a.holdsMu.Unlock()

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
	a.postMu.Lock()
	defer a.postMu.Unlock()

	if phase == action.PhaseClick {
		click, err := a.releaseForClick(button, point, modifiers)
		if !click {
			return err
		}

		return a.backend.Click(point, button, modifiers)
	}

	a.holdsMu.Lock()
	defer a.holdsMu.Unlock()
	defer a.publishHeldButtons()

	if phase == action.PhaseUp ||
		(phase == action.PhaseToggle && slices.Contains(a.backend.HeldButtons(), button)) {
		return a.backend.Up(point, button, modifiers)
	}

	return a.backend.Down(point, button, modifiers)
}

// releaseForClick reports whether a full click should follow the releases.
func (a *Adapter) releaseForClick(
	button action.MouseButton,
	point image.Point,
	modifiers action.Modifiers,
) (bool, error) {
	a.holdsMu.Lock()
	defer a.holdsMu.Unlock()
	defer a.publishHeldButtons()

	// A left click ends a left drag at the click point.
	if button == action.ButtonLeft && slices.Contains(a.backend.HeldButtons(), button) {
		err := a.backend.Up(point, button, modifiers)
		a.backend.ReleaseAll()

		return false, err
	}

	a.backend.ReleaseAll()

	// A click's up would end this drag without clearing the tracker.
	if slices.Contains(a.backend.HeldButtons(), button) {
		return false, derrors.Newf(
			derrors.CodeActionFailed,
			"failed to release %s before click",
			button,
		)
	}

	return true, nil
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
