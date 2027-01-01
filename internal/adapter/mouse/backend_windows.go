//go:build windows

package mouse

import (
	"github.com/y3owk1n/neru/v2/internal/adapter/platform/windows"
)

func platformBackend() Backend {
	return Backend{
		HeldButtons: windows.HeldMouseButtons,
		ReleaseAll:  windows.EnsureMouseUp,
		Click:       windows.ClickAt,
		Down:        windows.MouseDown,
		Up:          windows.MouseUp,
		Move:        windows.MoveMouseTo,
		Scroll:      windows.ScrollWheel,
		ScrollDone:  windows.ScrollDone,
	}
}
