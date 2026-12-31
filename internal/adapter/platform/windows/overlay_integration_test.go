//go:build integration && windows

package windows_test

import (
	"context"
	"image"
	"slices"
	"strings"
	"sync"
	"testing"

	winplatform "github.com/y3owk1n/neru/v2/internal/adapter/platform/windows"
	"github.com/y3owk1n/neru/v2/internal/ports"
)

// Real Win32 overlay integration tests. Not run in default CI, run them in a
// Windows desktop session with:
// go test -tags=integration ./internal/adapter/platform/windows/...
func skipIfOverlayUnavailable(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		return
	}

	msg := err.Error()
	if strings.Contains(msg, "interactive") ||
		strings.Contains(msg, "CreateWindowExW") ||
		strings.Contains(msg, "RegisterClassExW") {
		t.Skipf("skipping: overlay requires interactive desktop (%v)", err)
	}
}

func TestOverlayWindowLifecycle(t *testing.T) {
	t.Parallel()

	overlay, err := winplatform.NewOverlayWindow()
	skipIfOverlayUnavailable(t, err)

	if err != nil {
		t.Fatalf("NewOverlayWindow: %v", err)
	}

	defer overlay.Destroy()

	if !overlay.Healthy() {
		t.Fatal("overlay is not healthy after creation")
	}

	bounds := overlay.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		t.Fatalf("overlay bounds = %v", bounds)
	}

	overlay.Clear()
	overlay.FillRect(bounds, 0x8000FF00)
	overlay.DrawTextCentered("FF", bounds, "Segoe UI", 48, 0xFFFFFFFF, true)

	err = overlay.Flush()
	if err != nil {
		t.Fatalf("Flush: %v", err)
	}

	overlay.Show()
	overlay.Hide()

	err = overlay.ResizeToScreen(image.Rectangle{})
	if err != nil {
		t.Fatalf("ResizeToScreen: %v", err)
	}
}

// A chosen display beats the pointer's, and one that is gone gives the nearest.
func TestOverlayWindow_ResizeToScreen(t *testing.T) {
	overlay, err := winplatform.NewOverlayWindowAt(0, 0, 64, 64)
	skipIfOverlayUnavailable(t, err)

	if err != nil {
		t.Fatalf("NewOverlayWindowAt: %v", err)
	}

	defer overlay.Destroy()

	screens, err := winplatform.NewSystemAdapter().Screens(context.Background())
	if err != nil {
		t.Fatalf("Screens: %v", err)
	}

	for _, screen := range screens {
		err = overlay.ResizeToScreen(screen.Bounds)
		if err != nil {
			t.Fatalf("ResizeToScreen(%v): %v", screen.Bounds, err)
		}

		if got := overlay.Bounds(); got != screen.Bounds {
			t.Errorf("bounds = %v, want the chosen display %v", got, screen.Bounds)
		}
	}

	err = overlay.ResizeToScreen(image.Rect(90000, 0, 91920, 1080))
	if err != nil {
		t.Fatalf("ResizeToScreen of a display that is gone: %v", err)
	}

	onScreen := slices.ContainsFunc(screens, func(screen ports.Screen) bool {
		return screen.Bounds == overlay.Bounds()
	})
	if !onScreen {
		t.Errorf("bounds = %v, want one of the connected displays", overlay.Bounds())
	}
}

// TestOverlayWindow_ShowRecreateRace only fails
// under -race.
func TestOverlayWindow_ShowRecreateRace(t *testing.T) {
	t.Parallel()

	overlay, err := winplatform.NewOverlayWindowAt(0, 0, 64, 64)
	skipIfOverlayUnavailable(t, err)

	if err != nil {
		t.Fatalf("NewOverlayWindowAt: %v", err)
	}

	defer overlay.Destroy()

	const iterations = 200

	var waitGroup sync.WaitGroup

	waitGroup.Go(func() {
		for range iterations {
			overlay.Destroy()
			overlay.Show()
		}
	})

	waitGroup.Go(func() {
		for i := range iterations {
			size := 32 + i%32
			_ = overlay.ResizeTo(i%16, i%16, size, size)
			_ = overlay.Bounds()
			overlay.FillRect(image.Rect(0, 0, size, size), 0x8000FF00)
		}
	})

	waitGroup.Wait()
}
