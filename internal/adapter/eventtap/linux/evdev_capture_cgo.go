// Device layer of the evdev proxy. Finds keyboards in /dev/input, grabs them
// and reads them onto one channel for the run loop.

//go:build linux && cgo

package linux

/*
#include "../../platform/linux/evdev.h"
#include "../../platform/linux/wayland_keymap.h"
*/
import "C"

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"go.uber.org/zap"
	"golang.org/x/sys/unix"
)

type waylandEvdevCapture struct {
	files  []*os.File
	events chan waylandEvdevEvent
	logger *zap.Logger

	// grab is whether devices are opened with EVIOCGRAB. False when there is no
	// uinput device to re-emit through.
	grab bool

	closeOnce sync.Once
	stopCh    chan struct{}
	done      sync.WaitGroup

	deviceMu      sync.Mutex
	inotifyFd     int
	hotplugStopCh chan struct{}
	hotplugOnce   sync.Once
	hotplugWg     sync.WaitGroup

	// xkbState is a C xkb_state from the compositor's keymap, for key names
	// that respect XKB options. It may have no keymap yet, and lookups then
	// fall back to the evdev tables.
	xkbState unsafe.Pointer // *C.neru_xkb_state

	// appliedLayout is the requestedKeyboardLayout last applied to xkbState.
	// Compared by pointer.
	appliedLayout *string

	// devices holds per file state. Access it and files under deviceMu.
	devices map[*os.File]*trackedDevice

	// sessionActive is whether a mode session captures keys. yielded counts the
	// yields running per path, and sessions are refused while it has any. Both
	// are accessed under deviceMu, so letGoLocked and beginSession can't
	// interleave.
	sessionActive bool
	yielded       map[string]int

	// ownOpens lists paths this capture opened, whose IN_OPEN is still to come.
	// Accessed under deviceMu.
	ownOpens map[string]struct{}

	// sessionLost tells the run goroutine to end any session, since a new
	// keyboard was yielded and its keys go to the compositor.
	sessionLost chan struct{}

	// pointer is the uinput mouse that re-emits a grabbed keyboard's motion
	// and buttons, nil until needed. Created under deviceMu, read without it
	// by the run goroutine.
	pointer atomic.Pointer[pointerProxy]
}

// pointerProxy is the pointer half of the proxy, by its uinput fd.
type pointerProxy struct {
	fd C.int
}

type trackedDevice struct {
	// virtual is whether the device is another process's uinput keyboard, such
	// as a remapper's output. yieldPhysicalKeyboards skips these.
	virtual bool

	// yielding is set once the device is to be yielded. During a session it stays
	// held until endSession. takeBack opens it anew.
	yielding bool

	// free is whether Neru reads the device without holding it.
	free bool

	// shared is whether the reader is past the point where the device became free.
	// The compositor gets those keys too, so they only match hotkeys and are not
	// re-emitted.
	shared atomic.Bool

	// lastHeld gets the keys that were down when the device became free. It closes
	// if the reader ended before that.
	lastHeld chan []uint16

	// down is how many keys the reader has down, and idle signals when it falls to
	// none.
	down atomic.Int32
	idle chan struct{}

	// appeared is when a keyboard plugged in while running was adopted, zero for
	// the others. The compositor opens a new keyboard too, so handleOpen ignores
	// that.
	appeared time.Time
}

// newWaylandEvdevCapture opens every keyboard under /dev/input, grabbing each
// once no key on it is down if grab is set. Devices a remapper (kanata, keyd)
// holds are skipped and its output is grabbed.
func newWaylandEvdevCapture(logger *zap.Logger, grab bool) (*waylandEvdevCapture, error) {
	paths, err := filepath.Glob("/dev/input/event*")
	if err != nil {
		return nil, err
	}

	capture := &waylandEvdevCapture{
		files:       make([]*os.File, 0, len(paths)),
		devices:     make(map[*os.File]*trackedDevice),
		yielded:     make(map[string]int),
		ownOpens:    make(map[string]struct{}),
		sessionLost: make(chan struct{}, 1),
		events:      make(chan waylandEvdevEvent, waylandEvdevEventBufferSize),
		logger:      logger,
		grab:        grab,
		stopCh:      make(chan struct{}),
		inotifyFd:   -1,
	}

	for _, path := range paths {
		capture.addDeviceLocked(path, false)
	}

	if len(capture.files) == 0 {
		logger.Warn(
			"No keyboard /dev/input/event* devices could be opened initially; "+
				"hotplug watcher will monitor for newly connected keyboard devices",
			zap.Int("total_event_devices", len(paths)),
		)
	} else {
		logger.Debug(
			"Evdev capture created",
			zap.Int("keyboard_devices", len(capture.files)),
			zap.Int("total_event_devices", len(paths)),
			zap.Bool("grabbed", grab),
		)
	}

	return capture, nil
}

