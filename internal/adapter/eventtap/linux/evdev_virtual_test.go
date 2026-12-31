//go:build linux

package linux

import (
	"os"
	"path/filepath"
	"testing"
)

// A fake sysfs laid out as the kernel does: a USB keyboard, a uinput keyboard,
// and a Bluetooth keyboard, which the kernel also files under virtual but as a
// uhid child.
func TestIsVirtualInputNode(t *testing.T) {
	t.Parallel()

	root := t.TempDir()

	devices := map[string]string{
		"event3": "devices/pci0000:00/0000:00:04.0/usb1/1-3/1-3:1.0/0003:0627:0001.0003/input/input3/event3",
		"event5": "devices/virtual/input/input12/event5",
		"event7": "devices/virtual/misc/uhid/0005:046D:B33B.0004/input/input25/event7",
	}

	class := filepath.Join(root, "class", "input")

	err := os.MkdirAll(class, 0o750)
	if err != nil {
		t.Fatal(err)
	}

	for node, target := range devices {
		err = os.MkdirAll(filepath.Join(root, target), 0o750)
		if err != nil {
			t.Fatal(err)
		}

		err = os.Symlink(filepath.Join(root, target), filepath.Join(class, node))
		if err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name    string
		node    string
		virtual bool
	}{
		{name: "a USB keyboard", node: "/dev/input/event3", virtual: false},
		{name: "a uinput keyboard", node: "/dev/input/event5", virtual: true},
		{name: "a Bluetooth keyboard", node: "/dev/input/event7", virtual: false},
		{name: "a node sysfs does not list", node: "/dev/input/event9", virtual: false},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := isVirtualInputNode(root, testCase.node); got != testCase.virtual {
				t.Errorf("isVirtualInputNode = %v, want %v", got, testCase.virtual)
			}
		})
	}
}

func TestIsRemapperNode(t *testing.T) {
	t.Parallel()

	const (
		typing = "7fffffffffffffff fffffffffffffffe"
		uinput = "devices/virtual/input/input12"
	)

	tests := []struct {
		name     string
		target   string
		device   string
		keys     string
		remapper bool
	}{
		{"a remapper", uinput, "keyd virtual keyboard", typing, true},
		{"Neru's proxy", uinput, "neru-keyboard-proxy", typing, false},
		{"a uinput mouse", uinput, "ydotool", "70000 0 0 0 0", false},
		{"a USB keyboard", "devices/pci0000:00/usb1/input/input3", "Keyboard", typing, false},
		{"no keys", uinput, "Lid", "", false},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			device := filepath.Join(root, testCase.target)
			class := filepath.Join(root, "class", "input")

			for _, dir := range []string{
				filepath.Join(device, "event5"),
				filepath.Join(device, "capabilities"),
				class,
			} {
				err := os.MkdirAll(dir, 0o750)
				if err != nil {
					t.Fatal(err)
				}
			}

			for file, content := range map[string]string{
				"name":             testCase.device,
				"capabilities/key": testCase.keys,
			} {
				err := os.WriteFile(filepath.Join(device, file), []byte(content+"\n"), 0o600)
				if err != nil {
					t.Fatal(err)
				}
			}

			for link, target := range map[string]string{
				filepath.Join(device, "event5", "device"): device,
				filepath.Join(class, "event5"):            filepath.Join(device, "event5"),
			} {
				err := os.Symlink(target, link)
				if err != nil {
					t.Fatal(err)
				}
			}

			if got := isRemapperNode(root, "/dev/input/event5"); got != testCase.remapper {
				t.Errorf("isRemapperNode = %v, want %v", got, testCase.remapper)
			}
		})
	}
}
