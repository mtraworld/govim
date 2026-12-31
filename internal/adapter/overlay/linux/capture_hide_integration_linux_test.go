//go:build integration && linux && cgo

package linux

import (
	"context"
	"image"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/adapter/overlay/render/badge"
	"github.com/y3owk1n/neru/v2/internal/adapter/platform"
	platformlinux "github.com/y3owk1n/neru/v2/internal/adapter/platform/linux"
)

const (
	magenta = 0xFFFF00FF
	cyan    = 0xFF00FFFF
)

// paintRect draws one filled rectangle on the overlay and waits for the
// compositor to show it.
func paintRect(t *testing.T, mgr *Manager, rect image.Rectangle) {
	t.Helper()

	paint(t, mgr, func(srf overlaySurface) { srf.rectPrim(rect, magenta, magenta, 0) })
}

// paint is paintRect for any drawing. The real surface records the draw, so
// the hider can take it off.
func paint(t *testing.T, mgr *Manager, draw func(srf overlaySurface)) {
	t.Helper()

	var srf overlaySurface

	switch {
	case mgr.x11 != nil:
		srf = mgr.x11.srf
	case mgr.wlroots != nil:
		srf = mgr.wlroots.srf
	default:
		t.Skip("skipping: no overlay backend on this display")
	}

	mgr.ResizeToActiveScreen()
	mgr.Show()

	mgr.renderMu.Lock()
	srf.ensureBuffers()

	if !srf.beginFrame() {
		mgr.renderMu.Unlock()
		t.Fatal("no buffer to draw into")
	}

	srf.clearFrame()
	draw(srf)
	srf.surfaceFlush()
	mgr.renderMu.Unlock()

	time.Sleep(600 * time.Millisecond)
}

// rawCapture reads the screen with no overlay hider registered, the way a
// screen share or screenshot sees it, then registers mgr's hider again.
func rawCapture(t *testing.T, mgr *Manager, backend string, region image.Rectangle) *image.RGBA {
	t.Helper()

	platformlinux.SetOwnWindowsHider(nil)
	defer platformlinux.SetOwnWindowsHider(mgr.hideForCapture)

	img, err := platformlinux.CaptureScreenRegion(context.Background(), backend, region)
	if err != nil {
		t.Fatalf("CaptureScreenRegion(%v): %v", region, err)
	}

	return img
}

func magentaShare(img *image.RGBA) float64 {
	return colorShare(img, magenta)
}

// colorShare is the share of pixels in img within a few levels of the opaque
// ARGB color on every channel.
func colorShare(img *image.RGBA, argb uint32) float64 {
	near := func(got uint8, want uint32) bool {
		return max(uint32(got), want)-min(uint32(got), want) < 0x10
	}

	var hits, total int

	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			total++

			pixel := img.RGBAAt(x, y)
			if near(pixel.R, argb>>16&0xFF) && near(pixel.G, argb>>8&0xFF) &&
				near(pixel.B, argb&0xFF) {
				hits++
			}
		}
	}

	return float64(hits) / float64(total)
}

// sameShare is the share of pixels in got within a few levels of want on every
// channel.
func sameShare(got, want *image.RGBA) float64 {
	const tolerance = 8

	near := func(a, b uint8) bool {
		return max(a, b)-min(a, b) <= tolerance
	}

	var same, total int

	for y := got.Rect.Min.Y; y < got.Rect.Max.Y; y++ {
		for x := got.Rect.Min.X; x < got.Rect.Max.X; x++ {
			total++

			g, w := got.RGBAAt(x, y), want.RGBAAt(x, y)
			if near(g.R, w.R) && near(g.G, w.G) && near(g.B, w.B) {
				same++
			}
		}
	}

	return float64(same) / float64(total)
}

// Run once per process. KWin keeps a destroyed overlay's last frame on screen
// until its client exits.
func TestManagerHideForCapture(t *testing.T) {
	mgr := NewOverlayManager(zap.NewNop())
	if mgr == nil {
		t.Skip("skipping: no display")
	}

	t.Cleanup(mgr.Destroy)

	backend := platform.DetectLinuxBackend().String()

	// Painted in logical pixels and captured in physical ones, so the capture sits
	// well inside it at any scale up to 2.
	painted := image.Rect(0, 0, 400, 400)
	region := image.Rect(100, 100, 200, 200)
	beside := image.Rect(500, 100, 600, 200)

	background := rawCapture(t, mgr, backend, region)
	besideBackground := rawCapture(t, mgr, backend, beside)

	paintRect(t, mgr, painted)

	if share := sameShare(rawCapture(t, mgr, backend, beside), besideBackground); share < 0.9 {
		t.Fatalf("only %.2f of the screen beside the drawing still shows", share)
	}

	if share := magentaShare(rawCapture(t, mgr, backend, region)); share < 0.9 {
		t.Fatalf(
			"only %.2f of the raw copy shows the painted overlay, so the check below means nothing",
			share,
		)
	}

	img, err := platformlinux.CaptureScreenRegion(context.Background(), backend, region)
	if err != nil {
		t.Fatalf("CaptureScreenRegion(%v) through the hider: %v", region, err)
	}

	if share := sameShare(img, background); share < 0.9 {
		t.Fatalf("only %.2f of the capture matches what is behind the overlay", share)
	}

	time.Sleep(600 * time.Millisecond)

	if share := magentaShare(rawCapture(t, mgr, backend, region)); share < 0.9 {
		t.Fatalf("only %.2f of the raw copy shows the overlay after the capture", share)
	}
}

