package app_test

// Journeys for `hints --cursor-selection-mode hold`. A label selects its
// element and leaves the cursor alone, and the next action uses the selection.

import (
	"context"
	"image"
	"slices"
	"testing"

	"github.com/y3owk1n/neru/v2/internal/adapter/ipc"
	"github.com/y3owk1n/neru/v2/internal/config"
	"github.com/y3owk1n/neru/v2/internal/domain"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
	"github.com/y3owk1n/neru/v2/internal/domain/element"
	"github.com/y3owk1n/neru/v2/internal/ports"
)

const stepHintsHold = "hints --cursor-selection-mode hold"

// lastHintPointer is the pointer the last hints frame had.
func (m *simOverlayPort) lastHintPointer() ports.GridPointer {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.hintFrames) == 0 {
		return ports.GridPointer{}
	}

	return m.hintFrames[len(m.hintFrames)-1].Pointer
}

// openHoldHints opens hints with binding and parks the cursor away from every
// element.
func openHoldHints(t *testing.T, binding string, elements []*element.Element) *simHarness {
	t.Helper()

	cfg := simConfig()
	cfg.Hotkeys.Bindings[hintsHotkey] = []string{binding}

	sim := newSimHarness(t, cfg, elements)
	sim.cursor.moveTo(image.Pt(900, 900))
	sim.openHints()

	return sim
}

// waitHeld waits until the pointer is drawn at point.
func (h *simHarness) waitHeld(point image.Point) {
	h.t.Helper()

	h.waitFor("the pointer drawn on the selection", func() bool {
		return h.overlay.lastHintPointer() == ports.GridPointer{Visible: true, Position: point}
	})
}

func TestSimulation_HintsHold_Label(t *testing.T) {
	sim := openHoldHints(t, stepHintsHold, threeButtons(t))

	labels := sim.overlay.lastHintLabels()
	target := sim.overlay.lastHintCenter(t, labels[0])
	parked := sim.cursor.position()
	scans, draws := scanCount(sim), sim.overlay.hintDrawCount()
	events := subscribeEvents(t, sim)

	sim.typeLabel(labels[0])
	sim.waitHeld(target)
	events.expect(hintsSelection("", target))
	events.expectNone(postSelectionQuiet)

	if got := sim.cursor.position(); got != parked {
		t.Errorf("the label moved the cursor to %v, want it left at %v", got, parked)
	}

	if mode := sim.app.CurrentMode(); mode != domain.ModeHints {
		t.Errorf("mode = %v, want hints still open", mode)
	}

	if got := sim.overlay.lastHintLabels(); !slices.Equal(got, labels) {
		t.Errorf("labels after the selection = %v, want %v", got, labels)
	}

	if got := scanCount(sim); got != scans {
		t.Errorf("the selection ran %d scans, want none", got-scans)
	}

	// One draw for each key typed.
	if got := sim.overlay.hintDrawCount() - draws; got != len(labels[0]) {
		t.Errorf("the selection drew %d frames, want %d", got, len(labels[0]))
	}

	if resp := sim.leftClick(); !resp.Success {
		t.Fatalf("left_click failed: %s (%s)", resp.Message, resp.Code)
	}

	clicks := sim.ax.recordedClicks()
	if len(clicks) != 1 || clicks[0].point != target {
		t.Errorf("clicks = %+v, want one at the selection %v", clicks, target)
	}
}

func TestSimulation_HintsHold_SecondLabel(t *testing.T) {
	sim := openHoldHints(t, stepHintsHold, threeButtons(t))
	labels := sim.overlay.lastHintLabels()

	for _, label := range labels[:2] {
		sim.typeLabel(label)
		sim.waitHeld(sim.overlay.lastHintCenter(t, label))
	}
}

func TestSimulation_HintsHold_Refresh(t *testing.T) {
	sim := openHoldHints(t, stepHintsHold, threeButtons(t))

	label := sim.overlay.lastHintLabels()[0]
	target := sim.overlay.lastHintCenter(t, label)

	sim.typeLabel(label)
	sim.waitHeld(target)

	draws := sim.overlay.hintDrawCount()

	if resp := sim.action("refresh_hints"); !resp.Success {
		t.Fatalf("refresh_hints failed: %s (%s)", resp.Message, resp.Code)
	}

	sim.waitFor("the refresh drawn", func() bool { return sim.overlay.hintDrawCount() > draws })
	sim.waitHeld(target)

	sim.leftClick()

	if clicks := sim.ax.recordedClicks(); len(clicks) != 1 || clicks[0].point != target {
		t.Errorf("clicks = %+v, want one at the selection %v", clicks, target)
	}
}

