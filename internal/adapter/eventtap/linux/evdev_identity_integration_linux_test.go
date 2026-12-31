//go:build integration && linux && cgo

package linux

import (
	"testing"
	"time"
)

// Neru skips its own keyboards by ID, whatever their name. xremap's keyboard has
// the same vendor and must not be skipped.
func TestSkipReason_DeviceID(t *testing.T) {
	const own = "neru's own device"

	tests := []struct {
		name    string
		product uint16
		want    string
	}{
		{"xremap", 0x5678, ""},
		{"neru keyboard", 0x5679, own},
		{"neru keyboard proxy", 0x567a, own},
		{"neru pointer proxy", 0x567b, own},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			keyboard, err := createTestKeyboardWithID(testCase.product)
			if err != nil {
				t.Skipf("/dev/uinput is not writable here, so no keyboard can be created: %v", err)
			}

			defer keyboard.destroy()

			node := keyboard.node()
			for deadline := time.Now().Add(proxyNodeAppearance); node == nil && time.Now().Before(deadline); {
				time.Sleep(10 * time.Millisecond)

				node = keyboard.node()
			}

			if node == nil {
				t.Fatal("the keyboard's event node did not appear")
			}

			defer func() { _ = node.file.Close() }()

			got := testSkipReason(node.file)
			if got != testCase.want {
				t.Errorf("skipReason() = %q, want %q", got, testCase.want)
			}
		})
	}
}
