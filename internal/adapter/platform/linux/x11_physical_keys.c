#include "x11_physical_keys.h"

#include "x11_error_trap.h"

#include <X11/extensions/XInput.h>
#include <dlfcn.h>
#include <pthread.h>
#include <string.h>

/* libXi is loaded at run time, so Neru still starts without it. */
static struct {
	XDeviceInfo *(*list)(Display *, int *);
	void (*free_list)(XDeviceInfo *);
	XDevice *(*open)(Display *, XID);
	int (*close)(Display *, XDevice *);
	XDeviceState *(*state)(Display *, XDevice *);
	void (*free_state)(XDeviceState *);
	int ready;
} neru_xi;

static pthread_once_t neru_xi_once = PTHREAD_ONCE_INIT;

static void neru_xi_load(void) {
	void *library = dlopen("libXi.so.6", RTLD_NOW | RTLD_LOCAL);
	if (library == NULL) {
		return;
	}

	*(void **)&neru_xi.list = dlsym(library, "XListInputDevices");
	*(void **)&neru_xi.free_list = dlsym(library, "XFreeDeviceList");
	*(void **)&neru_xi.open = dlsym(library, "XOpenDevice");
	*(void **)&neru_xi.close = dlsym(library, "XCloseDevice");
	*(void **)&neru_xi.state = dlsym(library, "XQueryDeviceState");
	*(void **)&neru_xi.free_state = dlsym(library, "XFreeDeviceState");
	neru_xi.ready =
	    neru_xi.list && neru_xi.free_list && neru_xi.open && neru_xi.close && neru_xi.state && neru_xi.free_state;
}

/* Adds the keys that one keyboard holds. Returns 0 when it has gone. */
static int neru_xi_add_keys(Display *display, XID id, char *keys32) {
	XDevice *device = neru_xi.open(display, id);
	if (device == NULL) {
		return 0;
	}

	XDeviceState *state = neru_xi.state(display, device);
	int found = 0;

	if (state != NULL) {
		XInputClass *class = state->data;
		for (int i = 0; i < state->num_classes; i++) {
			if (class->class == KeyClass) {
				const XKeyState *keys = (const XKeyState *)class;
				for (int byte = 0; byte < 32; byte++) {
					keys32[byte] |= keys->keys[byte];
				}
				found = 1;
			}
			class = (XInputClass *)((char *)class + class->length);
		}
		neru_xi.free_state(state);
	}

	neru_xi.close(display, device);

	return found;
}

int neru_x11_physical_keymap(Display *display, char *keys32) {
	memset(keys32, 0, 32);

	pthread_once(&neru_xi_once, neru_xi_load);
	if (!neru_xi.ready) {
		return 0;
	}

	/* A keyboard unplugged meanwhile raises BadDevice. */
	neru_x11_error_trap_begin(display);

	int count = 0;
	int keyboards = 0;
	XDeviceInfo *devices = neru_xi.list(display, &count);

	for (int i = 0; devices != NULL && i < count; i++) {
		/* The server's own XTEST keyboard holds what programs press. */
		if (devices[i].use == IsXExtensionKeyboard && strstr(devices[i].name, "XTEST") == NULL) {
			keyboards += neru_xi_add_keys(display, devices[i].id, keys32);
		}
	}

	if (devices != NULL) {
		neru_xi.free_list(devices);
	}

	neru_x11_error_trap_end(display);

	return keyboards > 0;
}
