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

		content := swayContent(focused)
		frame = frame.sized(content.Dx(), content.Dy())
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

	content := swayContent(focused)

	if absInt(content.Dx()-frameW) > windowOriginSizeTolerance ||
		absInt(content.Dy()-frameH) > windowOriginSizeTolerance {
		logger.Debug("Sway origin rejected: window size does not match AT-SPI frame",
			zap.Int("content_w", content.Dx()), zap.Int("content_h", content.Dy()),
			zap.Int("frame_w", frameW), zap.Int("frame_h", frameH))

		return image.Point{}, false
	}

	return content.Min, true
}

// swayContent returns where node's content is on screen. It prefers window_rect,
// which leaves out decorations, and uses rect if that has no size.
func swayContent(node *compositorcli.SwayNode) image.Rectangle {
	origin := image.Pt(node.Rect.X, node.Rect.Y)
	size := image.Pt(node.Rect.Width, node.Rect.Height)

	if node.WindowRect.Width > 0 && node.WindowRect.Height > 0 {
		origin = origin.Add(image.Pt(node.WindowRect.X, node.WindowRect.Y))
		size = image.Pt(node.WindowRect.Width, node.WindowRect.Height)
	}

	return image.Rectangle{Min: origin, Max: origin.Add(size)}
}
