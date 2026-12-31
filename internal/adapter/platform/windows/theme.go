//go:build windows

package windows

import (
	"context"
	"fmt"
	"runtime"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Reads the Windows app theme. system.go delegates dark mode here.

const personalizeKey = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`

// AppsUseDarkTheme reports whether Windows app dark mode is active.
func AppsUseDarkTheme() bool {
	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		personalizeKey,
		registry.QUERY_VALUE,
	)
	if err != nil {
		return false
	}

	defer func() { _ = key.Close() }()

	value, _, err := key.GetIntegerValue("AppsUseLightTheme")
	if err != nil {
		return false
	}

	return value == 0
}

// WatchAppsTheme calls callback when AppsUseDarkTheme changes, until ctx ends.
// It blocks, and returns an error if Windows refuses the registry watch.
func WatchAppsTheme(ctx context.Context, callback func(isDark bool)) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, personalizeKey, registry.NOTIFY)
	if err != nil {
		return fmt.Errorf("opening the theme registry key: %w", err)
	}

	defer func() { _ = key.Close() }()

	changed, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		return fmt.Errorf("CreateEvent: %w", err)
	}

	defer func() { _ = windows.CloseHandle(changed) }()

	woken := make(chan struct{})
	stopWake := context.AfterFunc(ctx, func() {
		defer close(woken)

		_ = windows.SetEvent(changed)
	})

	defer func() {
		// Keep the event open until SetEvent is done with it.
		if !stopWake() {
			<-woken
		}
	}()

	// Windows drops the notification when the thread that asked for it ends.
	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	wasDark := AppsUseDarkTheme()

	for ctx.Err() == nil {
		err = windows.RegNotifyChangeKeyValue(
			windows.Handle(key), false, windows.REG_NOTIFY_CHANGE_LAST_SET, changed, true,
		)
		if err != nil {
			return fmt.Errorf("RegNotifyChangeKeyValue: %w", err)
		}

		// Read after asking, so no change falls in between.
		if isDark := AppsUseDarkTheme(); isDark != wasDark {
			wasDark = isDark
			callback(isDark)
		}

		_, err = windows.WaitForSingleObject(changed, windows.INFINITE)
		if err != nil {
			return fmt.Errorf("WaitForSingleObject: %w", err)
		}
	}

	return nil
}
