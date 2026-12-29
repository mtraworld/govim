//go:build linux

package atspi

import (
	"context"
	"image"
	"math"

	"github.com/godbus/dbus/v5"
)

// Chromium on Wayland reports the elements of a web page in device pixels and
// the rest of its window in logical ones, so on a scaled display a page is too
// large by the display scale (#2300). A page fills its parent, so comparing the
// two gives the scale.
//
// In an XWayland window with its own scale factor the page is right and the
// rest is too small. pageFitsWindow tells the two apart.

const (
	// minPageScaleError is the smallest difference from 1 that counts as a
	// scale. Rounding stays below it.
	minPageScaleError = 0.02

	// pageScaleSlack is how many pixels each edge may be off by rounding.
	pageScaleSlack = 3
)

// pageScale returns the factor by which the elements of page are reported too
// large, or 1. It returns false when page or its parent has no size.
func (c *Client) pageScale(
	ctx context.Context,
	conn *dbus.Conn,
	page accRef,
	place placement,
) (float64, bool) {
	parent, found, err := c.parent(ctx, conn, page)
	if err != nil || !found {
		return 1, false
	}

	outer, outerOK := c.extents(ctx, conn, parent, place.coordType)
	inner, innerOK := c.extents(ctx, conn, page, place.coordType)

	if !outerOK || !innerOK {
		return 1, false
	}

	scale := scaleBetween(outer, inner)
	if pageFitsWindow(place.frame.Size(), place.window, scale) {
		return 1, true
	}

	return scale, true
}

// pageFitsWindow reports whether the compositor's window is closer in size to
// the frame times scale than to the frame. False when either is unknown.
func pageFitsWindow(frame, window image.Point, scale float64) bool {
	if frame == (image.Point{}) || window == (image.Point{}) {
		return false
	}

	misfit := func(scale float64) float64 {
		return math.Abs(float64(frame.X)*scale-float64(window.X)) +
			math.Abs(float64(frame.Y)*scale-float64(window.Y))
	}

	return misfit(scale) < misfit(1)
}

// scaleBetween returns the factor that turns outer into inner, or 1 unless the
// position and size all agree on it.
func scaleBetween(outer, inner image.Rectangle) float64 {
	scale := float64(inner.Dx()) / float64(outer.Dx())
	if outer.Dy() > outer.Dx() {
		scale = float64(inner.Dy()) / float64(outer.Dy())
	}

	if math.Abs(scale-1) < minPageScaleError {
		return 1
	}

	agrees := func(outer, inner int) bool {
		return math.Abs(float64(outer)*scale-float64(inner)) <= pageScaleSlack
	}

	if !agrees(outer.Min.X, inner.Min.X) || !agrees(outer.Min.Y, inner.Min.Y) ||
		!agrees(outer.Dx(), inner.Dx()) || !agrees(outer.Dy(), inner.Dy()) {
		return 1
	}

	return scale
}

// unscale divides rect by scale.
func unscale(rect image.Rectangle, scale float64) image.Rectangle {
	divide := func(value int) int { return int(math.Round(float64(value) / scale)) }

	return image.Rect(
		divide(rect.Min.X), divide(rect.Min.Y), divide(rect.Max.X), divide(rect.Max.Y))
}

// unscalePages corrects the nodes inside pages, the documents a Collection scan
// found with rule. All pages of a window share one scale, so the first with a
// size decides. It returns an error when it cannot read what is in a page.
func (c *Client) unscalePages(
	ctx context.Context,
	conn *dbus.Conn,
	pages []accRef,
	rule atspiMatchRule,
	nodes []*atspiNode,
	place placement,
) error {
	scale := 1.0

	for _, page := range pages {
		found, measured := c.pageScale(ctx, conn, page, place)
		if measured {
			scale = found

			break
		}
	}

	if scale == 1 {
		return nil
	}

	inPage := make(map[accRef]struct{}, len(nodes))

	for _, page := range pages {
		// This page is a frame inside one already read.
		if _, ok := inPage[page]; ok {
			continue
		}

		inPage[page] = struct{}{}

		matches, err := c.matches(ctx, conn, page, rule)
		if err != nil {
			return err
		}

		for _, ref := range matches {
			inPage[ref] = struct{}{}
		}
	}

	for _, node := range nodes {
		if _, ok := inPage[node.ref]; ok {
			node.rect = unscale(node.rect.Sub(place.offset), scale).Add(place.offset)
			node.pageScale = scale
		}
	}

	return nil
}

// hitScale returns what to multiply a window position by for a point lookup.
// An app that reports its page in device pixels takes every lookup in device
// pixels, even one in its toolbar.
func hitScale(nodes []*atspiNode) float64 {
	for _, node := range nodes {
		if node.pageScale > 0 {
			return node.pageScale
		}
	}

	return 1
}
