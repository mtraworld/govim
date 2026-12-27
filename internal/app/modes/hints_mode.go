package modes

import (
	"context"
	"image"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/domain/modecmd"
)

// Mode, then each optional extension hints implements (extensions.go).
var (
	_ Mode                   = (*HintsMode)(nil)
	_ selectionTracker       = (*HintsMode)(nil)
	_ cursorFollowSelector   = (*HintsMode)(nil)
	_ exitStepReporter       = (*HintsMode)(nil)
	_ inputEditor            = (*HintsMode)(nil)
	_ hotkeyOverrideReporter = (*HintsMode)(nil)
	_ themeRefresher         = (*HintsMode)(nil)
	_ screenRefresher        = (*HintsMode)(nil)
	_ strategyReporter       = (*HintsMode)(nil)
	_ captureScopeReporter   = (*HintsMode)(nil)
)

// HintsMode implements the Mode interface for hints-based navigation.
//
// A session has a selection only while the cursor doesn't follow it. When it
// follows, the cursor is the selection, so actions still aim at the cursor
// after the user moves it.
type HintsMode struct {
	baseMode
	selectionMethods
}

// NewHintsMode creates a new hints mode implementation.
func NewHintsMode(handler *handlerState) *HintsMode {
	return &HintsMode{
		baseMode:       newBaseMode(handler, "HintsMode"),
		owner:          handler,
		session:        handler.hintsSession,
		refreshPointer: handler.refreshHintsVirtualPointer,
		afterFollow:    handler.refreshHintsVirtualPointer,
	}
}

// Activate enters hints mode with the activation's flags.
func (m *HintsMode) Activate(activation modecmd.Activation) {
	m.handler.activateHintModeWithAction(activation)
}

// HandleKey processes a key press within hints mode.
func (m *HintsMode) HandleKey(key string) {
	m.handler.handleHintsModeKey(key)
}

// RefreshForMonitorMove rescans hints on the display the cursor landed on,
// keeping the session's filters. Nothing to label exits the mode.
func (m *HintsMode) RefreshForMonitorMove(ctx context.Context, targetBounds image.Rectangle) {
	m.handler.refreshHintsForMonitorMove(ctx, targetBounds)
}

// RefreshForThemeChange redraws the current labels in the new colors without
// rescanning. An open search box is redrawn too, since some backends paint it
// on the same surface and would otherwise drop it.
func (m *HintsMode) RefreshForThemeChange() bool {
	handler := m.handler

	if handler.hints == nil || handler.hints.Context == nil {
		return false
	}

	hintCollection := handler.hints.Context.Hints()
	if hintCollection == nil {
		return false
	}

	handler.redrawFrame(
		handler.hintsFrame(hintCollection.All()),
		"refresh hints after theme change",
	)

	if handler.hints.Context.SearchActive() {
		handler.drawHintSearchInput()
	}

	return true
}

// RefreshForScreenChange rescans hints on the changed display with the
// session's filters. Nothing to label exits the mode. Returns false only when
// hints are disabled, so the caller resizes the overlay.
func (m *HintsMode) RefreshForScreenChange(ctx context.Context) bool {
	handler := m.handler

	if handler.config == nil || !handler.config.Hints.Enabled {
		return false
	}

	if handler.refreshHintsForScreenChange(ctx) {
		handler.logger.Debug("Hint overlay resized and regenerated for new screen bounds")
	} else {
		handler.logger.Debug("Hints left the mode during the screen-change refresh")
	}

	return true
}

// Exit tears hints mode down.
func (m *HintsMode) Exit() {
	m.handler.cleanupHintsMode()
}

// ApplyCursorFollowSelection sets or toggles the preference. Turning it on
// moves the cursor to the selection, which then ends.
func (m *HintsMode) ApplyCursorFollowSelection(desired *bool) (bool, bool) {
	enabled, ok := m.selectionMethods.ApplyCursorFollowSelection(desired)
	if enabled {
		m.ClearSelectionPoint()
	}

	return enabled, ok
}

// PlaceSelectionPoint moves the selection onto point, unless the cursor
// follows it.
func (m *HintsMode) PlaceSelectionPoint(point image.Point) {
	if follows, ok := m.CursorFollowSelection(); !ok || follows {
		return
	}

	m.selectionMethods.PlaceSelectionPoint(point)
}

// ExitSteps reports the --on-exit steps this hint session was activated with.
func (m *HintsMode) ExitSteps() []string {
	if m.handler.hints == nil || m.handler.hints.Context == nil {
		return nil
	}

	return m.handler.hints.Context.OnExit()
}

// ResetInput is a deliberate no-op. Hints has no input to clear short of
// re-entering the mode.
func (m *HintsMode) ResetInput() {}

// Backspace takes back the last typed character of the hint label being
// entered, and forgets where a cycle_hint walk had got to.
func (m *HintsMode) Backspace() {
	handler := m.handler

	// During a --repeat copy the typed keys are held, not in the manager.
	if handler.holdingLabelKeys() {
		if count := len(handler.heldLabelKeys); count > 0 {
			handler.heldLabelKeys = handler.heldLabelKeys[:count-1]
		}

		return
	}

	if handler.hints != nil && handler.hints.Context != nil &&
		handler.hints.Context.Manager() != nil {
		backspaceErr := handler.hints.Context.Manager().HandleBackspace()
		if backspaceErr != nil {
			handler.logger.Error("Hint backspace failed", zap.Error(backspaceErr))
		}
	}

	handler.cycleHintIndex = -1

	// An emptied label ends typing, so a held scan can run.
	handler.resumeAutoRefreshIfIdle()
}

// HasAppHotkeyOverrides reports whether [[hints.app_configs]] binds any per-app
// hotkey or select_with entry.
func (m *HintsMode) HasAppHotkeyOverrides() bool {
	if m.handler.config == nil {
		return false
	}

	return m.handler.config.Hints.HasAppHotkeyOverrides() ||
		m.handler.config.Hints.HasAppSelectWithOverrides()
}

// ActiveStrategy reports the strategy the open hint session scanned with.
func (m *HintsMode) ActiveStrategy() string {
	if m.handler.hints == nil || m.handler.hints.Context == nil {
		return ""
	}

	return m.handler.hints.Context.ActiveStrategy()
}