// A refresh with the cursor on another display drops the selection, so a click
// goes to the cursor and not to the display the user left.
func TestSimulation_HintsHold_OtherDisplay(t *testing.T) {
	sim := openHoldHints(t, stepHintsHold, threeButtons(t))

	label := sim.overlay.lastHintLabels()[0]
	sim.typeLabel(label)
	sim.waitHeld(sim.overlay.lastHintCenter(t, label))

	sim.desktop.set([]simDisplay{
		{name: mainDisplayName, bounds: simScreen},
		{name: secondDisplayName, bounds: image.Rect(1920, 0, 3840, 1080)},
	})

	moved := image.Pt(2800, 800)
	sim.cursor.moveTo(moved)
	sim.ax.setElements([]*element.Element{
		simElement(t, "far", image.Rect(2000, 100, 2120, 140), "Far"),
	})

	draws := sim.overlay.hintDrawCount()
	sim.action("refresh_hints")
	sim.waitFor("the refresh drawn", func() bool { return sim.overlay.hintDrawCount() > draws })

	if pointer := sim.overlay.lastHintPointer(); pointer.Visible {
		t.Errorf("pointer = %+v on the other display, want none", pointer)
	}

	sim.leftClick()

	if clicks := sim.ax.recordedClicks(); len(clicks) != 1 || clicks[0].point != moved {
		t.Errorf("clicks = %+v, want one at the cursor %v", clicks, moved)
	}
}

// The --action runs on the label as it does in follow mode.
func TestSimulation_HintsHold_Action(t *testing.T) {
	sim := openHoldHints(t, stepHintsHold+" --action left_click", threeButtons(t))

	label := sim.overlay.lastHintLabels()[0]
	target := sim.overlay.lastHintCenter(t, label)

	sim.typeLabel(label)
	sim.waitMode(domain.ModeIdle)

	clicks := sim.ax.recordedClicks()
	if len(clicks) != 1 || clicks[0].action != action.TypeLeftClick || clicks[0].point != target {
		t.Errorf("clicks = %+v, want one left click at %v", clicks, target)
	}
}

// Gliding the cursor with a [hotkeys] chord drops the selection, so the click
// goes to the cursor.
func TestSimulation_HoldSelection_HotkeyGlide(t *testing.T) {
	const glideHotkey = "Primary+Shift+Right"

	cases := []struct {
		name   string
		open   string
		mode   domain.Mode
		choose func(sim *simHarness)
	}{
		{
			name: domain.ModeNameHints,
			open: stepHintsHold,
			mode: domain.ModeHints,
			choose: func(sim *simHarness) {
				sim.waitFor("hints drawn", func() bool {
					return len(sim.overlay.lastHintLabels()) > 0
				})
				sim.typeLabel(sim.overlay.lastHintLabels()[0])
			},
		},
		{
			name:   "recursive grid",
			open:   "recursive_grid --cursor-selection-mode hold",
			mode:   domain.ModeRecursiveGrid,
			choose: func(sim *simHarness) { sim.press("r") },
		},
		{
			name: "bisect",
			open: "bisect --cursor-selection-mode hold",
			mode: domain.ModeBisect,
			choose: func(sim *simHarness) {
				sim.press("l")
				sim.waitFor("the cut's selection drawn", func() bool {
					frame, _ := sim.overlay.lastBisectFrame()

					return frame.Pointer.Position == image.Pt(1440, 540)
				})
			},
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			cfg := simConfig()
			cfg.HeldRepeat.Enabled = true
			cfg.Hotkeys.Bindings[hintsHotkey] = []string{testCase.open}
			cfg.Hotkeys.Bindings[glideHotkey] = []string{config.CmdMoveMouseRight}

			sim := newSimHarness(t, cfg, threeButtons(t))
			parked := image.Pt(900, 900)
			sim.cursor.moveTo(parked)

			sim.pressHotkey(hintsHotkey)
			sim.waitMode(testCase.mode)
			testCase.choose(sim)

			sim.pressHotkey(glideHotkey)
			sim.waitFor("cursor glided right", func() bool {
				return sim.cursor.position().X > parked.X
			})
			sim.releaseHotkey(glideHotkey)

			if resp := sim.leftClick(); !resp.Success {
				t.Fatalf("left_click failed: %s (%s)", resp.Message, resp.Code)
			}

			clicks := sim.ax.recordedClicks()
			if len(clicks) != 1 || clicks[0].point.Y != parked.Y || clicks[0].point.X <= parked.X {
				t.Errorf("clicks = %+v, want one to the right of %v", clicks, parked)
			}
		})
	}
}

