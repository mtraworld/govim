package compositorcli

import "slices"

// SwayRect is a rectangle in `swaymsg -t get_tree`.
type SwayRect struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// SwayNode mirrors the fields of `swaymsg -t get_tree` we use. Rect is
// absolute, WindowRect is the content area relative to Rect. Focus lists the
// child IDs, last focused first. Only windows have a PID.
type SwayNode struct {
	ID            int64      `json:"id"`
	PID           int        `json:"pid"`
	Focused       bool       `json:"focused"`
	Focus         []int64    `json:"focus"`
	Rect          SwayRect   `json:"rect"`
	WindowRect    SwayRect   `json:"window_rect"` //nolint:tagliatelle // sway wire format is snake_case.
	Nodes         []SwayNode `json:"nodes"`
	FloatingNodes []SwayNode `json:"floating_nodes"` //nolint:tagliatelle // sway wire format is snake_case.
}

// FocusedNode returns the focused node under n, or nil. Sway marks none while
// the overlay has the keyboard, so the window focused last is used then.
func (n *SwayNode) FocusedNode() *SwayNode {
	if hit := n.findFocused(); hit != nil {
		return hit
	}

	if !overlayHasKeyboard.Load() {
		return nil
	}

	return n.lastFocusedWindow()
}

func (n *SwayNode) findFocused() *SwayNode {
	if n.Focused {
		return n
	}

	for _, children := range [][]SwayNode{n.Nodes, n.FloatingNodes} {
		for index := range children {
			if hit := children[index].findFocused(); hit != nil {
				return hit
			}
		}
	}

	return nil
}

func (n *SwayNode) lastFocusedWindow() *SwayNode {
	if n.PID != 0 {
		return n
	}

	if len(n.Focus) == 0 {
		return nil
	}

	for _, children := range [][]SwayNode{n.Nodes, n.FloatingNodes} {
		index := slices.IndexFunc(children, func(child SwayNode) bool {
			return child.ID == n.Focus[0]
		})
		if index >= 0 {
			return children[index].lastFocusedWindow()
		}
	}

	return nil
}
