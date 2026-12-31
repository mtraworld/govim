//go:build integration && linux && cgo

package linux

import (
	"os"
	"slices"
	"testing"
	"time"

	"go.uber.org/zap"
)

// A remapper opens a keyboard Neru holds and then grabs it. Reads only its own
// uinput keyboard, so it's safe on a desktop.
func TestWaylandEvdevCapture_YieldsOnOpen(t *testing.T) {
	tests := []struct {
		name    string
		watched bool
		keyDown bool
		session bool
	}{
		{name: "idle", watched: true},
		{name: "a key is down", keyDown: true},
		{name: "a mode is open", session: true},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			keyboard, node, capture := captureTestKeyboard(t)

			if testCase.watched {
				capture.startHotplugWatcher()
			}

			if testCase.keyDown {
				keyboard.key(evdevKeyLeftMeta, evdevValuePress)
				waitForKey(t, capture, evdevKeyLeftMeta, false)
			}

			if testCase.session {
				err := capture.beginSession()
				if err != nil {
					t.Fatalf("beginSession: %v", err)
				}
			}

			remapper, err := os.Open(node.file.Name())
			if err != nil {
				t.Fatalf("opening the test keyboard: %v", err)
			}

			defer func() { _ = remapper.Close() }()

			if !testCase.watched {
				capture.handleOpen(node.file.Name())
			}

			if testCase.session {
				if grabsWithin(remapper, 200*time.Millisecond) {
					t.Fatal("the keyboard was let go during a mode")
				}

				capture.endSession()
			}

			if !grabsWithin(remapper, time.Second) {
				t.Fatal("the keyboard was still held a second after a remapper opened it")
			}

			if capture.beginSession() == nil {
				t.Error("a mode could capture keys while the keyboard is left to a remapper")
			}

			// Without the remapper's grab Neru hears the keys, but doesn't hold them.
			err = grabFile(remapper, false)
			if err != nil {
				t.Fatalf("releasing the test keyboard: %v", err)
			}

			keyboard.key(evdevKeyF15, evdevValuePress)
			waitForKey(t, capture, evdevKeyF15, true)
		})
	}
}

// A held modifier goes down on the keyboard only once the proxy let go of it.
func TestWaylandEvdevCapture_LetGoOrder(t *testing.T) {
	keyboard, node, capture := captureTestKeyboard(t)

	keyboard.key(evdevKeyLeftShift, evdevValuePress)
	waitForKey(t, capture, evdevKeyLeftShift, false)

	reader, err := os.Open(node.file.Name())
	if err != nil {
		t.Fatalf("opening the test keyboard: %v", err)
	}

	compositor := &waylandEvdevCapture{
		events: make(chan waylandEvdevEvent, waylandEvdevEventBufferSize),
		stopCh: make(chan struct{}),
	}
	compositor.startReader(reader, newTrackedDevice(false, false))
	capture.handleOpen(node.file.Name())

	var letGo *keyboardLetGo

	for timeout := time.After(time.Second); letGo == nil; {
		select {
		case event := <-capture.events:
			letGo = event.letGo
		case <-timeout:
			t.Fatal("the keyboard was not let go")
		}
	}

	if !slices.Equal(letGo.keys, []uint16{evdevKeyLeftShift}) {
		t.Fatalf("keys down = %v, want only Shift", letGo.keys)
	}

	select {
	case event := <-compositor.events:
		t.Fatalf("key %d came from the keyboard while the proxy still held it", event.code)
	case <-time.After(50 * time.Millisecond):
	}

	close(letGo.released)
	waitForPress(t, compositor, evdevKeyLeftShift)
}

func waitForPress(t *testing.T, capture *waylandEvdevCapture, code uint16) {
	t.Helper()

	timeout := time.After(time.Second)

	for {
		select {
		case event := <-capture.events:
			if event.code == code && event.value == evdevValuePress {
				return
			}
		case <-timeout:
			t.Fatalf("key %d never went down", code)
		}
	}
}

