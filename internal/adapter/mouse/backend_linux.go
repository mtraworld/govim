//go:build linux

package mouse

import "github.com/y3owk1n/neru/v2/internal/adapter/platform/linux/inject"

func platformBackend() Backend {
	return Backend{
		HeldButtons: inject.HeldMouseButtons,
		ReleaseAll:  inject.EnsureMouseUp,
		Click:       inject.ClickAtPoint,
		Down:        inject.MouseDownAtPoint,
		Up:          inject.MouseUpAtPoint,
		Move:        inject.MoveMouseToPoint,
		Scroll:      inject.ScrollAtCursor,
		ScrollDone:  inject.ScrollDone,
	}
}
