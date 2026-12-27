//go:build integration && linux && cgo

package linux

import (
	"image"
	"os"
	"os/exec"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform"
	platformlinux "github.com/y3owk1n/neru/v2/internal/adapter/platform/linux"
)

// The compositor activates no window while the overlay holds the keyboard. The
// focused app must stay known, or a hint rescan reads the wrong window.
func TestLinuxOverlayManager_KeepsFocusedApp(t *testing.T) {
	if os.Getenv("NERU_DESKTOP_TESTS") == "" {
		t.Skip("skipping desktop-driving test; run `just test-desktop` to include it")
	}

	if backend := platform.DetectLinuxBackend(); backend != platform.BackendWaylandWlroots {
		t.Skipf("skipping: needs a wlroots compositor, have %s", backend)
	}

	foot, err := exec.LookPath("foot")
	if err != nil {
		t.Skip("skipping: foot is not installed")
	}

	const appID, title = "neru-focus-test", "Neru focus test"

	// Read once first, so the client is connected before the window opens.
	platformlinux.WaylandFocusedAppID()

	window := exec.CommandContext(
		t.Context(), foot, "--app-id="+appID, "--title="+title, "sleep", "30")

	err = window.Start()
	if err != nil {
		t.Fatalf("start foot: %v", err)
	}

	focused := func() bool {
		gotID, gotTitle, ok := platformlinux.WaylandFocusedAppIdentity()

		return ok && gotID == appID && gotTitle == title
	}

	if !eventually(focused) {
		t.Fatal("the test window never got focus")
	}

	mgr := NewOverlayManager(zap.NewNop())
	t.Cleanup(mgr.Destroy)

	mgr.SetKeyboardCaptureEnabled(true)
	paintRect(t, mgr, image.Rect(10, 10, 60, 60))

	if !focused() {
		t.Error("the focused app was lost while the overlay held the keyboard")
	}

	mgr.SetKeyboardCaptureEnabled(false)

	if !focused() {
		t.Error("the focused app was lost when the overlay released the keyboard")
	}

	mgr.SetKeyboardCaptureEnabled(true)

	err = window.Process.Kill()
	if err != nil {
		t.Fatalf("close the test window: %v", err)
	}

	_ = window.Wait()

	if !eventually(func() bool { return !focused() }) {
		t.Error("a closed window stayed the focused app")
	}

	mgr.SetKeyboardCaptureEnabled(false)
}

// eventually polls check for up to 3 seconds.
func eventually(check func() bool) bool {
	for range 60 {
		if check() {
			return true
		}

		time.Sleep(50 * time.Millisecond)
	}

	return check()
}
