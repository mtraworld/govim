//go:build integration && windows

package windows

import (
	"errors"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Real Win32 test for FeedKey. A key sent through SendInput must arrive as
// WM_KEYDOWN / WM_KEYUP in a foreground window this process owns.

const (
	keyFeedTestClass = "NeruKeyFeedTest"
	homeKeyName      = "Home"
	// keyFeedArrival bounds how long an injected key may take to arrive.
	// Real arrival takes milliseconds. The margin is for a loaded runner.
	keyFeedArrival = 2 * time.Second
	// extendedKeyBit is bit 24 of a WM_KEYDOWN lParam, which says the scan code
	// had the 0xE0 prefix.
	extendedKeyBit = 1 << 24
)

var procSetFocus = user32.NewProc("SetFocus")

func TestFeedKey_ArrivesInOwnedWindow(t *testing.T) {
	// Window, injection and pump share one thread. Messages go to the creating
	// thread's queue, and t.Run would switch goroutines.
	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	hwnd := newForegroundTestWindow(t)

	tests := []struct {
		key        string
		virtualKey uintptr
		extended   bool
	}{
		{key: "a", virtualKey: 'A', extended: false},
		{key: homeKeyName, virtualKey: vkHome, extended: true},
	}

	for _, test := range tests {
		err := FeedKey(test.key)
		if err != nil {
			t.Fatalf("FeedKey(%q): %v", test.key, err)
		}

		down := awaitKeyMessages(t, hwnd, test.key, test.virtualKey, nil)

		extended := down&extendedKeyBit != 0
		if extended != test.extended {
			t.Fatalf("FeedKey(%q): extended flag = %v, want %v", test.key, extended, test.extended)
		}
	}
}

// A key fed while the user holds a modifier arrives with exactly the chord's
// modifiers, and the held key is still down after.
func TestFeedKey_HeldModifier(t *testing.T) {
	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	hwnd := newForegroundTestWindow(t)

	tests := []struct {
		name      string
		held      uint16
		key       string
		wantShift bool
		wantCtrl  bool
	}{
		{name: "held shift stays out of the key", held: vkLShift, key: "b"},
		{name: "held ctrl stays out of the key", held: vkLControl, key: "b"},
		{name: "held right ctrl stays out of the key", held: vkRControl, key: "b"},
		{
			name:      "held shift survives a shifted key",
			held:      vkLShift,
			key:       "Shift+b",
			wantShift: true,
		},
	}

	for _, test := range tests {
		err := pressAsKeyboard(test.held, false)
		if err != nil {
			t.Fatalf("%s: press held key: %v", test.name, err)
		}

		// A failed wait must not leave the key down for later tests.
		t.Cleanup(func() { _ = pressAsKeyboard(test.held, true) })

		err = FeedKey(test.key)
		if err != nil {
			t.Fatalf("%s: FeedKey(%q): %v", test.name, test.key, err)
		}

		var shift, ctrl bool

		awaitKeyMessages(t, hwnd, test.key, 'B', func() {
			shift, ctrl = keyStateDown(vkShift), keyStateDown(vkControl)
		})

		stillHeld := isVirtualKeyDown(uint32(test.held))

		_ = pressAsKeyboard(test.held, true)

		drainWindowMessages(hwnd)

		if keyStateDown(vkShift) || keyStateDown(vkControl) {
			t.Errorf("%s: a modifier stayed down after the held key came up", test.name)
		}

		if shift != test.wantShift || ctrl != test.wantCtrl {
			t.Errorf("%s: key arrived with shift %v ctrl %v, want %v %v",
				test.name, shift, ctrl, test.wantShift, test.wantCtrl)
		}

		if !stillHeld {
			t.Errorf("%s: held key came up after the feed", test.name)
		}
	}
}

const (
	// remapperTag marks the keys remapperHook sends.
	remapperTag = 0x54455354
	// remapperSettle is how long a fed key and its copies have to arrive.
	remapperSettle = 300 * time.Millisecond
)

var (
	// remapperHeld makes remapperHook drop the next Space and let its release
	// through, as TouchCursor does while the user holds Space.
	remapperHeld atomic.Bool
	// remapperSent counts the copies remapperHook sent.
	remapperSent atomic.Int32
)

// remapperHook holds Space back until it comes up and then sends its own, as
// TouchCursor does.
var remapperHook = sync.OnceValue(func() uintptr {
	return syscall.NewCallback(func(code int, wParam uintptr, lParam unsafe.Pointer) uintptr {
		kbd := (*kbdLLHookStruct)(lParam)
		isUp := kbd.flags&llkhfUp != 0

		if code < 0 || kbd.vkCode != vkSpace || kbd.dwExtraInfo == remapperTag ||
			(isUp && remapperHeld.CompareAndSwap(true, false)) {
			ret, _, _ := procCallNextHookEx.Call(0, uintptr(code), wParam, uintptr(lParam))

			return ret
		}

		if isUp {
			for _, copyUp := range []bool{false, true} {
				event := keyInput{inputType: inputKeyboard}
				event.ki.wVk = vkSpace
				event.ki.dwFlags = keyUpFlag(copyUp)
				event.ki.dwExtraInfo = remapperTag

				discardCall(procSendInput.Call(
					1, uintptr(unsafe.Pointer(&event)), unsafe.Sizeof(event)))
			}

			remapperSent.Add(1)
		}

		return 1
	})
})

// A fed key that a remapper takes reaches the app, whichever hook comes first.
// The mode must not read the remapper's copy as a new key press (#2312).
func TestFeedKey_Remapper(t *testing.T) {
	if os.Getenv("NERU_DESKTOP_TESTS") == "" {
		t.Skip("skipping desktop-driving test; run `just test-desktop` to include it")
	}

	runtime.LockOSThread()

	defer runtime.UnlockOSThread()

	hwnd := newForegroundTestWindow(t)

	tests := []struct {
		name          string
		remapperFirst bool
		held          bool
	}{
		{name: "neru first"},
		{name: "remapper first", remapperFirst: true},
		{name: "remapper first and holding a space", remapperFirst: true, held: true},
	}

	for _, test := range tests {
		feedThroughRemapper(t, hwnd, test.name, test.remapperFirst, test.held)
	}
}

func feedThroughRemapper(t *testing.T, hwnd uintptr, name string, remapperFirst, held bool) {
	t.Helper()

	var consumed atomic.Int32

	startNeru := func() *KeyboardHook {
		hook, err := StartKeyboardHook(func(_, _ string, isUp bool) bool {
			if !isUp {
				consumed.Add(1)
			}

			return !isUp
		})
		if err != nil {
			t.Fatalf("%s: StartKeyboardHook: %v", name, err)
		}

		return hook
	}

	// The hook installed last runs first.
	if remapperFirst {
		defer startNeru().Stop()
	}

	remapper, _, err := procSetWindowsHookExW.Call(whKeyboardLL, remapperHook(), moduleHandle(), 0)
	if remapper == 0 {
		t.Fatalf("%s: SetWindowsHookExW: %v", name, err)
	}

	defer func() { discardCall(procUnhookWindowsHookEx.Call(remapper)) }()

	if !remapperFirst {
		defer startNeru().Stop()
	}

	remapperSent.Store(0)
	remapperHeld.Store(held)

	err = FeedKey("Space")
	if err != nil {
		t.Fatalf("%s: FeedKey: %v", name, err)
	}

	if presses := countPresses(hwnd, vkSpace); presses != 1 {
		t.Errorf("%s: the app got %d presses, want 1", name, presses)
	}

	if sent := remapperSent.Load(); sent != 1 {
		t.Errorf("%s: the remapper sent %d copies, want 1", name, sent)
	}

	if got := consumed.Load(); got != 0 {
		t.Errorf("%s: the mode got %d fed keys", name, got)
	}
}

// countPresses pumps the window's queue for remapperSettle and counts the
// WM_KEYDOWN messages for virtualKey.
func countPresses(hwnd, virtualKey uintptr) int {
	presses := 0

	for deadline := time.Now().Add(remapperSettle); time.Now().Before(deadline); {
		var message msg

		ret, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&message)), hwnd, 0, 0, pmRemove)
		if ret == 0 {
			time.Sleep(5 * time.Millisecond)

			continue
		}

		if message.message == wmKeyDown && message.wParam == virtualKey {
			presses++
		}
	}

	return presses
}

