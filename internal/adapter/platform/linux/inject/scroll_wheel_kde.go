//go:build linux

package inject

import (
	"sync"

	"go.uber.org/zap"

	eventtaplinux "github.com/y3owk1n/neru/v2/internal/adapter/eventtap/linux"
	"github.com/y3owk1n/neru/v2/internal/adapter/platform"
	linuxplatform "github.com/y3owk1n/neru/v2/internal/adapter/platform/linux"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// scrollsOnKDEWheel reports whether short plain scrolls go to the uinput wheel
// on KDE. KWin doesn't tell apps that a libei notch comes from a wheel, and
// Firefox scrolls 1.5 times as far for it. KWin keeps natural scrolling per
// device, so the mouse's setting doesn't reverse this wheel.
func scrollsOnKDEWheel() bool {
	return platform.DetectLinuxBackend() == platform.BackendWaylandKDE &&
		eventtaplinux.IsUinputScrollAvailable()
}

// fitsKDEWheel reports whether the wheel can take a scroll, or one frame of a
// longer scroll. The kernel drops events when too many wait, so a longer one
// such as go_bottom goes through libei. So does a scroll with a modifier, since
// libei sends the modifier and has to keep the order.
func fitsKDEWheel(deltaX, deltaY int, modifiers action.Modifiers) bool {
	return modifiers == 0 && scrollNotches(max(abs(deltaX), abs(deltaY))) <= maxNotchesAtOnce
}

// kdeWheelFallbackOnce limits the fallback warning to once per process.
var kdeWheelFallbackOnce sync.Once

func warnKDEWheelFallback(cause error) {
	kdeWheelFallbackOnce.Do(func() {
		currentLogger().Warn(
			"Scrolling through libei instead of uinput, so Firefox scrolls too far "+
				"(grant write access to /dev/uinput, see docs/guide/linux.md)",
			zap.Error(cause),
		)
	})
}

// kdeWheelScroll sends a scroll on the uinput wheel, and returns what is left
// for libei.
func kdeWheelScroll(deltaX, deltaY int, modifiers action.Modifiers) (int, int) {
	if platform.DetectLinuxBackend() != platform.BackendWaylandKDE ||
		!fitsKDEWheel(deltaX, deltaY, modifiers) {
		return deltaX, deltaY
	}

	waitForPointerMove()

	send := func(axis, delta int) int {
		if delta == 0 {
			return 0
		}

		err := uinputScrollBatch(axis, wheelEvents(delta, wheelAtOnce))
		if err != nil {
			warnKDEWheelFallback(err)

			return delta
		}

		linuxplatform.MarkWheelScroll()

		return 0
	}

	restY := send(uinputScrollAxisVertical, deltaY)

	return send(uinputScrollAxisHorizontal, deltaX), restY
}