func (capture *waylandEvdevCapture) Close() {
	if capture == nil {
		return
	}

	capture.closeOnce.Do(func() {
		close(capture.stopCh)

		capture.stopHotplugWatcher()

		capture.deviceMu.Lock()
		for _, file := range capture.files {
			if capture.grab {
				C.neru_evdev_grab(C.int(file.Fd()), 0)
			}

			_ = file.Close()
		}

		capture.files = nil

		if pointer := capture.pointer.Swap(nil); pointer != nil {
			C.neru_uinput_destroy(pointer.fd)
		}

		capture.deviceMu.Unlock()

		// Wait for every reader so none sends on events after it closes.
		capture.done.Wait()

		close(capture.events)

		if capture.xkbState != nil {
			C.neru_xkb_state_destroy((*C.neru_xkb_state)(capture.xkbState))
			capture.xkbState = nil
		}

		if capture.logger != nil {
			capture.logger.Debug("Evdev capture closed")
		}
	})
}

// addDeviceLocked opens path and keeps it if it is a keyboard to read that no
// other process holds, else it returns nil. With share set it is only read, not
// grabbed. Caller holds deviceMu, or is the constructor.
func (capture *waylandEvdevCapture) addDeviceLocked(path string, share bool) *os.File {
	if capture.trackedLocked(path) != nil {
		return nil
	}

	// Read write so LED changes can be written back. Fall back to read only.
	file, openErr := capture.openLocked(path, os.O_RDWR)
	if openErr != nil {
		file, openErr = capture.openLocked(path, os.O_RDONLY)
	}

	if openErr != nil {
		return nil
	}

	descriptor := C.int(file.Fd())

	if reason := skipReason(descriptor); reason != "" {
		_ = file.Close()

		if capture.logger != nil {
			capture.logger.Debug(
				"Input device is not a keyboard to capture",
				zap.String("device", path),
				zap.String("reason", reason),
			)
		}

		return nil
	}

	if capture.grab && !share {
		err := takeKeyboard(descriptor)

		switch {
		case errors.Is(err, errWaylandEvdevOwned):
			// Likely a remapper. Debug level, since its output device gets captured.
			if capture.logger != nil {
				capture.logger.Debug(
					"Keyboard device refused the grab; leaving it to its owner",
					zap.String("device", path),
				)
			}

			_ = file.Close()

			return nil
		case err != nil:
			if capture.logger != nil {
				capture.logger.Warn(
					"Keyboard has a key down that could not be released; trying again in a moment",
					zap.String("device", path),
					zap.Error(err),
				)
			}

			share = true
		}

		// Keep a keyboard with relative motion only if the pointer proxy exists.
		// Checked after the grab so a keyboard owned elsewhere creates no proxy.
		if !share && C.neru_evdev_has_rel_axes(descriptor) != 0 &&
			!capture.ensurePointerProxyLocked(path) {
			C.neru_evdev_grab(descriptor, 0)
			_ = file.Close()

			return nil
		}
	}

	capture.files = append(capture.files, file)

	capture.devices[file] = newTrackedDevice(isVirtualInputNode(sysfsRoot, path), share)

	return file
}

func newTrackedDevice(virtual, free bool) *trackedDevice {
	device := &trackedDevice{
		virtual:  virtual,
		free:     free,
		lastHeld: make(chan []uint16, 1),
		idle:     make(chan struct{}, 1),
	}
	device.shared.Store(free)

	return device
}

