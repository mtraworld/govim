//go:build !darwin

package hints

import (
	"image"
	"unsafe"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/config"
	"github.com/y3owk1n/neru/v2/internal/derrors"
)

// Overlay is the non-darwin hints overlay. The overlay manager draws on its
// native surface (Cairo on Linux, GDI on Windows), so this only holds config
// and the window handle.
type Overlay struct {
	window unsafe.Pointer
	config config.HintsConfig
	logger *zap.Logger
}

// NewOverlayWithWindow creates a new hint overlay instance with an existing window (non-darwin stub).
func NewOverlayWithWindow(
	hintsCfg config.HintsConfig,
	logger *zap.Logger,
	window unsafe.Pointer,
) (*Overlay, error) {
	return &Overlay{
		config: hintsCfg,
		logger: logger,
		window: window,
	}, nil
}

// DrawHints returns CodeNotSupported. Off darwin the manager's backend draws
// the labels.
func (o *Overlay) DrawHints(_ []*Hint, _ StyleMode) error {
	return derrors.New(
		derrors.CodeNotSupported,
		"hint drawing is handled by the overlay manager's native surface off darwin",
	)
}

// ShowVirtualPointer is a non-darwin stub.
func (o *Overlay) ShowVirtualPointer(_ image.Point, _ int, _ string) {}

// HideVirtualPointer is a non-darwin stub.
func (o *Overlay) HideVirtualPointer() {}

// SetVirtualPointerConfig stores the virtual pointer UI config (non-darwin stub).
func (o *Overlay) SetVirtualPointerConfig(_ config.VirtualPointerUI, _ string) {}

// SetConfig updates the hints configuration (non-darwin stub).
func (o *Overlay) SetConfig(cfg config.HintsConfig) {
	o.config = cfg
}

// Config returns the hints configuration (non-darwin stub).
func (o *Overlay) Config() config.HintsConfig {
	return o.config
}
