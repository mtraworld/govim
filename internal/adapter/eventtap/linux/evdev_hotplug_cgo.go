// Hotplug for the evdev capture. An inotify watch on /dev/input adds new
// keyboards.

//go:build linux && cgo

package linux

/*
#include "../../platform/linux/evdev.h"
*/
import "C"

import (
	"errors"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/linux/fdwatch"
)

// startHotplugWatcher starts an inotify watch on /dev/input/ for keyboards
// plugged in later.
func (capture *waylandEvdevCapture) startHotplugWatcher() {
	if capture == nil {
		return
	}

	inotifyFd, err := syscall.InotifyInit1(syscall.IN_NONBLOCK | syscall.IN_CLOEXEC)
	if err != nil {
		if capture.logger != nil {
			capture.logger.Debug(
				"Inotify init failed, keyboard hotplug detection disabled",
				zap.Error(err),
			)
		}

		return
	}

	// A node appears before udev lets us open it. IN_ATTRIB is udev doing that.
	// IN_OPEN is how a starting remapper shows up.
	_, err = syscall.InotifyAddWatch(
		inotifyFd,
		"/dev/input",
		syscall.IN_CREATE|syscall.IN_ATTRIB|syscall.IN_OPEN,
	)
	if err != nil {
		_ = syscall.Close(inotifyFd)

		if capture.logger != nil {
			capture.logger.Debug(
				"Inotify add watch failed, keyboard hotplug detection disabled",
				zap.Error(err),
			)
		}

		return
	}

	input, err := fdwatch.New(inotifyFd)
	if err != nil {
		_ = syscall.Close(inotifyFd)

		if capture.logger != nil {
			capture.logger.Debug(
				"Watching inotify failed, keyboard hotplug detection disabled",
				zap.Error(err),
			)
		}

		return
	}

	capture.deviceMu.Lock()
	if capture.inotifyFd != -1 {
		// Already running.
		capture.deviceMu.Unlock()

		input.Close()
		_ = syscall.Close(inotifyFd)

		return
	}

	capture.inotifyFd = inotifyFd
	// Opens before the watch have no event.
	clear(capture.ownOpens)
	capture.hotplugStopCh = make(chan struct{})
	capture.deviceMu.Unlock()

	capture.hotplugWg.Add(1)
	go capture.hotplugLoop(inotifyFd, input)
}

// stopHotplugWatcher stops hotplugLoop and waits for it before closing the
// inotify fd, so the loop never reads a closed or reused fd.
func (capture *waylandEvdevCapture) stopHotplugWatcher() {
	capture.deviceMu.Lock()
	inotifyFd := capture.inotifyFd
	capture.inotifyFd = -1
	capture.deviceMu.Unlock()

	capture.hotplugOnce.Do(func() {
		if capture.hotplugStopCh != nil {
			close(capture.hotplugStopCh)
		}
	})

	capture.hotplugWg.Wait()

	if inotifyFd != -1 {
		_ = syscall.Close(inotifyFd)
	}
}

// hotplugLoop reads inotifyFd whenever input signals. hotplugStopCh ends it.
func (capture *waylandEvdevCapture) hotplugLoop(inotifyFd int, input *fdwatch.Watcher) {
	defer capture.hotplugWg.Done()
	defer input.Close()

	buf := make([]byte, waylandEvdevHotplugBufSize)

	for {
		nread, err := syscall.Read(inotifyFd, buf)
		if err != nil {
			if errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EWOULDBLOCK) {
				select {
				case <-capture.hotplugStopCh:
					return
				case <-input.Ready():
				}

				continue
			}

			return
		}

		capture.handleInotifyEvents(buf[:nread])
	}
}

// handleInotifyEvents parses raw inotify events and handles new event nodes.
func (capture *waylandEvdevCapture) handleInotifyEvents(buf []byte) {
	offset := 0
	for offset+syscall.SizeofInotifyEvent <= len(buf) {
		event := (*syscall.InotifyEvent)(unsafe.Pointer(&buf[offset]))
		nameLen := int(event.Len)

		if nameLen > 0 {
			nameStart := offset + syscall.SizeofInotifyEvent
			nameEnd := min(nameStart+nameLen, len(buf))
			name := strings.TrimRight(string(buf[nameStart:nameEnd]), "\x00")

			switch {
			case !strings.HasPrefix(name, "event"):
			case event.Mask&syscall.IN_OPEN != 0:
				capture.handleOpen(filepath.Join("/dev/input", name))
			default:
				// Before udev is done, since keyd grabs right after creating its output.
				if event.Mask&syscall.IN_CREATE != 0 &&
					isRemapperNode(sysfsRoot, filepath.Join("/dev/input", name)) {
					capture.yieldPhysicalKeyboards()
				}

				capture.handleNewDevice(name)
			}
		}

		offset += syscall.SizeofInotifyEvent + nameLen
	}
}

