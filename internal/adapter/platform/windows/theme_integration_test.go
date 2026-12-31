//go:build integration && windows

package windows

import (
	"context"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"
)

// Changes the app theme and puts it back, so it needs NERU_DESKTOP_TESTS.
func TestWatchAppsTheme_Change(t *testing.T) {
	if os.Getenv("NERU_DESKTOP_TESTS") == "" {
		t.Skip("changes the Windows theme, set NERU_DESKTOP_TESTS to run it")
	}

	key, err := registry.OpenKey(
		registry.CURRENT_USER, personalizeKey, registry.QUERY_VALUE|registry.SET_VALUE,
	)
	if err != nil {
		t.Fatalf("opening the theme key: %v", err)
	}

	defer func() { _ = key.Close() }()

	setDark := func(dark bool) {
		t.Helper()

		light := uint32(1)
		if dark {
			light = 0
		}

		setErr := key.SetDWordValue("AppsUseLightTheme", light)
		if setErr != nil {
			t.Fatalf("setting the theme: %v", setErr)
		}
	}

	wasDark := AppsUseDarkTheme()

	defer setDark(wasDark)

	changes := make(chan bool, 4)
	done := make(chan error, 1)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	go func() { done <- WatchAppsTheme(ctx, func(dark bool) { changes <- dark }) }()

	// Give the watch time to start, since it reports only later changes.
	time.Sleep(200 * time.Millisecond)

	for _, dark := range []bool{!wasDark, wasDark} {
		setDark(dark)

		select {
		case got := <-changes:
			if got != dark {
				t.Fatalf("reported dark = %v, want %v", got, dark)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("no report after the theme changed to dark = %v", dark)
		}
	}

	cancel()

	select {
	case err = <-done:
		if err != nil {
			t.Fatalf("WatchAppsTheme: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("WatchAppsTheme kept running after its context ended")
	}
}
