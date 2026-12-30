#ifndef X11_UNCOMPOSITED_H
#define X11_UNCOMPOSITED_H

#include <X11/Xlib.h>
#include <cairo/cairo.h>

// Shows a translucent window on a screen without a compositing manager, where
// the server would draw transparent pixels black. The window is cut down to
// what was painted, and that is blended over a copy of what is behind it. The
// rest of the screen keeps updating.
typedef struct {
	Display *display;
	Window root;
	Window window;
	int width;
	int height;
	Pixmap pixmaps[3];        // behind drawn, under and shown
	cairo_surface_t *drawn;   // what the caller draws into
	cairo_surface_t *under;   // copy of the screen without the window
	cairo_surface_t *shown;   // drawn over under
	GC copy_gc;               // reads the root with the windows on it
	cairo_region_t *painted;  // painted since the last clear
	cairo_region_t *covered;  // what the window covers on the screen now
	cairo_region_t *known;    // where under has the screen
	// What the window stopped covering, whose windows may not have repainted yet.
	cairo_region_t *uncovered;
	long long uncovered_until;
} NeruX11Uncomposited;

// Leaves the window with nothing to show. Returns NULL when the server has no
// memory for the pixmaps.
NeruX11Uncomposited *neru_x11_uncomposited_new(
    Display *display, int screen, Window window, Visual *visual, int width, int height);
// Leaves the window's shape as it is.
void neru_x11_uncomposited_free(NeruX11Uncomposited *view);
// Adds the pixels that a box touches to what the window shows.
void neru_x11_uncomposited_mark(NeruX11Uncomposited *view, double x, double y, double width, double height);
// Puts what was drawn on the screen. others is where windows above this one are,
// which the copy of the screen must not pick up.
void neru_x11_uncomposited_present(NeruX11Uncomposited *view, const cairo_region_t *others);
// Leaves nothing on the screen, for a window that is about to be unmapped.
void neru_x11_uncomposited_hide(NeruX11Uncomposited *view);

#endif /* X11_UNCOMPOSITED_H */
