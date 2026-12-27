package modes

import (
	"image"

	"go.uber.org/zap"

	domainHint "github.com/y3owk1n/neru/v2/internal/domain/hint"
	"github.com/y3owk1n/neru/v2/internal/ports"
)

// drawHints is the hint manager's update callback. It runs on activation, on
// each narrowing keystroke and on reset. The first draw of an activation shows
// the overlay, later ones redraw it. Caller must hold h.mu (the manager calls
// it synchronously from SetHints, Reset, HandleInput and HandleBackspace).
func (h *handlerState) drawHints(filteredHints []*domainHint.Interface) {
	if h.overlayPort == nil {
		return
	}

	frame := h.hintsFrame(filteredHints)

	if h.hintsFrameOnScreen {
		h.redrawFrame(frame, "update hints overlay")

		return
	}

	h.showFrame(frame, "show hints overlay")

	// Shown even if the backend had no surface, so the next draw is a redraw.
	h.hintsFrameOnScreen = true
}

// hintsFrame is the frame for hints, with the pointer drawn in the same pass.
func (h *handlerState) hintsFrame(hints []*domainHint.Interface) ports.HintsFrame {
	h.hintsPointer = h.sessionPointer(h.hintsSession())

	return ports.HintsFrame{Screen: h.screenBounds, Hints: hints, Pointer: h.hintsPointer}
}

// refreshHintsVirtualPointer redraws the labels when the pointer they were
// drawn with changed. Every move_mouse step comes through here, so an
// unchanged pointer must draw nothing.
func (h *handlerState) refreshHintsVirtualPointer() {
	if !h.hintsFrameOnScreen || h.sessionPointer(h.hintsSession()) == h.hintsPointer {
		return
	}

	manager := h.hints.Context.Manager()
	if manager == nil {
		return
	}

	typed := manager.CurrentInput()
	visible := manager.FilteredHints()

	drawn := make([]*domainHint.Interface, len(visible))
	for index, hint := range visible {
		drawn[index] = hint

		if typed != "" {
			drawn[index] = hint.WithMatchedPrefix(typed)
		}
	}

	h.redrawFrame(h.hintsFrame(drawn), "move the hints pointer")

	if h.hints.Context.SearchActive() {
		h.drawHintSearchInput()
	}
}

// holdsHintSelection reports whether a selected hint leaves the cursor where
// it is.
func (h *handlerState) holdsHintSelection() bool {
	sel := h.hintsSession()

	return sel != nil && !sel.CursorFollowSelection()
}

// holdHintSelection selects the hint at point without moving the cursor. The
// screen didn't change, so the labels stay and no scan runs. One draw clears
// the typed label, shows any hints a search hid and moves the pointer.
func (h *handlerState) holdHintSelection(point image.Point) {
	ctx := h.hints.Context
	ctx.SetSelectionPoint(point)

	setHintsErr := ctx.SetVisibleHints(ctx.SourceHints())
	if setHintsErr != nil {
		h.logger.Error("Failed to show all hints after a selection", zap.Error(setHintsErr))
	}

	h.cycleHintIndex = -1
	h.hintLabelSelectionPending = false

	h.publishSelect(point, "")
	h.resumeAutoRefreshIfIdle()
}
