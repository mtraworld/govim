//go:build linux

package atspi

import (
	"context"
	"image"

	"github.com/godbus/dbus/v5"
)

// Chromium draws its own shadow on Wayland and counts it in its frame, so the
// frame starts above and left of the window the compositor places. The window
// is a panel a few layers into the frame.

const (
	// maxShadowLayers is how deep to look for the window. Chromium's is 3 deep.
	maxShadowLayers = 4

	// maxShadowChildren bounds the elements read per layer. Chromium has 6.
	maxShadowChildren = 16
)

// windowInFrame returns the element of the given size inside frame, in window
// coordinates. It goes down only through elements that fill the frame.
func (c *Client) windowInFrame(
	ctx context.Context,
	conn *dbus.Conn,
	frame accRef,
	size image.Point,
) (image.Rectangle, bool) {
	bounds, ok := c.extents(ctx, conn, frame, atspiCoordWindow)
	if !ok || bounds.Dx() < size.X || bounds.Dy() < size.Y {
		return image.Rectangle{}, false
	}

	layer := frame

	for range maxShadowLayers {
		children := c.children(ctx, conn, layer)
		if len(children) > maxShadowChildren {
			return image.Rectangle{}, false
		}

		filled := false

		for index, rect := range c.extentsOf(ctx, conn, children) {
			if rect.Size() == size {
				return rect, true
			}

			if !filled && rect == bounds {
				layer, filled = children[index], true
			}
		}

		if !filled {
			break
		}
	}

	return image.Rectangle{}, false
}

// extentsOf reads the window coordinates of refs in one batch. One that can't be
// read is empty.
func (c *Client) extentsOf(ctx context.Context, conn *dbus.Conn, refs []accRef) []image.Rectangle {
	callCtx, cancel := context.WithTimeout(ctx, atspiCallTimeout)
	defer cancel()

	calls := make([]*dbus.Call, len(refs))
	for index, ref := range refs {
		calls[index] = conn.Object(ref.Name, ref.Path).
			GoWithContext(callCtx, atspiComponentIfc+".GetExtents", 0, nil, atspiCoordWindow)
	}

	rects := make([]image.Rectangle, len(refs))
	for index, call := range calls {
		rects[index], _ = c.extentsFrom(ctx, call)
	}

	return rects
}