// ensurePointerProxyLocked creates the pointer proxy if missing and reports
// whether one exists. Caller holds deviceMu.
func (capture *waylandEvdevCapture) ensurePointerProxyLocked(path string) bool {
	if capture.pointer.Load() != nil {
		return true
	}

	var pointerFd C.int = -1

	created, errno := C.neru_uinput_create_proxy_pointer(&pointerFd)
	if created == 0 {
		if capture.logger != nil {
			capture.logger.Warn(
				"Keyboard reports pointer motion and the pointer proxy could not be created; "+
					"leaving it to the compositor, so its keys are not captured",
				zap.String("device", path),
				zap.Error(errno),
			)
		}

		return false
	}

	capture.pointer.Store(&pointerProxy{fd: pointerFd})

	if capture.logger != nil {
		capture.logger.Info(
			"Evdev pointer proxy created for a keyboard that reports pointer motion",
		)
	}

	return true
}

// skipReason says why descriptor is not a keyboard to capture, or returns "".
// For the log, and never the device name. It also checks the device ID, so
// Neru's devices are skipped even without a name.
func skipReason(descriptor C.int) string {
	var deviceName [waylandEvdevDeviceNameSize]C.char
	if C.neru_evdev_get_name(descriptor, &deviceName[0], waylandEvdevDeviceNameSize) <= 0 {
		deviceName[0] = 0
	}

	name := C.GoString(&deviceName[0])

	switch {
	case C.neru_evdev_is_keyboard(descriptor) == 0:
		return "no keyboard keys"
	case touchSurface(descriptor):
		return "touch or tablet axes"
	case C.neru_evdev_is_neru_device(descriptor) != 0 || isNeruInjectionDevice(name):
		return "neru's own device"
	}

	return ""
}

// touchSurface reports whether fd has position axes. False if they can't be
// read.
func touchSurface(fd C.int) bool {
	var bits C.ulong

	if C.neru_evdev_get_abs_bits(fd, &bits, C.size_t(unsafe.Sizeof(bits))) != 0 {
		return false
	}

	return hasPointerAxes(uint64(bits))
}

// takeKeyboard grabs fd, and first releases any key that is down on it. Its real
// release would reach only Neru, and the compositor would keep the key down. A
// release written to the node reaches the compositor as if it came from the
// keyboard. A held modifier is then pressed again, for Neru to re-emit (ADR
// 0014).
//
// errWaylandEvdevOwned means another process holds it.
func takeKeyboard(descriptor C.int) error {
	var modifiers []uint16

	// A third round only if a key goes down between the write and the grab.
	for range waylandEvdevTakeAttempts {
		if C.neru_evdev_grab(descriptor, 1) != 0 {
			return errWaylandEvdevOwned
		}

		held, err := heldKeys(descriptor)
		if err == nil && len(held) == 0 {
			// Fails only if the keyboard is gone, which its reader finds.
			_ = writeKeys(descriptor, modifiers, evdevValuePress)

			return nil
		}

		C.neru_evdev_grab(descriptor, 0)

		if err != nil {
			return err
		}

		// Read again, since an ungrab takes the kernel around 10ms.
		held, err = heldKeys(descriptor)
		if err != nil {
			return err
		}

		err = writeKeys(descriptor, held, evdevValueRelease)
		if err != nil {
			return err
		}

		modifiers = slices.DeleteFunc(held, notModifier)
	}

	return errWaylandEvdevKeyDown
}

// repressModifiers presses the held modifiers again on a keyboard just let go,
// since the compositor saw their press on the proxy. The release first is for
// the kernel, which drops a press of a key that is down.
func repressModifiers(descriptor C.int) error {
	held, err := heldKeys(descriptor)
	if err != nil {
		return err
	}

	modifiers := slices.DeleteFunc(held, notModifier)

	err = writeKeys(descriptor, modifiers, evdevValueRelease)
	if err != nil {
		return err
	}

	return writeKeys(descriptor, modifiers, evdevValuePress)
}

func notModifier(code uint16) bool {
	switch code {
	case evdevKeyLeftCtrl, evdevKeyRightCtrl, evdevKeyLeftShift, evdevKeyRightShift,
		evdevKeyLeftAlt, evdevKeyRightAlt, evdevKeyLeftMeta, evdevKeyRightMeta:
		return false
	default:
		return true
	}
}

