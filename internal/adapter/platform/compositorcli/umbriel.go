package compositorcli

import (
	"context"
	"errors"
	"image"
	"os/exec"
)

// UmbrielFocusedWindow returns the focused window's content rectangle in global
// logical coordinates. Borders and title bars are outside it. It returns false
// with a nil error when nothing has focus.
//
// focused-window still names the window while an overlay holds the keyboard. The
// active field of `umbriel windows` does not.
func UmbrielFocusedWindow() (image.Rectangle, bool, error) {
	var win struct {
		X      int `json:"x"`
		Y      int `json:"y"`
		Width  int `json:"w"`
		Height int `json:"h"`
	}

	// One deadline for both queries, so a hung umbriel costs one timeout.
	ctx, cancel := context.WithTimeout(context.Background(), QueryTimeout)
	defer cancel()

	err := QueryContext(ctx, &win, "umbriel", "focused-window", "--json")
	if err != nil {
		// focused-window exits 1 both when nothing has focus and on a failure.
		// If umbriel still lists its windows, nothing had focus.
		var windows []struct{}
		if errors.As(err, new(*exec.ExitError)) &&
			QueryContext(ctx, &windows, "umbriel", "windows", "--json") == nil {
			return image.Rectangle{}, false, nil
		}

		return image.Rectangle{}, false, err
	}

	if win.Width <= 0 || win.Height <= 0 {
		return image.Rectangle{}, false, nil
	}

	return image.Rect(win.X, win.Y, win.X+win.Width, win.Y+win.Height), true, nil
}
