//go:build integration && windows

package windows

import (
	"os"
	"testing"
	"time"
)

// Presses real keys, so it needs NERU_DESKTOP_TESTS.
func TestHotkeyRegistry_RealPress(t *testing.T) {
	if os.Getenv("NERU_DESKTOP_TESTS") == "" {
		t.Skip("drives the keyboard, set NERU_DESKTOP_TESTS to run it")
	}

	const (
		vkF20 = 0x83
		vkF21 = 0x84
	)

	registry, err := GlobalHotkeyRegistry()
	if err != nil {
		t.Fatalf("GlobalHotkeyRegistry: %v", err)
	}

	events := make(chan string, 8)

	expect := func(want string) {
		t.Helper()

		select {
		case got := <-events:
			if got != want {
				t.Fatalf("hotkey reported %q, want %q", got, want)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("hotkey never reported %q", want)
		}
	}

	first, err := registry.RegisterWithRelease(
		"F20",
		func() { events <- "press" },
		func() { events <- "release" },
	)
	if err != nil {
		t.Fatalf("RegisterWithRelease: %v", err)
	}

	t.Cleanup(func() {
		sendPhysicalKey(t, vkF20, true)
		registry.Unregister(first)
	})

	sendPhysicalKey(t, vkF20, false)
	expect("press")
	sendPhysicalKey(t, vkF20, true)
	expect("release")

	registry.Unregister(first)

	second, err := registry.Register("F21", func() { events <- "second" })
	if err != nil {
		t.Fatalf("Register after an Unregister: %v", err)
	}

	defer registry.Unregister(second)

	// F20 is gone, so only F21 reports.
	for _, key := range []uint16{vkF20, vkF21} {
		sendPhysicalKey(t, key, false)
		sendPhysicalKey(t, key, true)
	}

	expect("second")

	select {
	case got := <-events:
		t.Fatalf("a hotkey reported %q once more", got)
	case <-time.After(100 * time.Millisecond):
	}
}