// Another reader of the keyboard, like the compositor, has to see the release of
// a key that is down when Neru takes the keyboard.
func TestTakeKeyboard_KeyDown(t *testing.T) {
	keyboard, node := newTestKeyboard(t)

	reader, err := os.Open(node.file.Name())
	if err != nil {
		t.Fatalf("opening the test keyboard: %v", err)
	}

	compositor := &waylandEvdevCapture{
		events: make(chan waylandEvdevEvent, waylandEvdevEventBufferSize),
		stopCh: make(chan struct{}),
	}
	compositor.startReader(reader, newTrackedDevice(false, false))

	keyboard.key(evdevKeyLeftMeta, evdevValuePress)
	waitForKey(t, compositor, evdevKeyLeftMeta, false)

	writable, err := os.OpenFile(node.file.Name(), os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("opening the test keyboard to write: %v", err)
	}

	defer func() { _ = writable.Close() }()

	err = takeTestKeyboard(writable)
	if err != nil {
		t.Fatalf("takeKeyboard: %v", err)
	}

	timeout := time.After(time.Second)

	for {
		select {
		case event := <-compositor.events:
			if event.eventType == evdevEventKey && event.value == evdevValueRelease {
				return
			}
		case <-timeout:
			t.Fatal("the other reader never saw the held key's release")
		}
	}
}

// captureTestKeyboard makes a uinput keyboard that a capture holds as if it were
// physical. It doesn't watch for opens, since the desktop may open the keyboard
// at any moment.
func captureTestKeyboard(t *testing.T) (*testProxyKeyboard, *proxyNode, *waylandEvdevCapture) {
	t.Helper()

	keyboard, node := newTestKeyboard(t)

	// Writable, like the capture opens it.
	file, err := os.OpenFile(node.file.Name(), os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("opening the test keyboard to write: %v", err)
	}

	err = grabFile(file, true)
	if err != nil {
		t.Fatalf("grabbing the test keyboard: %v", err)
	}

	capture := &waylandEvdevCapture{
		logger:    zap.NewNop(),
		grab:      true,
		events:    make(chan waylandEvdevEvent, waylandEvdevEventBufferSize),
		stopCh:    make(chan struct{}),
		inotifyFd: -1,
		files:     []*os.File{file},
		devices:   map[*os.File]*trackedDevice{file: newTrackedDevice(false, false)},
		yielded:   make(map[string]int),
		ownOpens:  make(map[string]struct{}),
	}

	capture.startReader(file, capture.devices[file])

	t.Cleanup(func() {
		// The reader is blocked in a read, which the removal ends.
		keyboard.destroy()
		capture.Close()
	})

	return keyboard, node, capture
}

func newTestKeyboard(t *testing.T) (*testProxyKeyboard, *proxyNode) {
	t.Helper()

	keyboard, err := createTestProxyKeyboard()
	if err != nil {
		t.Skipf("/dev/uinput is not writable here, so no keyboard can be created: %v", err)
	}

	t.Cleanup(keyboard.destroy)

	var node *proxyNode

	deadline := time.Now().Add(proxyNodeAppearance)
	for node == nil && time.Now().Before(deadline) {
		node = keyboard.node()
		if node == nil {
			time.Sleep(10 * time.Millisecond)
		}
	}

	if node == nil {
		t.Fatal("the keyboard's event node did not appear")
	}

	return keyboard, node
}

func grabsWithin(file *os.File, limit time.Duration) bool {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if grabFile(file, true) == nil {
			return true
		}

		time.Sleep(time.Millisecond)
	}

	return false
}

func waitForKey(t *testing.T, capture *waylandEvdevCapture, code uint16, shared bool) {
	t.Helper()

	timeout := time.After(time.Second)

	for {
		select {
		case event := <-capture.events:
			if event.eventType != evdevEventKey || event.code != code {
				continue
			}

			if event.shared != shared {
				t.Fatalf("key %d read with shared = %v, want %v", code, event.shared, shared)
			}

			return
		case <-timeout:
			t.Fatalf("key %d never arrived", code)
		}
	}
}