// writeKeys writes key events into an event node, as if the keyboard sent them.
func writeKeys(fd C.int, codes []uint16, value int32) error {
	for _, code := range codes {
		frame := keyFrame(code, value)

		written, err := C.neru_evdev_write_events(fd, &frame[0], C.int(len(frame)))
		if written < 0 {
			return err
		}
	}

	return nil
}

// heldKeys lists the keys down on fd. An error means the device is gone.
func heldKeys(fd C.int) ([]uint16, error) {
	var bits [evdevKeyCodeCount / evdevBitsPerWord]C.ulong

	result, err := C.neru_evdev_get_key_state(fd, &bits[0], C.size_t(unsafe.Sizeof(bits)))
	if result != 0 {
		return nil, err
	}

	var held []uint16

	for code := range uint16(evdevKeyCodeCount) {
		if bits[code/evdevBitsPerWord]&(1<<(code%evdevBitsPerWord)) != 0 {
			held = append(held, code)
		}
	}

	return held, nil
}

// startReaders starts a reader per keyboard and the hotplug watcher. If the scan
// found a remapper output, its remapper may still be starting, so the physical
// keyboards are yielded to it.
func (capture *waylandEvdevCapture) startReaders() {
	capture.deviceMu.Lock()

	virtual := false

	for _, file := range capture.files {
		capture.startReaderLocked(file, capture.devices[file])

		virtual = virtual || capture.devices[file].virtual
	}

	capture.deviceMu.Unlock()

	if virtual {
		capture.yieldPhysicalKeyboards()
	}

	capture.startHotplugWatcher()
}

// startReaderLocked reads file until it closes. A device that is only shared is
// taken after the grace. Caller holds deviceMu.
func (capture *waylandEvdevCapture) startReaderLocked(file *os.File, device *trackedDevice) {
	if device.free {
		device.yielding = true
		capture.startGraceLocked(file.Name())
	}

	capture.startReader(file, device)
}

func (capture *waylandEvdevCapture) startReader(file *os.File, device *trackedDevice) {
	capture.done.Add(1)
	go capture.readLoop(file, device)
}

// startGraceLocked notes that path is left free and takes it back after the
// grace. Caller holds deviceMu.
func (capture *waylandEvdevCapture) startGraceLocked(path string) {
	capture.yielded[path]++

	go capture.takeBack(path)
}

// readLoop sends every device event to the proxy, blocking, since a dropped
// event on a grabbed device is a lost key. It tracks held keys so releaseHeld
// can release them if the device vanishes, for example across suspend.
func (capture *waylandEvdevCapture) readLoop(file *os.File, device *trackedDevice) {
	defer capture.done.Done()

	descriptor := C.int(file.Fd())
	held := make(map[uint16]struct{})
	shared := false

	defer func() {
		if !shared {
			close(device.lastHeld)
		}
	}()

	for {
		var inputEvent C.struct_input_event

		readResult := C.neru_evdev_read_event(descriptor, &inputEvent)
		if readResult <= 0 {
			if capture.logger != nil {
				capture.logger.Debug(
					"Evdev reader exiting",
					zap.String("device", file.Name()),
					zap.Int("read_result", int(readResult)),
				)
			}

			// Disconnected. Untrack it so no LED write hits a stale fd.
			capture.deviceMu.Lock()
			_, tracked := capture.devices[file]
			capture.removeFileLocked(file)
			remapperRunning := capture.remapperRunningLocked()
			capture.deviceMu.Unlock()
			_ = file.Close()

			capture.releaseHeld(held, shared)

			// Skip the scan for a device takeBack let go of, and for a physical
			// keyboard while a remapper runs, since the scan could take a keyboard
			// it wants.
			if !tracked || (!device.virtual && remapperRunning) {
				return
			}

			select {
			case <-capture.stopCh:
				return
			default:
			}

			if device.virtual {
				go capture.awaitRemapper()
			} else {
				go capture.rescan()
			}

			return
		}

		// markFree wrote it.
		marker := inputEvent._type == C.EV_SYN && inputEvent.code == C.SYN_CONFIG

		if !shared && (marker || device.shared.Load()) {
			device.shared.Store(true)

			shared = true
			device.lastHeld <- slices.Sorted(maps.Keys(held))

			// A remapper may get their releases.
			clear(held)
			device.down.Store(0)
		}

		if marker {
			continue
		}

		event := waylandEvdevEvent{
			eventType: uint16(inputEvent._type),
			code:      uint16(inputEvent.code),
			value:     int32(inputEvent.value),
			shared:    shared,
		}

		if event.eventType == evdevEventKey {
			switch event.value {
			case evdevValuePress:
				held[event.code] = struct{}{}
			case evdevValueRelease:
				delete(held, event.code)
			}

			device.down.Store(int32(len(held)))

			if len(held) == 0 {
				select {
				case device.idle <- struct{}{}:
				default:
				}
			}
		}

		select {
		case capture.events <- event:
		case <-capture.stopCh:
			return
		}
	}
}

