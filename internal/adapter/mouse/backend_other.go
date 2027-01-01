//go:build !darwin && !linux && !windows

package mouse

import (
	"image"

	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// platformBackend returns CodeNotSupported for everything. No shipped target
// builds this.
func platformBackend() backend {
	refuse := func(image.Point, action.MouseButton, action.Modifiers) error {
		return errNotSupported()
	}

	return backend{
		heldButtons: func() []action.MouseButton { return nil },
		releaseAll:  func() {},
		click:       refuse,
		down:        refuse,
		up:          refuse,
		move:        func(image.Point) error { return errNotSupported() },
		scroll: func(int, int, action.Modifiers) error {
			return errNotSupported()
		},
		scrollDone: func() <-chan struct{} {
			done := make(chan struct{})
			close(done)

			return done
		},
	}
}

func errNotSupported() error {
	return derrors.New(
		derrors.CodeNotSupported,
		"mouse injection is not supported on this platform",
	)
}
