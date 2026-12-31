//go:build darwin

package overlayutil

import "github.com/y3owk1n/neru/v2/internal/adapter/overlay/logonce"

// WarnLatch re-exports logonce.Latch for the darwin render components.
// Importing logonce directly there makes goimports and gci disagree.
type WarnLatch = logonce.Latch
