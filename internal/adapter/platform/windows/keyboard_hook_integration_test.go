//go:build integration && windows

package windows

import (
	"os"
	"runtime"
	"sync/atomic"
	"testing"
)

// A remapper that already runs when a mode opens still gets each key first, and
// the mode sees only what it sends instead.
func TestKeyboardHook_RemapperFirst(t *testing.T) {
	if os.Getenv("NERU_DESKTOP_TESTS") == "" {
		t.Skip("skipping desktop-driving test; run `just test-desktop` to include it")
	}

	// The remapper's hook runs on this thread, while countPresses pumps it.
	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	remapper, _, err := procSetWindowsHookExW.Call(whKeyboardLL, remapperHook(), moduleHandle(), 0)
	if remapper == 0 {
		t.Fatalf("SetWindowsHookExW: %v", err)
	}

	defer func() { discardCall(procUnhookWindowsHookEx.Call(remapper)) }()

	var presses atomic.Int32

	hook, err := StartKeyboardHook(func(_, _ string, isUp bool) bool {
		if !isUp {
			presses.Add(1)
		}

		return true
	})
	if err != nil {
		t.Fatalf("StartKeyboardHook: %v", err)
	}

	defer hook.Stop()

	remapperHeld.Store(false)
	sendPhysicalKey(t, vkSpace, false)
	countPresses(0, vkSpace)

	if got := presses.Load(); got != 0 {
		t.Errorf("the mode got %d presses of a key the remapper holds back, want 0", got)
	}

	sendPhysicalKey(t, vkSpace, true)
	countPresses(0, vkSpace)

	if got := presses.Load(); got != 1 {
		t.Errorf("the mode got %d presses, want only the remapper's own", got)
	}
}