// pressAsKeyboard presses or releases a key with the scan code and extended
// flag a physical keyboard sends.
func pressAsKeyboard(virtualKey uint16, isUp bool) error {
	scan, _, _ := procMapVirtualKeyW.Call(uintptr(virtualKey), mapvkVkToVsc)

	flags := keyUpFlag(isUp)
	if extendedVirtualKeys[virtualKey] {
		flags |= keyeventfExtendedKey
	}

	return sendKeyEvent(virtualKey, uint16(scan), flags)
}

// keyStateDown reports a key's state as of the message being handled.
func keyStateDown(vk uint16) bool {
	ret, _, _ := procGetKeyState.Call(uintptr(vk))

	return ret&0x8000 != 0
}

// newForegroundTestWindow creates a top-level window and brings it to the
// foreground, skipping when the session refuses (a non-interactive station).
func newForegroundTestWindow(t *testing.T) uintptr {
	t.Helper()

	className, err := windows.UTF16PtrFromString(keyFeedTestClass)
	if err != nil {
		t.Fatalf("UTF16PtrFromString: %v", err)
	}

	class := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   procDefWindowProcW.Addr(),
		hInstance:     windows.Handle(moduleHandle()),
		lpszClassName: className,
	}

	// An earlier test may have registered the class already.
	atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&class)))
	if atom == 0 && !errors.Is(err, windows.ERROR_CLASS_ALREADY_EXISTS) {
		t.Skipf("skipping: RegisterClassExW: %v", err)
	}

	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		0,
		wsOverlappedWindow|wsVisible,
		100, 100, 200, 200,
		0, 0, moduleHandle(), 0,
	)
	if hwnd == 0 {
		t.Skipf("skipping: CreateWindowExW: %v", err)
	}

	t.Cleanup(func() { discardCall(procDestroyWindow.Call(hwnd)) })

	discardCall(procSetForegroundWindow.Call(hwnd))
	discardCall(procSetFocus.Call(hwnd))
	drainWindowMessages(hwnd)

	if uintptr(windows.GetForegroundWindow()) != hwnd {
		t.Skip(
			"skipping: the session refused foreground activation, so no window can receive input",
		)
	}

	return hwnd
}

