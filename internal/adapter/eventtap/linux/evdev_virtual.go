//go:build linux

package linux

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// sysfsRoot is the sysfs mount.
const sysfsRoot = "/sys"

// neruInjectionDevicePrefix names Neru's uinput devices ("neru-keyboard",
// "neru-scroll"). Never grab these. Grabbing the proxy loops every key back
// into the reader, and grabbing the feed keyboard swallows fed keys.
const neruInjectionDevicePrefix = "neru-"

func isNeruInjectionDevice(name string) bool {
	return strings.HasPrefix(strings.ToLower(name), neruInjectionDevicePrefix)
}

// isVirtualInputNode reports whether an event node belongs to a uinput device,
// such as a remapper's output. Those sit under devices/virtual/input in sysfs,
// and Bluetooth (virtual/misc/uhid) keyboards don't. root is a test seam.
func isVirtualInputNode(root string, path string) bool {
	target, err := filepath.EvalSymlinks(filepath.Join(root, "class", "input", filepath.Base(path)))
	if err != nil {
		return false
	}

	return strings.HasPrefix(
		target,
		filepath.Join(root, "devices", "virtual", "input")+string(filepath.Separator),
	)
}

// typingKeys has the bits of Q, W, E, R and Enter in the lowest word of a key
// bitmap, whichever word size the kernel has.
const typingKeys = 1<<16 | 1<<17 | 1<<18 | 1<<19 | 1<<28

// isRemapperNode reports whether an event node is another process's uinput
// keyboard. It reads only sysfs, so it works before udev lets us open the node.
func isRemapperNode(root string, path string) bool {
	if !isVirtualInputNode(root, path) {
		return false
	}

	device := filepath.Join(root, "class", "input", filepath.Base(path), "device")

	name, err := os.ReadFile(filepath.Join(device, "name"))
	if err != nil || isNeruInjectionDevice(string(name)) {
		return false
	}

	// Hex words, highest first.
	keys, err := os.ReadFile(filepath.Join(device, "capabilities", "key"))
	if err != nil {
		return false
	}

	words := strings.Fields(string(keys))
	if len(words) == 0 {
		return false
	}

	lowest, err := strconv.ParseUint(words[len(words)-1], 16, 64)

	return err == nil && lowest&typingKeys == typingKeys
}
