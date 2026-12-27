package compositorcli

import (
	"context"
	"encoding/json"

	"github.com/y3owk1n/neru/v2/internal/derrors"
)

// NiriFocusedWindow decodes the focused window, as `niri msg -j focused-window`
// prints it, into dst. dst stays as it was when nothing has focus.
//
// niri names no focused window while the overlay has the keyboard. The focused
// workspace still names its active window, so that one is used then.
func NiriFocusedWindow(dst any) error {
	// One deadline for all queries, so a hung niri costs one timeout.
	ctx, cancel := context.WithTimeout(context.Background(), QueryTimeout)
	defer cancel()

	var focused json.RawMessage

	err := QueryContext(ctx, &focused, "niri", "msg", "-j", "focused-window")
	if err != nil {
		return err
	}

	if string(focused) == "null" && overlayHasKeyboard.Load() {
		focused, err = niriActiveWindow(ctx)
		if err != nil {
			return err
		}
	}

	if json.Unmarshal(focused, dst) != nil {
		return derrors.New(
			derrors.CodeBridgeFailed,
			"niri: the focused window could not be decoded",
		)
	}

	return nil
}

// niriActiveWindow returns the focused workspace's active window, or null.
func niriActiveWindow(ctx context.Context) (json.RawMessage, error) {
	none := json.RawMessage("null")

	var workspaces []struct {
		Focused bool    `json:"is_focused"`       //nolint:tagliatelle // niri wire format is snake_case.
		Active  *uint64 `json:"active_window_id"` //nolint:tagliatelle // niri wire format is snake_case.
	}

	err := QueryContext(ctx, &workspaces, "niri", "msg", "-j", "workspaces")
	if err != nil {
		return nil, err
	}

	var active *uint64

	for _, workspace := range workspaces {
		if workspace.Focused {
			active = workspace.Active
		}
	}

	if active == nil {
		return none, nil
	}

	var windows []json.RawMessage

	err = QueryContext(ctx, &windows, "niri", "msg", "-j", "windows")
	if err != nil {
		return nil, err
	}

	for _, window := range windows {
		var entry struct {
			ID uint64 `json:"id"`
		}

		if json.Unmarshal(window, &entry) == nil && entry.ID == *active {
			return window, nil
		}
	}

	return none, nil
}
