package app_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/y3owk1n/neru/v2/internal/adapter/ipc"
	"github.com/y3owk1n/neru/v2/internal/config"
	"github.com/y3owk1n/neru/v2/internal/domain"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
	"github.com/y3owk1n/neru/v2/internal/domain/event"
	"github.com/y3owk1n/neru/v2/internal/domain/keyvocab"
)

const (
	leftClickAction   = string(action.NameLeftClick)
	middleClickAction = string(action.NameMiddleClick)
	rightClickAction  = string(action.NameRightClick)
	toggleFlag        = "--toggle"
	stateFlag         = "--state"

	heldLeft      = "left"
	heldRight     = "right"
	heldLeftRight = "left,right"
)

func heldButtons(set string) event.Event {
	return event.Event{Name: event.HeldMouseButtons, HeldMouseButtons: set}
}

func checkHeldButtons(t *testing.T, sim *simHarness, mode, set string) {
	t.Helper()

	resp := sim.app.HandleCommand(t.Context(), ipc.Command{Action: domain.CommandStatus})

	status, ok := resp.Data.(ipc.StatusData)
	if !resp.Success || !ok || status.Mode != mode || status.HeldMouseButtons != set {
		t.Fatalf("status = %q/%q, want %q/%q", status.Mode, status.HeldMouseButtons, mode, set)
	}
}

func TestSimulation_HeldMouseButtons(t *testing.T) {
	cfg := simConfig()
	for _, bindings := range []map[string]config.StringOrStringArray{
		cfg.RecursiveGrid.Hotkeys, cfg.Scroll.Hotkeys,
	} {
		bindings["v"] = config.StringOrStringArray{"action left_click --toggle"}
		bindings["["] = config.StringOrStringArray{"action middle_click --toggle"}
		bindings["]"] = config.StringOrStringArray{"action right_click --toggle"}
	}

	sim := newSimHarness(t, cfg, nil)
	events := subscribeEvents(t, sim)
	sim.pressHotkey(recursiveGridHotkey)
	events.expect(modeEnter(domain.ModeNameRecursiveGrid))

	for _, step := range []struct{ key, set string }{
		{"[", "middle"},
		{"v", "left,middle"},
		{"]", "left,right,middle"},
		{"[", heldLeftRight},
		{"v", heldRight},
		{"]", ""},
		{"v", heldLeft},
	} {
		sim.press(step.key)
		events.expect(heldButtons(step.set))
		checkHeldButtons(t, sim, domain.ModeNameRecursiveGrid, step.set)
	}

	sim.pressHotkey(scrollHotkey)
	events.expect(heldButtons(""), modeExit(domain.ModeNameRecursiveGrid, event.ExitSwitched),
		modeEnter(domain.ModeNameScroll))
	checkHeldButtons(t, sim, domain.ModeNameScroll, "")

	sim.press("]")
	events.expect(heldButtons(heldRight))
	sim.press("[")
	events.expect(heldButtons("right,middle"))
	sim.press(keyvocab.KeyEscape)
	events.expect(heldButtons(""), modeExit(domain.ModeNameScroll, event.ExitCancelled))
	checkHeldButtons(t, sim, "idle", "")

	sim.pressHotkey(scrollHotkey)
	events.expect(modeEnter(domain.ModeNameScroll))
	sim.press("v")
	events.expect(heldButtons(heldLeft))
	sim.app.SetEnabled(false)
	events.expect(heldButtons(""), modeExit(domain.ModeNameScroll, event.ExitCancelled),
		event.Event{Name: event.Disable})
	checkHeldButtons(t, sim, "idle", "")
}

func TestSimulation_HeldMouseButtonActions(t *testing.T) {
	sim := newSimHarness(t, simConfig(), nil)
	events := subscribeEvents(t, sim)

	previous := ""
	for _, step := range []struct {
		args []string
		want string
	}{
		{[]string{leftClickAction}, ""},
		{[]string{middleClickAction}, ""},
		{[]string{rightClickAction}, ""},
		{[]string{leftClickAction, stateFlag, "down"}, heldLeft},
		{[]string{leftClickAction, stateFlag, "down"}, heldLeft},
		{[]string{rightClickAction, toggleFlag}, heldLeftRight},
		{[]string{leftClickAction}, ""},
		{[]string{middleClickAction, toggleFlag}, "middle"},
		{[]string{rightClickAction}, ""},
		{[]string{rightClickAction, toggleFlag}, heldRight},
		{[]string{"scroll_down"}, ""},
		{[]string{rightClickAction, stateFlag, "up"}, ""},
	} {
		if resp := sim.action(step.args...); !resp.Success {
			t.Fatalf("action %v: %s", step.args, resp.Message)
		}

		if step.want != previous {
			events.expect(heldButtons(step.want))
			previous = step.want
		}

		checkHeldButtons(t, sim, "idle", step.want)

		if len(events.events) != 0 {
			t.Fatalf("action %v published an extra event", step.args)
		}
	}
}

func TestSimulation_HeldMouseButtonsHook(t *testing.T) {
	recorded := filepath.Join(t.TempDir(), "buttons")
	t.Setenv("NERU_TEST_OUT", recorded)

	cfg := simConfig()
	useRecordShell(t, cfg)
	cfg.Hooks.OnHeldMouseButtons = config.StringOrStringArray{
		recordEnvStep("NERU_HELD_MOUSE_BUTTONS", "NERU_TEST_OUT"),
	}

	sim := newSimHarness(t, cfg, nil)

	if resp := sim.action(leftClickAction, toggleFlag); !resp.Success {
		t.Fatal(resp.Message)
	}

	sim.waitFor("hook recorded the held button", func() bool {
		got, err := os.ReadFile(recorded)

		return err == nil && string(got) == heldLeft
	})
}

func TestSimulation_ConcurrentMouseToggles(t *testing.T) {
	sim := newSimHarness(t, simConfig(), nil)
	events := subscribeEvents(t, sim)

	var calls sync.WaitGroup

	const pairs = 16
	for range 2 * pairs {
		calls.Go(func() {
			if resp := sim.action(leftClickAction, toggleFlag); !resp.Success {
				t.Error(resp.Message)
			}
		})
	}

	calls.Wait()

	for range pairs {
		events.expect(heldButtons(heldLeft), heldButtons(""))
	}

	checkHeldButtons(t, sim, "idle", "")
}
