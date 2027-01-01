//go:build !darwin && !linux && !windows

package mouse

import (
	"image"

	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// platformBackend returns CodeNotSupported for everything. No shipped target
// builds this.
func platformBackend() Backend {
	refuse := func(image.Point, action.MouseButton, action.Modifiers) error {
		return errNotSupported()
	}

	return Backend{
		HeldButtons: func() []action.MouseButton { return nil },
		ReleaseAll:  func() {},
		Click:       refuse,
		Down:        refuse,
		Up:          refuse,
		Move:        func(image.Point) error { return errNotSupported() },
		Scroll: func(int, int, action.Modifiers) error {
			return errNotSupported()
		},
		ScrollDone: func() <-chan struct{} {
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
