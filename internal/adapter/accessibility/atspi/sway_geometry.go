//go:build linux

package atspi

import (
	"image"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/compositorcli"
)

// swayOriginSource reads the origin from `swaymsg -t get_tree`. The focused
// node's content origin is rect plus window_rect, which leaves out server side
// decorations like AT-SPI does.
type swayOriginSource struct {
	logger *zap.Logger
}

func newSwayOriginSource(logger *zap.Logger) *swayOriginSource {
	if logger == nil {
		logger = zap.NewNop()
	}

	return &swayOriginSource{logger: logger.Named("accessibility.sway")}
}

func (s *swayOriginSource) start() {}

func (s *swayOriginSource) originFor(frame windowFrame) (image.Point, bool, error) {
	var tree compositorcli.SwayNode

	err := compositorcli.Query(&tree, "swaymsg", "-t", "get_tree")
	if err != nil {
		return image.Point{}, false, err
	}

	if focused := tree.FocusedNode(); focused != nil {
		frame = frame.inProcess(focused.PID)
		frame.sized(focused.Rect.Width, focused.Rect.Height)
	}

	origin, ok := swayComputeOrigin(&tree, frame.Width, frame.Height, s.logger)

	return origin, ok, nil
}

// swayComputeOrigin returns the focused node's content origin, rejecting a
// size mismatch with the AT-SPI frame.
func swayComputeOrigin(
	tree *compositorcli.SwayNode,
	frameW, frameH int,
	logger *zap.Logger,
) (image.Point, bool) {
	focused := tree.FocusedNode()
	if focused == nil {
		return image.Point{}, false
	}

	// Prefer window_rect, which leaves out decorations. Use rect if it has no
	// size.
	contentW, contentH := focused.WindowRect.Width, focused.WindowRect.Height
	originX := focused.Rect.X + focused.WindowRect.X
	originY := focused.Rect.Y + focused.WindowRect.Y

	if contentW <= 0 || contentH <= 0 {
		contentW, contentH = focused.Rect.Width, focused.Rect.Height
		originX, originY = focused.Rect.X, focused.Rect.Y
	}

	if absInt(contentW-frameW) > windowOriginSizeTolerance ||
		absInt(contentH-frameH) > windowOriginSizeTolerance {
		logger.Debug("Sway origin rejected: window size does not match AT-SPI frame",
			zap.Int("content_w", contentW), zap.Int("content_h", contentH),
			zap.Int("frame_w", frameW), zap.Int("frame_h", frameH))

		return image.Point{}, false
	}

	return image.Pt(originX, originY), true
}
