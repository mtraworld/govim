//go:build linux

package atspi

import (
	"image"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/compositorcli"
)

// umbrielOriginSource reads the origin from `umbriel focused-window`.
type umbrielOriginSource struct {
	logger *zap.Logger
}

func newUmbrielOriginSource(logger *zap.Logger) *umbrielOriginSource {
	if logger == nil {
		logger = zap.NewNop()
	}

	return &umbrielOriginSource{logger: logger.Named("accessibility.umbriel")}
}

func (u *umbrielOriginSource) start() {}

// originFor rejects a window whose size does not match the AT-SPI frame.
func (u *umbrielOriginSource) originFor(frame windowFrame) (image.Point, bool, error) {
	rect, found, err := compositorcli.UmbrielFocusedWindow()
	if err != nil || !found {
		return image.Point{}, false, err
	}

	frame = frame.sized(rect.Dx(), rect.Dy())

	if absInt(rect.Dx()-frame.Width) > windowOriginSizeTolerance ||
		absInt(rect.Dy()-frame.Height) > windowOriginSizeTolerance {
		u.logger.Debug("Umbriel origin rejected: window size does not match AT-SPI frame",
			zap.Int("window_w", rect.Dx()), zap.Int("window_h", rect.Dy()),
			zap.Int("frame_w", frame.Width), zap.Int("frame_h", frame.Height))

		return image.Point{}, false, nil
	}

	return rect.Min, true, nil
}