// releaseHeld sends a release for each key a vanished device had down, then a
// sync report.
func (capture *waylandEvdevCapture) releaseHeld(held map[uint16]struct{}, shared bool) {
	if len(held) == 0 {
		return
	}

	events := make([]waylandEvdevEvent, 0, len(held)+1)
	for _, code := range slices.Sorted(maps.Keys(held)) {
		events = append(
			events,
			waylandEvdevEvent{eventType: evdevEventKey, code: code, value: evdevValueRelease},
		)
	}

	events = append(events, waylandEvdevEvent{eventType: evdevEventSyn, code: evdevSynReport})

	for _, event := range events {
		event.shared = shared

		select {
		case capture.events <- event:
		case <-capture.stopCh:
			return
		}
	}
}

// trackedLocked returns the open file for path, nil if it isn't tracked. Caller
// holds deviceMu.
func (capture *waylandEvdevCapture) trackedLocked(path string) *os.File {
	for _, file := range capture.files {
		if file.Name() == path {
			return file
		}
	}

	return nil
}

// removeFileLocked untracks file. Caller holds deviceMu.
func (capture *waylandEvdevCapture) removeFileLocked(file *os.File) {
	delete(capture.devices, file)

	for i, f := range capture.files {
		if f == file {
			capture.files = append(capture.files[:i], capture.files[i+1:]...)

			return
		}
	}
}

// yieldPhysicalKeyboards lets go of every physical keyboard for a remapper
// whose output just appeared, and takes back any left unclaimed. Any uinput
// keyboard triggers this.
func (capture *waylandEvdevCapture) yieldPhysicalKeyboards() {
	capture.deviceMu.Lock()
	defer capture.deviceMu.Unlock()

	if !capture.grab {
		return
	}

	yielded := 0

	for _, file := range capture.files {
		switch device := capture.devices[file]; {
		case device.virtual:
		case device.free:
			// The new remapper gets the whole grace.
			capture.startGraceLocked(file.Name())
		case !device.yielding:
			capture.yieldLocked(file)

			yielded++
		}
	}

	if yielded > 0 && capture.logger != nil {
		capture.logger.Info(
			"Yielding physical keyboards to a remapper",
			zap.Int("keyboards", yielded),
		)
	}
}

// yieldLocked lets go of a keyboard, or marks it for endSession while a session
// needs its keys. Caller holds deviceMu.
func (capture *waylandEvdevCapture) yieldLocked(file *os.File) {
	capture.devices[file].yielding = true

	if !capture.sessionActive {
		capture.letGoLocked(file)
	}
}

// letGoLocked drops the grab on file for the grace. It is still read, so hotkeys
// work until a remapper grabs it. Caller holds deviceMu, which keeps
// beginSession out.
func (capture *waylandEvdevCapture) letGoLocked(file *os.File) {
	device := capture.devices[file]
	device.free = true
	capture.startGraceLocked(file.Name())

	// A copy, since the reader may close file meanwhile.
	descriptor, err := unix.FcntlInt(file.Fd(), unix.F_DUPFD_CLOEXEC, 0)
	if err != nil {
		device.shared.Store(true)
		C.neru_evdev_grab(C.int(file.Fd()), 0)

		return
	}

	// Each on its own goroutine. An ungrab takes the kernel around 10ms, and a
	// remapper grabs all its keyboards at once.
	go capture.release(C.int(descriptor), file.Name(), device)
}

