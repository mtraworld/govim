package modes

import (
	"image"
	"slices"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/domain"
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

	if !h.hintsFrameOnScreen {
		h.raisedHints = nil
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

// hintsFrame is the frame for hints, raised ones on top, with the pointer drawn
// in the same pass.
func (h *handlerState) hintsFrame(hints []*domainHint.Interface) ports.HintsFrame {
	h.hintsPointer = h.sessionPointer(h.hintsSession())

	if len(h.raisedHints) > 0 {
		hints = slices.Clone(hints)
		slices.SortStableFunc(hints, func(a, b *domainHint.Interface) int {
			return h.raisedHints[a.Label()] - h.raisedHints[b.Label()]
		})
	}

	return ports.HintsFrame{Screen: h.screenBounds, Hints: hints, Pointer: h.hintsPointer}
}

// refreshHintsVirtualPointer redraws the labels when the pointer they were
// drawn with changed. Every move_mouse step comes through here, so an
// unchanged pointer must draw nothing.
func (h *handlerState) refreshHintsVirtualPointer() {
	if !h.hintsFrameOnScreen || h.sessionPointer(h.hintsSession()) == h.hintsPointer {
		return
	}

	h.redrawHints("move the hints pointer")
}

// raiseHints draws covered labels on top. Where several overlap, the one
// raised longest ago comes first. Caller must hold h.mu.
func (h *handlerState) raiseHints() error {
	if h.appState.CurrentMode() != domain.ModeHints {
		return derrors.New(derrors.CodeInvalidInput, "raise_hints requires hints mode")
	}

	if h.hints == nil || h.hints.Context == nil || h.hints.Context.Manager() == nil {
		return derrors.New(derrors.CodeActionFailed, "hints component not available")
	}

	if !h.hintsFrameOnScreen {
		return nil
	}

	frame := h.hintsFrame(h.hints.Context.Manager().FilteredHints())

	covered := h.overlayPort.CoveredHints(frame)
	if len(covered) == 0 {
		return nil
	}

	if h.raisedHints == nil {
		h.raisedHints = make(map[string]int)
	}

	h.raiseCount++
	for _, index := range covered {
		h.raisedHints[frame.Hints[index].Label()] = h.raiseCount
	}

	h.redrawHints("raise covered hints")

	return nil
}

// redrawHints redraws the visible labels with the typed prefix, and the search
// input over them.
func (h *handlerState) redrawHints(operation string) {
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

	h.redrawFrame(h.hintsFrame(drawn), operation)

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