// A select_with entry runs with the cursor on the hint, as it does in follow
// mode. The click comes after hints close, so it can't use the selection.
func TestSimulation_HintsHold_SelectWith(t *testing.T) {
	cfg := simConfig()
	cfg.Hotkeys.Bindings[hintsHotkey] = []string{stepHintsHold}
	cfg.Hints.SelectWith = map[string]config.StringOrStringArray{
		selectWithCtrl: {stepIdle, stepLeftClick},
	}

	sim := newSimHarness(t, cfg, threeButtons(t))
	labels := sim.openHints()
	target := sim.overlay.lastHintCenter(t, labels[1])

	sim.typeLabel(labels[0])
	sim.waitHeld(sim.overlay.lastHintCenter(t, labels[0]))

	sim.typeLabelWith("Ctrl", labels[1])
	sim.waitFor("the entry clicked", func() bool { return len(sim.ax.recordedClicks()) == 1 })

	if click := sim.ax.recordedClicks()[0]; click.point != target {
		t.Errorf("clicked at %v, want the hint at %v", click.point, target)
	}
}

func TestSimulation_HintsHold_CycleHint(t *testing.T) {
	sim := openHoldHints(t, stepHintsHold, threeButtons(t))
	parked := sim.cursor.position()

	if resp := sim.action("cycle_hint"); !resp.Success {
		t.Fatalf("cycle_hint failed: %s (%s)", resp.Message, resp.Code)
	}

	sim.waitHeld(sim.overlay.lastHintCenter(t, sim.overlay.lastHintLabels()[0]))

	if got := sim.cursor.position(); got != parked {
		t.Errorf("cycle_hint moved the cursor to %v, want it left at %v", got, parked)
	}
}

func TestSimulation_HintsHold_Toggle(t *testing.T) {
	sim := openHoldHints(t, stepHintsHold, threeButtons(t))

	label := sim.overlay.lastHintLabels()[0]
	target := sim.overlay.lastHintCenter(t, label)

	sim.typeLabel(label)
	sim.waitHeld(target)

	resp := sim.app.HandleCommand(
		context.Background(),
		ipc.Command{Action: domain.CommandToggleCursorFollowSelection},
	)
	if !resp.Success {
		t.Fatalf("toggle failed: %s (%s)", resp.Message, resp.Code)
	}

	sim.waitFor("the cursor on the selection", func() bool {
		return sim.cursor.position() == target
	})
	sim.waitFor("the pointer gone", func() bool { return !sim.overlay.lastHintPointer().Visible })

	// Following again, an action uses the cursor and not the old selection.
	moved := image.Pt(700, 700)
	sim.cursor.moveTo(moved)
	sim.leftClick()

	if clicks := sim.ax.recordedClicks(); len(clicks) != 1 || clicks[0].point != moved {
		t.Errorf("clicks = %+v, want one at the cursor %v", clicks, moved)
	}
}

func TestSimulation_HintsHold_Reopen(t *testing.T) {
	sim := openHoldHints(t, stepHintsHold, threeButtons(t))

	label := sim.overlay.lastHintLabels()[0]
	sim.typeLabel(label)
	sim.waitHeld(sim.overlay.lastHintCenter(t, label))

	sim.press("Escape")
	sim.waitMode(domain.ModeIdle)

	draws := sim.overlay.hintDrawCount()

	sim.pressHotkey(hintsHotkey)
	sim.waitMode(domain.ModeHints)
	sim.waitFor("hints drawn again", func() bool { return sim.overlay.hintDrawCount() > draws })

	if pointer := sim.overlay.lastHintPointer(); pointer.Visible {
		t.Errorf("pointer = %+v after reopening, want none", pointer)
	}
}

// By default a label moves the cursor, and a click after the user moves away
// goes to the cursor.
func TestSimulation_HintsFollow_ClickAtCursor(t *testing.T) {
	sim := openHoldHints(t, "hints", threeButtons(t))

	label := sim.overlay.lastHintLabels()[0]
	target := sim.overlay.lastHintCenter(t, label)

	sim.typeLabel(label)
	sim.waitFor("the cursor on the hint", func() bool { return sim.cursor.position() == target })

	if pointer := sim.overlay.lastHintPointer(); pointer.Visible {
		t.Errorf("pointer = %+v, want none while the cursor follows", pointer)
	}

	moved := image.Pt(700, 700)
	sim.cursor.moveTo(moved)
	sim.leftClick()

	if clicks := sim.ax.recordedClicks(); len(clicks) != 1 || clicks[0].point != moved {
		t.Errorf("clicks = %+v, want one at the cursor %v", clicks, moved)
	}
}