// release ungrabs descriptor and closes it. A key may be down. The proxy then
// releases it early, and a modifier is pressed again on the keyboard, since the
// compositor saw its press on the proxy (ADR 0014).
func (capture *waylandEvdevCapture) release(descriptor C.int, path string, device *trackedDevice) {
	if !markFree(descriptor) {
		device.shared.Store(true)
	}

	C.neru_evdev_grab(descriptor, 0)

	_ = unix.Close(int(descriptor))

	// Before the modifiers go down again here. While two keyboards hold one,
	// wlroots drops it for the app as soon as either lets go.
	letGo := &keyboardLetGo{released: make(chan struct{})}

	select {
	case letGo.keys = <-device.lastHeld:
	case <-capture.stopCh:
		return
	}

	select {
	case capture.events <- waylandEvdevEvent{letGo: letGo}:
	case <-capture.stopCh:
		return
	}

	select {
	case <-letGo.released:
	case <-capture.stopCh:
		return
	}

	// On another descriptor, since reading the key state drops the unread keys of
	// the one it's read on.
	capture.deviceMu.Lock()
	node, err := capture.openLocked(path, os.O_RDWR)
	capture.deviceMu.Unlock()

	if err == nil {
		err = repressModifiers(C.int(node.Fd()))
		_ = node.Close()
	}

	if err != nil && capture.logger != nil {
		capture.logger.Debug(
			"Held modifiers were not carried over to a keyboard let go",
			zap.String("device", path),
			zap.Error(err),
		)
	}
}

// markFree queues a marker behind the keys only Neru got, for the reader to know
// where they end. No device sends SYN_CONFIG. It reports false when the node
// can't be written.
func markFree(descriptor C.int) bool {
	var marker [2]C.struct_input_event
	marker[0]._type = C.EV_SYN
	marker[0].code = C.SYN_CONFIG
	marker[1]._type = C.EV_SYN
	marker[1].code = C.SYN_REPORT

	written, _ := C.neru_evdev_write_events(descriptor, &marker[0], C.int(len(marker)))

	return written > 0
}

// remapperRunningLocked reports whether a remapper's output is captured. Any
// uinput keyboard counts. Caller holds deviceMu.
func (capture *waylandEvdevCapture) remapperRunningLocked() bool {
	for _, device := range capture.devices {
		if device.virtual {
			return true
		}
	}

	return false
}

// awaitRemapper leaves the physical keyboards free after a remapper's output goes
// away, since it may be restarting.
func (capture *waylandEvdevCapture) awaitRemapper() {
	capture.yieldPhysicalKeyboards()

	paths, err := filepath.Glob("/dev/input/event*")
	if err != nil {
		return
	}

	for _, path := range paths {
		if !isVirtualInputNode(sysfsRoot, path) {
			capture.adopt(path, true, "left free for a remapper")
		}
	}
}

// yieldNewKeyboard leaves a new physical keyboard to a running remapper for the
// grace, and reports whether it did. Kanata does not retry a refused grab
// (ADR 0014).
func (capture *waylandEvdevCapture) yieldNewKeyboard(path string) bool {
	if isVirtualInputNode(sysfsRoot, path) {
		return false
	}

	capture.deviceMu.Lock()
	yields := capture.grab && capture.remapperRunningLocked()
	capture.deviceMu.Unlock()

	if !yields {
		return false
	}

	// Its keys go to the compositor, so a mode can't capture them.
	select {
	case capture.sessionLost <- struct{}{}:
	default:
	}

	capture.adopt(path, true, "left free for the running remapper")

	return true
}

// isKeyboardNode reports whether path is a keyboard to capture.
func (capture *waylandEvdevCapture) isKeyboardNode(path string) bool {
	capture.deviceMu.Lock()
	file, err := capture.openLocked(path, os.O_RDONLY)
	capture.deviceMu.Unlock()

	if err != nil {
		return false
	}

	defer func() { _ = file.Close() }()

	return skipReason(C.int(file.Fd())) == ""
}

