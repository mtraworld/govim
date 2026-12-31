//go:build windows

package app

import (
	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/windows"
)

// setupThemeObserver follows the Windows app theme until the app context ends.
func (a *App) setupThemeObserver() {
	wasDark := windows.AppsUseDarkTheme()

	go func() {
		err := windows.WatchAppsTheme(a.ctx, wasDark, a.HandleThemeChange)
		if err != nil {
			a.logger.Warn("Theme changes need a restart to show", zap.Error(err))
		}
	}()
}

// No teardown closure on Windows. Cleanup cancels a.ctx before
// stopThemeObserver.