// drawTestBadge draws a cyan indicator badge centered on center, big enough to
// cover a 100 pixel square, through the mode indicator draw.
func drawTestBadge(mgr *Manager, center image.Point) {
	colors := overlayColors{background: cyan, border: cyan, text: cyan}
	style := overlayBadgeStyle{fontSize: 40, paddingX: 80, paddingY: 50, borderWidth: 1}

	mgr.renderMu.Lock()
	defer mgr.renderMu.Unlock()

	switch {
	case mgr.x11 != nil:
		mgr.x11.DrawBadge(
			modeIndicatorBadgeSlot,
			center.X,
			center.Y,
			"MM",
			colors,
			style,
			mgr.activeScreen,
		)
	case mgr.wlroots != nil:
		mgr.wlroots.DrawBadge(
			modeIndicatorBadgeSlot,
			center.X,
			center.Y,
			"MM",
			colors,
			style,
			mgr.activeScreen,
		)
	}

	mgr.modeIndicatorBadgeRect = badgeBounds(
		center.X,
		center.Y,
		"MM",
		scaleBadgeFont(style, mgr.overlayScale()),
		mgr.overlayScale(),
		mgr.activeScreen,
	)
	mgr.modeIndicatorBadgeVisible = true
}

// The regions sit right of the one the test above paints, since KWin keeps a
// destroyed overlay's last frame until the process exits.
func TestManagerIndicatorBadge(t *testing.T) {
	mgr := NewOverlayManager(zap.NewNop())
	if mgr == nil {
		t.Skip("skipping: no display")
	}

	t.Cleanup(mgr.Destroy)

	backend := platform.DetectLinuxBackend().String()

	painted := image.Rect(500, 0, 900, 400)
	underBadge := image.Rect(600, 100, 700, 200)
	badgeOnly := image.Rect(1000, 100, 1100, 200)

	background := rawCapture(t, mgr, backend, badgeOnly)

	paintRect(t, mgr, painted)

	drawTestBadge(mgr, underBadge.Min.Add(image.Pt(50, 50)))
	time.Sleep(600 * time.Millisecond)

	if share := colorShare(rawCapture(t, mgr, backend, underBadge), cyan); share < 0.9 {
		t.Fatalf("only %.2f of the raw copy shows the badge over the overlay, "+
			"so the check below means nothing", share)
	}

	drawTestBadge(mgr, badgeOnly.Min.Add(image.Pt(50, 50)))
	time.Sleep(600 * time.Millisecond)

	if share := magentaShare(rawCapture(t, mgr, backend, underBadge)); share < 0.9 {
		t.Fatalf("only %.2f of the overlay is left where the badge moved off it", share)
	}

	if share := colorShare(rawCapture(t, mgr, backend, badgeOnly), cyan); share < 0.9 {
		t.Fatalf(
			"only %.2f of the raw copy shows the badge, so the check below means nothing",
			share,
		)
	}

	img, err := platformlinux.CaptureScreenRegion(context.Background(), backend, badgeOnly)
	if err != nil {
		t.Fatalf("CaptureScreenRegion(%v) through the hider: %v", badgeOnly, err)
	}

	if share := sameShare(img, background); share < 0.9 {
		t.Fatalf("only %.2f of the capture matches what is behind the badge", share)
	}

	time.Sleep(600 * time.Millisecond)

	if share := colorShare(rawCapture(t, mgr, backend, badgeOnly), cyan); share < 0.9 {
		t.Fatalf("only %.2f of the raw copy shows the badge after the capture", share)
	}
}

// hints.ui.border_width can be 0.
func TestManagerHintBadge_NoBorder(t *testing.T) {
	mgr := NewOverlayManager(zap.NewNop())
	if mgr == nil {
		t.Skip("skipping: no display")
	}

	t.Cleanup(mgr.Destroy)

	badgeRect := image.Rect(700, 300, 900, 400)

	paint(t, mgr, func(srf overlaySurface) {
		srf.hintBadgePrim(badgeRect, 0, 0, badge.HintArrow{}, magenta, magenta, 0)
	})

	img := rawCapture(t, mgr, platform.DetectLinuxBackend().String(), badgeRect.Inset(10))
	if share := magentaShare(img); share < 0.9 {
		t.Fatalf("only %.2f of a badge without a border shows", share)
	}
}

// A line on the active screen's edge, or a second one beside it, must not reach
// the next monitor.
func TestManagerRect_InsideActiveScreen(t *testing.T) {
	mgr := NewOverlayManager(zap.NewNop())
	if mgr == nil {
		t.Skip("skipping: no display")
	}

	t.Cleanup(mgr.Destroy)

	screen := image.Rect(0, 0, 400, 400)
	mgr.SetActiveScreen(screen)

	paint(t, mgr, func(srf overlaySurface) {
		srf.rectPrim(screen, 0, magenta, 40)
		srf.rectPrim(screen.Add(image.Pt(40, 40)), 0, magenta, 40)
	})

	backend := platform.DetectLinuxBackend().String()

	inside := rawCapture(t, mgr, backend, image.Rect(385, 100, 395, 200))
	if share := magentaShare(inside); share < 0.9 {
		t.Fatalf("only %.2f of the line inside the screen shows", share)
	}

	outside := rawCapture(t, mgr, backend, image.Rect(402, 100, 460, 200))
	if share := magentaShare(outside); share > 0 {
		t.Errorf("%.2f of the strip beside the screen has the line on it", share)
	}
}