// awaitKeyMessages pumps the window's queue until WM_KEYUP for virtualKey
// arrives, returning the WM_KEYDOWN lParam, and fails at the deadline. onDown,
// when set, runs as the WM_KEYDOWN is handled.
func awaitKeyMessages(
	t *testing.T, hwnd uintptr, key string, virtualKey uintptr, onDown func(),
) uintptr {
	t.Helper()

	deadline := time.Now().Add(keyFeedArrival)

	var (
		downParam uintptr
		sawDown   bool
	)

	for time.Now().Before(deadline) {
		var message msg

		ret, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&message)), hwnd, 0, 0, pmRemove)
		if ret == 0 {
			time.Sleep(5 * time.Millisecond)

			continue
		}

		switch {
		case message.message == wmKeyDown && message.wParam == virtualKey:
			downParam = message.lParam
			sawDown = true

			if onDown != nil {
				onDown()
			}
		case message.message == wmKeyUp && message.wParam == virtualKey:
			if !sawDown {
				t.Fatal("WM_KEYUP arrived before WM_KEYDOWN")
			}

			return downParam
		}

		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&message)))
	}

	t.Fatalf(
		"FeedKey(%q): no WM_KEYUP for virtual key %#x within %v (WM_KEYDOWN seen: %v)",
		key,
		virtualKey,
		keyFeedArrival,
		sawDown,
	)

	return 0
}

func drainWindowMessages(hwnd uintptr) {
	for range maxMessagesPerPump {
		var message msg

		ret, _, _ := procPeekMessageW.Call(uintptr(unsafe.Pointer(&message)), hwnd, 0, 0, pmRemove)
		if ret == 0 {
			return
		}

		_, _, _ = procDispatchMessageW.Call(uintptr(unsafe.Pointer(&message)))
	}
}
