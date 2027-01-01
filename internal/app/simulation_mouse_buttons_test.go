package app_test

import (
	"sync"
	"testing"

	"github.com/y3owk1n/neru/v2/internal/adapter/ipc"
	"github.com/y3owk1n/neru/v2/internal/domain"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

const (
	leftClickAction  = string(action.NameLeftClick)
	rightClickAction = string(action.NameRightClick)
	toggleFlag       = "--toggle"

	heldLeft  = "left"
	heldRight = "right"
)

func checkHeldButtons(t *testing.T, sim *simHarness, mode, set string) {
	t.Helper()

	resp := sim.app.HandleCommand(t.Context(), ipc.Command{Action: domain.CommandStatus})

	status, ok := resp.Data.(ipc.StatusData)
	if !resp.Success || !ok || status.Mode != mode || status.HeldMouseButtons != set {
		t.Fatalf("status = %q/%q, want %q/%q", status.Mode, status.HeldMouseButtons, mode, set)
	}
}

// A status read racing a switch must never pair one mode with the next
// mode's hold. Both ways of switching release the previous button.
func TestSimulation_HeldMouseButtonsStatusRace(t *testing.T) {
	sim := newSimHarness(t, simConfig(), nil)
	done := make(chan struct{})
	heldByMode := map[string]string{
		domain.ModeNameScroll:        heldLeft,
		domain.ModeNameRecursiveGrid: heldRight,
	}

	var reads sync.WaitGroup

	reads.Go(func() {
		for {
			resp := sim.app.HandleCommand(t.Context(), ipc.Command{Action: domain.CommandStatus})

			status, ok := resp.Data.(ipc.StatusData)
			if !resp.Success || !ok ||
				(status.HeldMouseButtons != "" && status.HeldMouseButtons != heldByMode[status.Mode]) {
				t.Errorf("inconsistent status for %q/%q", status.Mode, status.HeldMouseButtons)

				return
			}

			select {
			case <-done:
				return
			default:
			}
		}
	})
	defer reads.Wait()
	defer close(done)

	for range 20 {
		for _, step := range []struct {
			mode   domain.Mode
			button string
		}{
			{domain.ModeScroll, leftClickAction},
			{domain.ModeRecursiveGrid, rightClickAction},
		} {
			err := sim.app.ActivateMode(step.mode)
			if err != nil {
				t.Fatal(err)
			}

			if resp := sim.action(step.button, toggleFlag); !resp.Success {
				t.Fatal(resp.Message)
			}

			mode := domain.ModeString(step.mode)
			checkHeldButtons(t, sim, mode, heldByMode[mode])
		}
	}
}