// handleNewDevice adopts a new /dev/input/event* keyboard. If it is another
// process's uinput keyboard, a remapper is about to grab its inputs, so the
// physical keyboards are yielded to it. A new physical keyboard is yielded to a
// remapper that already runs. A node udev hasn't opened up yet is left for the
// next event.
func (capture *waylandEvdevCapture) handleNewDevice(name string) {
	path := filepath.Join("/dev/input", name)

	capture.deviceMu.Lock()
	known := capture.knownLocked(path)
	capture.deviceMu.Unlock()

	if known {
		return
	}

	if capture.isKeyboardNode(path) && capture.yieldNewKeyboard(path) {
		return
	}

	adopted, virtual := capture.adopt(path, false, "it appeared")

	switch {
	case !adopted:
	case virtual:
		capture.yieldPhysicalKeyboards()
	default:
		capture.markAppeared(path)
	}
}

// markAppeared notes that path was just plugged in.
func (capture *waylandEvdevCapture) markAppeared(path string) {
	capture.deviceMu.Lock()
	defer capture.deviceMu.Unlock()

	if file := capture.trackedLocked(path); file != nil {
		capture.devices[file].appeared = time.Now()
	}
}

// knownLocked reports whether path is read or yielded, so an attribute change on
// it is not a new keyboard. Caller holds deviceMu.
func (capture *waylandEvdevCapture) knownLocked(path string) bool {
	return capture.yielded[path] > 0 || capture.trackedLocked(path) != nil
}

// handleOpen stops holding a physical keyboard another process just opened. A
// remapper opens a keyboard and grabs it right after, most only once, so this is
// how one that starts after Neru gets it.
func (capture *waylandEvdevCapture) handleOpen(path string) {
	capture.deviceMu.Lock()
	defer capture.deviceMu.Unlock()

	if _, own := capture.ownOpens[path]; own {
		delete(capture.ownOpens, path)

		return
	}

	file := capture.trackedLocked(path)
	if !capture.grab || file == nil {
		return
	}

	device := capture.devices[file]
	if device.virtual || device.yielding || time.Since(device.appeared) < waylandEvdevSettle {
		return
	}

	// At once, since the grab follows within microseconds.
	capture.yieldLocked(file)

	if capture.logger != nil {
		capture.logger.Debug(
			"Yielding a keyboard another process opened",
			zap.String("device", path),
		)
	}
}

// rescan looks for a keyboard that is back on another node after it went away.
func (capture *waylandEvdevCapture) rescan() {
	// The old node may go before the new one is ready.
	time.Sleep(waylandEvdevRescanDelay)

	paths, err := filepath.Glob("/dev/input/event*")
	if err != nil {
		return
	}

	found := false

	for _, path := range paths {
		adopted, _ := capture.adopt(path, false, "it is free again")
		found = found || adopted
	}

	// The hotplug watcher may have yielded before this scan took the keyboards.
	capture.deviceMu.Lock()
	remapperBack := found && capture.remapperRunningLocked()
	capture.deviceMu.Unlock()

	if remapperBack {
		capture.yieldPhysicalKeyboards()
	}
}

// adopt tracks path and starts a reader if it is a new keyboard to read.
// Returns (adopted, virtual). With share set it is only read for the grace, then
// taken. reason is for the log. Does nothing once closing. The stopCh check and
// reader count share deviceMu so no reader outlives Close's wait.
func (capture *waylandEvdevCapture) adopt(path string, share bool, reason string) (bool, bool) {
	capture.deviceMu.Lock()

	select {
	case <-capture.stopCh:
		capture.deviceMu.Unlock()

		return false, false
	default:
	}

	file := capture.addDeviceLocked(path, share)
	if file == nil {
		capture.deviceMu.Unlock()

		return false, false
	}

	device := capture.devices[file]
	capture.startReaderLocked(file, device)
	capture.deviceMu.Unlock()

	if capture.logger != nil {
		capture.logger.Info(
			"Keyboard device captured",
			zap.String("device", path),
			zap.String("reason", reason),
			zap.Bool("virtual", device.virtual),
		)
	}

	return true, device.virtual
}
