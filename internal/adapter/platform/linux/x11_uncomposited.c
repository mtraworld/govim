#include "x11_uncomposited.h"

#include "x11_error_trap.h"

#include <X11/extensions/Xfixes.h>
#include <X11/extensions/shape.h>
#include <cairo/cairo-xlib.h>
#include <math.h>
#include <stdlib.h>
#include <time.h>

// How long an uncovered window gets to repaint before its pixels count as the
// screen.
#define NERU_X11_REPAINT_MS 120

static long long neru_x11_now_ms(void) {
	struct timespec now;
	clock_gettime(CLOCK_MONOTONIC, &now);
	return now.tv_sec * 1000LL + now.tv_nsec / 1000000;
}

// Copies a region into a list the X calls take. The caller frees it.
static XRectangle *neru_x11_region_rects(const cairo_region_t *region, int *count) {
	*count = cairo_region_num_rectangles(region);
	XRectangle *rects = calloc(*count > 0 ? (size_t)*count : 1, sizeof(XRectangle));
	if (rects == NULL) {
		*count = 0;
		return NULL;
	}
	for (int i = 0; i < *count; i++) {
		cairo_rectangle_int_t box;
		cairo_region_get_rectangle(region, i, &box);
		rects[i] = (XRectangle){(short)box.x, (short)box.y, (unsigned short)box.width, (unsigned short)box.height};
	}
	return rects;
}

static void neru_x11_uncomposited_shape(NeruX11Uncomposited *view, const cairo_region_t *region) {
	int count;
	XRectangle *rects = neru_x11_region_rects(region, &count);
	XserverRegion shape = XFixesCreateRegion(view->display, rects, count);
	XFixesSetWindowShapeRegion(view->display, view->window, ShapeBounding, 0, 0, shape);
	XFixesDestroyRegion(view->display, shape);
	free(rects);

	long long now = neru_x11_now_ms();
	if (now >= view->uncovered_until) {
		cairo_region_destroy(view->uncovered);
		view->uncovered = cairo_region_create();
	}
	cairo_region_subtract(view->covered, region);
	if (!cairo_region_is_empty(view->covered)) {
		cairo_region_union(view->uncovered, view->covered);
		view->uncovered_until = now + NERU_X11_REPAINT_MS;
	}
	cairo_region_destroy(view->covered);
	view->covered = cairo_region_copy(region);
}

NeruX11Uncomposited *neru_x11_uncomposited_new(
    Display *display, int screen, Window window, Visual *visual, int width, int height) {
	NeruX11Uncomposited *view = calloc(1, sizeof(NeruX11Uncomposited));
	if (view == NULL)
		return NULL;
	view->display = display;
	view->root = RootWindow(display, screen);
	view->window = window;
	view->width = width;
	view->height = height;
	view->painted = cairo_region_create();
	view->covered = cairo_region_create();
	view->known = cairo_region_create();
	view->uncovered = cairo_region_create();

	unsigned int w = (unsigned int)width;
	unsigned int h = (unsigned int)height;
	neru_x11_error_trap_begin(display);
	view->pixmaps[0] = XCreatePixmap(display, window, w, h, 32);
	view->pixmaps[1] = XCreatePixmap(display, view->root, w, h, (unsigned int)DefaultDepth(display, screen));
	view->pixmaps[2] = XCreatePixmap(display, window, w, h, 32);
	int failed = neru_x11_error_trap_end(display);
	view->drawn = cairo_xlib_surface_create(display, view->pixmaps[0], visual, width, height);
	view->under = cairo_xlib_surface_create(display, view->pixmaps[1], DefaultVisual(display, screen), width, height);
	view->shown = cairo_xlib_surface_create(display, view->pixmaps[2], visual, width, height);

	XGCValues values = {.subwindow_mode = IncludeInferiors, .graphics_exposures = False};
	view->copy_gc = XCreateGC(display, view->root, GCSubwindowMode | GCGraphicsExposures, &values);

	neru_x11_uncomposited_hide(view);
	if (failed) {
		neru_x11_error_trap_begin(display);
		neru_x11_uncomposited_free(view);
		neru_x11_error_trap_end(display);
		return NULL;
	}

	// A new pixmap holds whatever was in that memory.
	cairo_t *cr = cairo_create(view->drawn);
	cairo_set_operator(cr, CAIRO_OPERATOR_CLEAR);
	cairo_paint(cr);
	cairo_destroy(cr);

	return view;
}

