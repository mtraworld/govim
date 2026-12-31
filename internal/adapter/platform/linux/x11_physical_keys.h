#ifndef X11_PHYSICAL_KEYS_H
#define X11_PHYSICAL_KEYS_H

#include <X11/Xlib.h>

/* Fills the 32-byte keymap vector with the keys that real keyboards hold.
 * XQueryKeymap can't tell, since it reads a held key as up once XTEST released
 * it. Returns 0 when that can't be read (no libXi, or a server without input
 * devices). */
int neru_x11_physical_keymap(Display *display, char *keys32);

#endif /* X11_PHYSICAL_KEYS_H */
