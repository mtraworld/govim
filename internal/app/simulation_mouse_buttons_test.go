package app_test

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/y3owk1n/neru/v2/internal/adapter/ipc"
	"github.com/y3owk1n/neru/v2/internal/config"
	"github.com/y3owk1n/neru/v2/internal/derrors"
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

func TestSimulation_HeldMouseButtonRetry(t *testing.T) {
	sim := newSimHarness(t, simConfig(), nil)
	events := subscribeEvents(t, sim)

	if resp := sim.action(leftClickAction, toggleFlag); !resp.Success {
		t.Fatal(resp.Message)
	}

	events.expect(heldButtons(heldLeft))
	sim.ax.failClicks(derrors.New(derrors.CodeActionFailed, "release refused"))

	if resp := sim.action(leftClickAction, toggleFlag); resp.Success {
		t.Fatal("failed release reported success")
	}

	checkHeldButtons(t, sim, "idle", heldLeft)

	if len(events.events) != 0 {
		t.Fatal("failed release published an event")
	}

	sim.ax.failClicks(nil)

	if resp := sim.action(leftClickAction, toggleFlag); !resp.Success {
		t.Fatal(resp.Message)
	}

	events.expect(heldButtons(""))
	checkHeldButtons(t, sim, "idle", "")
}

func TestSimulation_HeldMouseButtonsHook(t *testing.T) {
	out := filepath.Join(t.TempDir(), "buttons")
	t.Setenv("NERU_TEST_OUT", out)

	cfg := simConfig()
	useRecordShell(t, cfg)
	cfg.Hooks.OnHeldMouseButtons = config.StringOrStringArray{
		recordEnvStep("NERU_HELD_MOUSE_BUTTONS", "NERU_TEST_OUT"),
	}
	sim := newSimHarness(t, cfg, nil)
	events := subscribeEvents(t, sim)

	for _, step := range []struct{ button, want string }{
		{leftClickAction, heldLeft},
		{middleClickAction, "left,middle"},
		{middleClickAction, heldLeft},
		{leftClickAction, ""},
	} {
		if resp := sim.action(step.button, toggleFlag); !resp.Success {
			t.Fatal(resp.Message)
		}

		events.expect(heldButtons(step.want))
		sim.waitFor("held button hook finished", func() bool {
			return sim.app.HookFinished(event.HeldMouseButtons, events.seq)
		})

		got, err := os.ReadFile(out)
		if err != nil || string(got) != step.want {
			t.Fatalf("hook recorded %q (%v), want %q", got, err, step.want)
		}
	}
}

// Overflow a filtered watch during its first write, then reconnect in the
// same drag. Each snapshot replaces the full set, even without a mode.
func TestSimulation_HeldMouseButtonsWatch(t *testing.T) {
	sim := newSimHarness(t, simConfig(), nil)
	if resp := sim.action(leftClickAction, toggleFlag); !resp.Success {
		t.Fatal(resp.Message)
	}

	watch := func(start, wantEvent string, change func()) ipc.WatchLine {
		t.Helper()

		ctx, cancel := context.WithTimeout(t.Context(), simWaitHeadroom)
		defer cancel()

		cmd := ipc.Command{
			Action: domain.CommandWatch,
			Args:   []string{"--event=held_mouse_buttons"},
		}

		var first, next ipc.WatchLine

		err := sim.app.Watch(ctx, cmd, func(value any) error {
			line, ok := value.(ipc.WatchLine)
			if !ok {
				t.Fatalf("watch returned %T", value)
			}

			if first.Status == nil {
				if line.Event != "snapshot" || line.Status == nil ||
					line.Status.HeldMouseButtons != start {
					t.Fatalf("opening line = %+v, want snapshot with %q", line, start)
				}

				first = line

				change()
			} else if line.Event == wantEvent {
				next = line

				cancel()
			}

			return nil
		})
		if err != nil || next.Seq <= first.Seq {
			t.Fatalf("watch after %d returned %+v, %v", first.Seq, next, err)
		}

		return next
	}

	resync := watch(heldLeft, "snapshot", func() {
		for range 129 {
			if resp := sim.action(rightClickAction, toggleFlag); !resp.Success {
				t.Fatal(resp.Message)
			}
		}
	})
	if resync.Dropped == 0 || resync.Status == nil ||
		resync.Status.HeldMouseButtons != heldLeftRight {
		t.Fatalf("resync = %+v, want both buttons", resync)
	}

	release := watch(heldLeftRight, "held_mouse_buttons", func() {
		if resp := sim.action("scroll_down"); !resp.Success {
			t.Fatal(resp.Message)
		}
	})
	if release.Event != string(event.HeldMouseButtons) || release.HeldMouseButtons == nil ||
		*release.HeldMouseButtons != "" {
		t.Fatalf("release = %+v, want explicit empty set", release)
	}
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
