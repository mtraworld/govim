package modes

import (
	"context"
	"image"
	"time"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/app/services"
	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/domain"
	"github.com/y3owk1n/neru/v2/internal/domain/modecmd"
)

// captureScopeBundleTimeout bounds the focused app lookup for a per-app
// scope, so a slow AX answer can't stall activation.
const captureScopeBundleTimeout = time.Second

// captureScoped is a config section with a capture scope and per-app
// overrides (bisect, grid, recursive grid).
type captureScoped interface {
	HasAppCaptureScopeOverrides() bool
	CaptureScopeForApp(bundleID string) string
}

// resolveCaptureScope returns the scope a session starts from. Precedence is
// --capture-scope, then the focused app's app_configs entry, then the section.
// A failed app lookup falls back to the section. mode is for the log.
func (h *handlerState) resolveCaptureScope(
	mode string,
	activation modecmd.Activation,
	section captureScoped,
) string {
	if activation.CaptureScope != nil {
		return *activation.CaptureScope
	}

	if !section.HasAppCaptureScopeOverrides() {
		return section.CaptureScopeForApp("")
	}

	bundleCtx, bundleCancel := context.WithTimeout(h.ctx, captureScopeBundleTimeout)
	bundleID, bundleIDErr := h.actionService.FocusedAppBundleID(bundleCtx)

	bundleCancel()

	if bundleIDErr != nil {
		h.logger.Debug("Failed to get the focused app for the capture scope",
			zap.String("mode", mode), zap.Error(bundleIDErr))

		return section.CaptureScopeForApp("")
	}

	return section.CaptureScopeForApp(bundleID)
}

// captureArea returns the display a session opens on and the region it starts
// from, both in global coordinates. With the screen scope, or no reported
// window, both are the pointer's display. mode is for the log.
func (h *handlerState) captureArea(mode, scope string) (image.Rectangle, image.Rectangle) {
	pointerScreen := h.pointerScreen(h.ctx)

	followsWindow := scope == domain.CaptureScopeWindow ||
		scope == domain.CaptureScopeFocusedScreen
	if !followsWindow || h.system == nil {
		return pointerScreen, pointerScreen
	}

	area, err := services.FocusedWindow(h.ctx, h.system, pointerScreen)
	if area.Screen.Empty() {
		h.warnWindowUnreported(mode, err)

		return pointerScreen, pointerScreen
	}

	if scope == domain.CaptureScopeFocusedScreen {
		return area.Screen, area.Screen
	}

	if area.Window.Empty() {
		h.logger.Warn("The focused window's position is not reported; using its whole display",
			zap.String("mode", mode))

		return area.Screen, area.Screen
	}

	return area.Screen, area.Window.Intersect(area.Screen)
}

// warnWindowUnreported says that a session opened on the pointer's display
// because no focused window was reported. With several displays it also
// notifies, once per reason, since the user may be looking at another one. err
// is nil when nothing has focus.
func (h *handlerState) warnWindowUnreported(mode string, err error) {
	h.logger.Warn("No focused window reported; using the pointer's display",
		zap.String("mode", mode), zap.Error(err))

	if !h.severalDisplays(h.ctx) {
		return
	}

	reason := "No focused window was reported"

	switch {
	case derrors.IsNotSupported(err):
		reason = "This desktop does not report the focused window"
	case err != nil:
		reason = "The focused window could not be read"
	}

	if h.windowNotice == reason {
		return
	}

	h.windowNotice = reason
	h.notifyUser("neru", reason+", so Neru opened on the display under the pointer.")
}

// severalDisplays reports whether there is more than one display to open on.
func (h *handlerState) severalDisplays(ctx context.Context) bool {
	screens, err := h.system.Screens(ctx)

	return err == nil && len(distinctScreens(screens)) > 1
}
