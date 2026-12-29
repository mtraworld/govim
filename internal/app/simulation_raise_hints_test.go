package app_test

import (
	"image"
	"slices"
	"testing"

	"github.com/y3owk1n/neru/v2/internal/domain"
	"github.com/y3owk1n/neru/v2/internal/domain/element"
)

// overlappingColumn is five buttons 10 px apart, so each label covers the one
// above it.
func overlappingColumn(t *testing.T) []*element.Element {
	t.Helper()

	buttons := make([]*element.Element, 5)
	for index := range buttons {
		top := 100 + 10*index
		name := string(rune('a' + index))
		buttons[index] = simElement(t, name, image.Rect(100, top, 200, top+10), name)
	}

	return buttons
}

func (s *simHarness) raiseHints(t *testing.T) []string {
	t.Helper()

	if resp := s.action("raise_hints"); !resp.Success {
		t.Fatalf("raise_hints failed: %s (%s)", resp.Message, resp.Code)
	}

	return s.overlay.lastHintLabels()
}

func TestSimulation_RaiseHints(t *testing.T) {
	cfg := simConfig()
	// Two characters, so every label is long and typing narrows.
	cfg.Hints.HintCharacters = "as"

	sim := newSimHarness(t, cfg, overlappingColumn(t))
	cursor := sim.cursor.position()
	labels := sim.openHints()

	for run, order := range [][]int{{1, 3, 4, 0, 2}, {4, 0, 2, 1, 3}, {1, 3, 0, 2, 4}} {
		want := make([]string, len(order))
		for position, index := range order {
			want[position] = labels[index]
		}

		if got := sim.raiseHints(t); !slices.Equal(got, want) {
			t.Fatalf("run %d drew %v, want %v", run+1, got, want)
		}
	}

	if got := sim.cursor.position(); got != cursor {
		t.Errorf("raise_hints moved the cursor to %v from %v", got, cursor)
	}

	// Typing keeps the raised order.
	raised := sim.overlay.lastHintLabels()
	typed := labels[0][:1]

	sim.press(typed)

	narrowed := slices.DeleteFunc(slices.Clone(raised), func(label string) bool {
		return label[:1] != typed
	})
	sim.waitFor("the raised order kept after a key", func() bool {
		return slices.Equal(sim.overlay.lastHintLabels(), narrowed)
	})

	// A rescan starts over.
	sim.action("refresh_hints")
	sim.waitFor("the first order after a rescan", func() bool {
		return slices.Equal(sim.overlay.lastHintLabels(), labels)
	})
}

func TestSimulation_RaiseHintsNoneCovered(t *testing.T) {
	sim := newSimHarness(t, simConfig(), threeButtons(t))

	if resp := sim.action("raise_hints"); resp.Success {
		t.Fatalf("raise_hints outside hints mode succeeded: %s", resp.Message)
	}

	labels := sim.openHints()
	draws := sim.overlay.hintDrawCount()

	if got := sim.raiseHints(
		t,
	); !slices.Equal(got, labels) ||
		sim.overlay.hintDrawCount() != draws {
		t.Errorf("raise_hints redrew %v, want %v left alone", got, labels)
	}

	if mode := sim.app.CurrentMode(); mode != domain.ModeHints {
		t.Errorf("raise_hints left hints for %v", mode)
	}
}
