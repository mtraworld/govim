// Integration test support. A uinput keyboard with a chosen product ID.

//go:build integration && linux && cgo

package linux

/*
#include <errno.h>
#include <fcntl.h>
#include <linux/uinput.h>
#include <string.h>
#include <sys/ioctl.h>
#include <unistd.h>

static int create_test_keyboard(unsigned short product) {
	int fd = open("/dev/uinput", O_RDWR | O_NONBLOCK | O_CLOEXEC);
	if (fd < 0)
		return -1;

	int failed = ioctl(fd, UI_SET_EVBIT, EV_KEY) < 0;
	for (int key = KEY_ESC; key <= KEY_SPACE; key++)
		failed |= ioctl(fd, UI_SET_KEYBIT, key) < 0;

	struct uinput_setup setup;
	memset(&setup, 0, sizeof(setup));
	setup.id.bustype = BUS_VIRTUAL;
	setup.id.vendor = 0x1234;
	setup.id.product = product;
	strcpy(setup.name, "test keyboard");

	if (failed || ioctl(fd, UI_DEV_SETUP, &setup) < 0 || ioctl(fd, UI_DEV_CREATE) < 0) {
		int saved = errno;
		close(fd);
		errno = saved;
		return -1;
	}

	return fd;
}
*/
import "C"

import "os"

func createTestKeyboardWithID(product uint16) (*testProxyKeyboard, error) {
	descriptor, err := C.create_test_keyboard(C.ushort(product))
	if descriptor < 0 {
		return nil, err
	}

	return &testProxyKeyboard{fd: descriptor}, nil
}

// testSkipReason is skipReason for test files, which can't use cgo.
func testSkipReason(file *os.File) string {
	return skipReason(C.int(file.Fd()))
}
