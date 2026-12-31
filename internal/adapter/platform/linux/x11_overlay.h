#ifndef X11_OVERLAY_H
#define X11_OVERLAY_H

#include "badge_paint.h"
#include "x11_uncomposited.h"

#include <X11/Xlib.h>
#include <cairo/cairo.h>

// Indicator badge in its own override redirect window beside the overlay, so
// moving or hiding it leaves the overlay's drawing alone. A sibling, since a
// child's pixels replace the overlay's without blending, and moving it exposes
// the overlay's transparent background.
typedef struct {
	Window window;
	cairo_surface_t *surface;
	NeruBadgeLook look;   // what the window holds, family resolved
	NeruBadgeLook asked;  // what the caller asked for
	int x, y;             // window position, as the caller gave it
	int painted;
	int visible;
	int blanked;  // taken off for a capture, to restore after
} NeruX11Badge;

typedef struct {
	Display *display;
	int screen;
	Window root;
	Window window;
	Visual *visual;
	Colormap colormap;
	cairo_surface_t *surface;
	cairo_t *cr;
	int width;
	int height;
	int pixels;                 // see neru_x11_overlay_set_pixels
	int mapped;                 // overlay window shown, so badges may be too
	NeruX11Uncomposited *view;  // NULL while a compositing manager runs, then surface is the window
	cairo_region_t *blanked;    // what view showed before a capture, to restore after

	NeruX11Badge badges[NERU_BADGE_SLOTS];
} NeruX11Overlay;

NeruX11Overlay *neru_x11_overlay_new(void);
void neru_x11_overlay_destroy(NeruX11Overlay *overlay);
void neru_x11_overlay_show(NeruX11Overlay *overlay);
void neru_x11_overlay_hide(NeruX11Overlay *overlay);
// Without a compositing manager, the clears show with the next flush.
void neru_x11_overlay_clear(NeruX11Overlay *overlay);
// Copies the overlay window into a pixmap, clears the window and syncs, so the
// server has the clear before a capture on another connection. The compositing
// manager, or without one the windows behind, still have to repaint. Returns
// the copy for neru_x11_overlay_unblank, or NULL when the window is off screen.
// Also NULL with *failed set and the window untouched when the copy fails. A
// positive width and height clear only that rectangle.
cairo_surface_t *neru_x11_overlay_blank(NeruX11Overlay *overlay, int x, int y, int width, int height, int *failed);
void neru_x11_overlay_unblank(NeruX11Overlay *overlay, cairo_surface_t *saved);
void neru_x11_overlay_clear_buffered(NeruX11Overlay *overlay);
void neru_x11_overlay_clear_rect(NeruX11Overlay *overlay, int x, int y, int width, int height);
void neru_x11_overlay_resize(NeruX11Overlay *overlay);
// Multiplies every coordinate a caller gives by pixels. For GNOME, where a
// scaled display makes Xwayland's root larger than the desktop.
void neru_x11_overlay_set_pixels(NeruX11Overlay *overlay, int pixels);
// Keeps drawing inside a box until the matching unclip.
void neru_x11_overlay_clip(NeruX11Overlay *overlay, double x, double y, double width, double height);
void neru_x11_overlay_unclip(NeruX11Overlay *overlay);
void neru_x11_overlay_rect(
    NeruX11Overlay *overlay, double x, double y, double width, double height, unsigned int fill, unsigned int stroke,
    double stroke_width);
void neru_x11_overlay_rounded_rect(
    NeruX11Overlay *overlay, double x, double y, double width, double height, double radius, unsigned int fill,
    unsigned int stroke, double stroke_width, double opacity);
void neru_x11_overlay_hint_badge(
    NeruX11Overlay *overlay, double x, double y, double width, double height, double radius, int edge, double a_left,
    double a_right, double tip_x, double tip_y, unsigned int fill, unsigned int stroke, double stroke_width);
// Draws text centered on x, y. Its leading bytes matched, a prefix of text,
// draw in matched_color.
void neru_x11_overlay_text(
    NeruX11Overlay *overlay, const char *text, const char *matched, const char *font_family, double x, double y,
    double font_size, unsigned int color, unsigned int matched_color, int bold);
void neru_x11_overlay_flush(NeruX11Overlay *overlay);
// Shows look in badge slot with its top left at (x, y), and reports whether
// it's on screen. Paints only when look changed. Shows nothing while the
// overlay window is hidden.
int neru_x11_overlay_badge(NeruX11Overlay *overlay, int slot, int x, int y, const NeruBadgeLook *look);
// Takes badge slot off the screen.
void neru_x11_overlay_hide_badge(NeruX11Overlay *overlay, int slot);
// Desktop wide HiDPI scale from Xft.dpi, clamped to [1.0, 4.0], or 1.0 when
// unset. X11 has no per monitor scale.
double neru_x11_overlay_scale(NeruX11Overlay *overlay);

#endif /* X11_OVERLAY_H */