void neru_x11_uncomposited_free(NeruX11Uncomposited *view) {
	if (view == NULL)
		return;
	XFreeGC(view->display, view->copy_gc);
	cairo_surface_destroy(view->drawn);
	cairo_surface_destroy(view->under);
	cairo_surface_destroy(view->shown);
	for (int i = 0; i < 3; i++)
		XFreePixmap(view->display, view->pixmaps[i]);
	cairo_region_destroy(view->painted);
	cairo_region_destroy(view->covered);
	cairo_region_destroy(view->known);
	cairo_region_destroy(view->uncovered);
	free(view);
}

void neru_x11_uncomposited_mark(NeruX11Uncomposited *view, double x, double y, double width, double height) {
	int left = (int)floor(x);
	int top = (int)floor(y);
	cairo_rectangle_int_t box = {left, top, (int)ceil(x + width) - left, (int)ceil(y + height) - top};
	cairo_region_union_rectangle(view->painted, &box);
	cairo_rectangle_int_t screen = {0, 0, view->width, view->height};
	cairo_region_intersect_rectangle(view->painted, &screen);
}

// Copies the screen behind the window again, except where a window of Neru's is
// or just was. There it keeps the older copy, if there is one.
static void neru_x11_uncomposited_read_screen(NeruX11Uncomposited *view, const cairo_region_t *others) {
	cairo_region_t *skip = cairo_region_copy(others);
	if (neru_x11_now_ms() < view->uncovered_until)
		cairo_region_union(skip, view->uncovered);
	cairo_region_intersect(skip, view->known);

	cairo_rectangle_int_t screen = {0, 0, view->width, view->height};
	cairo_region_t *open = cairo_region_create_rectangle(&screen);
	cairo_region_subtract(open, view->covered);
	cairo_region_subtract(open, skip);
	// A window that already shows something, such as in an animation, only
	// needs what it grows by.
	if (!cairo_region_is_empty(view->covered))
		cairo_region_intersect(open, view->painted);

	int count;
	XRectangle *rects = neru_x11_region_rects(open, &count);
	if (count > 0) {
		XSetClipRectangles(view->display, view->copy_gc, 0, 0, rects, count, YXBanded);
		cairo_surface_flush(view->under);
		XCopyArea(
		    view->display, view->root, view->pixmaps[1], view->copy_gc, 0, 0, (unsigned int)view->width,
		    (unsigned int)view->height, 0, 0);
		cairo_surface_mark_dirty(view->under);
		cairo_region_union(view->known, open);
	}
	free(rects);
	cairo_region_destroy(open);
	cairo_region_destroy(skip);
}

void neru_x11_uncomposited_present(NeruX11Uncomposited *view, const cairo_region_t *others) {
	neru_x11_uncomposited_read_screen(view, others);

	cairo_t *cr = cairo_create(view->shown);
	int boxes = cairo_region_num_rectangles(view->painted);
	for (int i = 0; i < boxes; i++) {
		cairo_rectangle_int_t box;
		cairo_region_get_rectangle(view->painted, i, &box);
		cairo_rectangle(cr, box.x, box.y, box.width, box.height);
	}
	cairo_clip(cr);
	cairo_set_operator(cr, CAIRO_OPERATOR_SOURCE);
	cairo_set_source_surface(cr, view->under, 0, 0);
	cairo_paint(cr);
	cairo_set_operator(cr, CAIRO_OPERATOR_OVER);
	cairo_set_source_surface(cr, view->drawn, 0, 0);
	cairo_paint(cr);
	cairo_destroy(cr);
	cairo_surface_flush(view->shown);

	// As the background, the server paints it by itself wherever the window gets
	// uncovered, such as under a badge that moves.
	XSetWindowBackgroundPixmap(view->display, view->window, view->pixmaps[2]);
	neru_x11_uncomposited_shape(view, view->painted);
	XClearWindow(view->display, view->window);
}

void neru_x11_uncomposited_hide(NeruX11Uncomposited *view) {
	cairo_region_t *nothing = cairo_region_create();
	neru_x11_uncomposited_shape(view, nothing);
	cairo_region_destroy(nothing);
}
