package modes

import (
	"context"

	"go.uber.org/zap"

	domainHint "github.com/y3owk1n/neru/v2/internal/domain/hint"
)

// ProbeHints returns the labeled hints that hints mode would draw for the
// focused window, without drawing or entering the mode. Backs
// `neru query hints`. Run from a terminal, it reports the terminal's elements.
func (h *Handler) ProbeHints(
	ctx context.Context,
	filterRoles []string,
	filterTextContains []string,
	strategy string,
	captureScope string,
	labelDirection string,
	splitWord bool,
) ([]*domainHint.Interface, error) {
	bundleID, bundleErr := h.actionService.FocusedAppBundleID(ctx)
	if bundleErr != nil {
		h.logger.Debug("Failed to get the focused app for the hints probe", zap.Error(bundleErr))
	}

	// ScreenBounds picks the monitor under the cached cursor on Wayland.
	h.syncCursorPosition(ctx)

	pointerScreen, boundsErr := h.actionService.ScreenBounds(ctx)
	if boundsErr != nil {
		return nil, boundsErr
	}

	generated, genErr := h.hintService.ProbeHints(
		ctx,
		filterRoles,
		filterTextContains,
		bundleID,
		strategy,
		captureScope,
		labelDirection,
		splitWord,
	)
	if genErr != nil {
		return nil, genErr
	}

	if captureScope == "" {
		captureScope = h.hintScopeForApp(bundleID)
	}

	screen := h.hintScreen(ctx, generated, captureScope, pointerScreen)

	return filterHintsForScreen(generated, screen), nil
}

// hintScopeForApp returns the configured hints scope for bundleID.
func (h *Handler) hintScopeForApp(bundleID string) string {
	h.mu.Lock()
	defer h.mu.Unlock()

	return h.config.Hints.CaptureScopeForApp(bundleID)
}