// openLocked opens an event node and notes that the open is Neru's own. Caller
// holds deviceMu, or is the constructor.
func (capture *waylandEvdevCapture) openLocked(path string, flag int) (*os.File, error) {
	file, err := os.OpenFile(path, flag, 0)
	if err == nil {
		capture.ownOpens[path] = struct{}{}
	}

	return file, err
}

// takeBack grabs path again after the grace, unless a remapper holds it. With
// overlapping yields of one path, the last does it. The new open starts with an
// empty queue, so no key read while shared is re-emitted.
func (capture *waylandEvdevCapture) takeBack(path string) {
	select {
	case <-capture.stopCh:
		return
	case <-time.After(waylandEvdevYieldGrace):
	}

	capture.waitIdle(path)

	capture.deviceMu.Lock()

	if capture.yielded[path] > 1 {
		capture.yielded[path]--
		capture.deviceMu.Unlock()

		return
	}

	if file := capture.trackedLocked(path); file != nil && capture.devices[file].free {
		// The revoke ends its reader.
		capture.removeFileLocked(file)
		C.neru_evdev_revoke(C.int(file.Fd()))
	}

	capture.deviceMu.Unlock()

	capture.adopt(path, false, "no remapper took it")

	capture.deviceMu.Lock()
	defer capture.deviceMu.Unlock()

	capture.yielded[path]--
	if capture.yielded[path] == 0 {
		delete(capture.yielded, path)
	}
}

// waitIdle waits until no key is down on a free keyboard, so taking it changes
// nothing for the compositor. The limit is for a keyboard a remapper took with a
// key down, whose release never arrives here.
func (capture *waylandEvdevCapture) waitIdle(path string) {
	capture.deviceMu.Lock()
	device := capture.devices[capture.trackedLocked(path)]
	capture.deviceMu.Unlock()

	if device == nil {
		return
	}

	limit := time.After(waylandEvdevIdleLimit)

	for device.down.Load() > 0 {
		select {
		case <-device.idle:
		case <-limit:
			return
		case <-capture.stopCh:
			return
		}
	}
}

// beginSession marks a mode session active. It fails while a keyboard is
// yielded, since its keys would go to the focused app.
func (capture *waylandEvdevCapture) beginSession() error {
	capture.deviceMu.Lock()
	defer capture.deviceMu.Unlock()

	if len(capture.yielded) > 0 {
		return errWaylandEvdevYielded
	}

	capture.sessionActive = true

	return nil
}

// yielding reports whether any keyboard is yielded.
func (capture *waylandEvdevCapture) yielding() bool {
	capture.deviceMu.Lock()
	defer capture.deviceMu.Unlock()

	return len(capture.yielded) > 0
}

// endSession marks the session over and lets go of the keyboards a remapper
// asked for during it.
func (capture *waylandEvdevCapture) endSession() {
	capture.deviceMu.Lock()
	defer capture.deviceMu.Unlock()

	capture.sessionActive = false

	for file, device := range capture.devices {
		if device.yielding && !device.free {
			capture.letGoLocked(file)
		}
	}
}

// ungrabAll gives every device back to the compositor and stops grabbing new
// ones. Used when there is nothing to re-emit through.
func (capture *waylandEvdevCapture) ungrabAll() {
	capture.deviceMu.Lock()
	defer capture.deviceMu.Unlock()

	if !capture.grab {
		return
	}

	capture.grab = false

	for _, file := range capture.files {
		C.neru_evdev_grab(C.int(file.Fd()), 0)
	}
}

func (capture *waylandEvdevCapture) deviceCount() int {
	if capture == nil {
		return 0
	}

	capture.deviceMu.Lock()
	defer capture.deviceMu.Unlock()

	return len(capture.files)
}

// writeToDevices writes one event to every captured device, to pass LED
// changes on to the physical keyboards.
func (capture *waylandEvdevCapture) writeToDevices(event *C.struct_input_event) {
	capture.deviceMu.Lock()
	defer capture.deviceMu.Unlock()

	for _, file := range capture.files {
		C.neru_evdev_write_event(C.int(file.Fd()), event)
	}
}
