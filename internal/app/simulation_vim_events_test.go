package app_test

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/y3owk1n/neru/v2/internal/adapter/ipc"
	"github.com/y3owk1n/neru/v2/internal/config"
	"github.com/y3owk1n/neru/v2/internal/domain"
	"github.com/y3owk1n/neru/v2/internal/domain/event"
	"github.com/y3owk1n/neru/v2/internal/domain/keyvocab"
)

const (
	vimStateNormal = "normal"
	vimStateVisual = "visual"
)

func vimEntered() event.Event {
	return event.Event{Name: event.ModeEnter, Mode: domain.ModeNameVim, VimState: vimStateNormal}
}

func vimChanged(state string) event.Event {
	return event.Event{Name: event.VimStateChange, Mode: domain.ModeNameVim, VimState: state}
}

func checkVimStatus(t *testing.T, sim *simHarness, mode, state string) {
	t.Helper()

	resp := sim.app.HandleCommand(t.Context(), ipc.Command{Action: domain.CommandStatus})

	status, ok := resp.Data.(ipc.StatusData)
	if !resp.Success || !ok || status.Mode != mode || status.VimState != state {
		t.Fatalf("status = %q/%q, want %q/%q", status.Mode, status.VimState, mode, state)
	}
}

func TestSimulation_VimStateChanges(t *testing.T) {
	sim := vimHarness(t, vimThreeWords)
	events := subscribeEvents(t, sim)
	sim.pressHotkey(vimHotkey)
	events.expect(vimEntered())
	checkVimStatus(t, sim, domain.ModeNameVim, vimStateNormal)

	sim.press("l", "h", "d")
	checkVimStatus(t, sim, domain.ModeNameVim, vimStateNormal)

	if frame, ok := sim.overlay.lastVimFrame(); !ok || frame.Status.Mode != "PENDING" {
		t.Fatalf("chip = %q, want PENDING", frame.Status.Mode)
	}

	for _, step := range []struct {
		keys       []string
		want, chip string
	}{
		{[]string{keyvocab.KeyEscape, "v", "l"}, vimStateVisual, "VISUAL"},
		{[]string{"shift+v"}, "visual_line", "V-LINE"},
		{[]string{"Ctrl+v", "h"}, "visual_block", "V-BLOCK"},
		{[]string{keyvocab.KeyEscape}, vimStateNormal, vimNormalMode},
		{[]string{"/", "e", "x"}, "command", "COMMAND"},
		{[]string{keyvocab.KeyEscape}, vimStateNormal, vimNormalMode},
		{[]string{"s"}, "jump", "JUMP"},
		{[]string{"Ctrl+c"}, vimStateNormal, vimNormalMode},
		{[]string{"Shift+r"}, "replace", vimNormalMode},
		{[]string{keyvocab.KeyEscape}, vimStateNormal, vimNormalMode},
		{[]string{"i", "a", "b"}, "insert", vimInsertMode},
		{[]string{keyvocab.KeyEscape}, vimStateNormal, vimNormalMode},
	} {
		sim.press(step.keys...)
		events.expect(vimChanged(step.want))
		checkVimStatus(t, sim, domain.ModeNameVim, step.want)

		frame, ok := sim.overlay.lastVimFrame()
		if !ok || frame.Status.Mode != step.chip {
			t.Fatalf("chip = %s, want %s", frame.Status.Mode, step.chip)
		}
	}

	sim.press(keyvocab.KeyEscape)
	events.expect(modeExit(domain.ModeNameVim, event.ExitCancelled))
	checkVimStatus(t, sim, "idle", "")
}

func TestSimulation_VimStateSwitch(t *testing.T) {
	sim := vimHarness(t, vimThreeWords)
	events := subscribeEvents(t, sim)

	sim.pressHotkey(scrollHotkey)
	sim.waitMode(domain.ModeScroll)
	sim.pressHotkey(vimHotkey)
	events.expect(modeEnter("scroll"), modeExit("scroll", event.ExitSwitched), vimEntered())
	sim.press("v")

	err := sim.app.ActivateMode(domain.ModeVim)
	if err != nil {
		t.Fatal(err)
	}

	events.expect(vimChanged(vimStateVisual), vimChanged(vimStateNormal))
	sim.press("v")
	sim.pressHotkey(scrollHotkey)
	events.expect(
		vimChanged(vimStateVisual),
		modeExit(domain.ModeNameVim, event.ExitSwitched),
		modeEnter("scroll"),
	)
	checkVimStatus(t, sim, "scroll", "")

	sim.pressHotkey(vimHotkey)
	events.expect(modeExit("scroll", event.ExitSwitched), vimEntered())
	sim.press("v")
	sim.app.SetEnabled(false)
	events.expect(
		vimChanged(vimStateVisual),
		modeExit(domain.ModeNameVim, event.ExitCancelled),
		event.Event{Name: event.Disable},
	)
	checkVimStatus(t, sim, "idle", "")
}

func TestSimulation_VimStateMapping(t *testing.T) {
	normal := map[string]string{"x": "<Plug>(read-screen)i"}
	sim := vimKeymapHarness(t, normal, vimThreeWords, func(cfg *config.Config) {
		cfg.Vim.Keymaps.Visual = map[string]string{"x": "<Esc><Plug>(read-screen)<Plug>(jump)"}
	})
	events := subscribeEvents(t, sim)
	sim.pressHotkey(vimHotkey)
	events.expect(vimEntered())

	// The read runs in normal mode, but the mapping ends in jump.
	sim.press("v", "x")
	events.expect(vimChanged(vimStateVisual), vimChanged("jump"))
	checkVimStatus(t, sim, domain.ModeNameVim, "jump")

	// The machine is in insert before the first key reaches the app.
	sim.press(keyvocab.KeyEscape, "x")
	checkVimStatus(t, sim, domain.ModeNameVim, "insert")
	sim.press("a", keyvocab.KeyEscape)
	events.expect(vimChanged(vimStateNormal), vimChanged("insert"), vimChanged(vimStateNormal))
}

// A status read racing a switch must get all its mode fields from one session.
func TestSimulation_VimStateStatusRace(t *testing.T) {
	sim := vimHarness(t, vimThreeWords)
	done := make(chan struct{})

	var reads sync.WaitGroup

	reads.Go(func() {
		for {
			resp := sim.app.HandleCommand(t.Context(), ipc.Command{Action: domain.CommandStatus})

			status, ok := resp.Data.(ipc.StatusData)

			inVim := status.Mode == domain.ModeNameVim
			if !resp.Success || !ok || inVim != (status.VimState != "") ||
				inVim != (status.CursorFollowSelection != nil) {
				t.Errorf("inconsistent status for %q/%q", status.Mode, status.VimState)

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
		err := sim.app.ActivateMode(domain.ModeVim)
		if err != nil {
			t.Fatal(err)
		}

		sim.press("v", "Ctrl+v")

		err = sim.app.ActivateMode(domain.ModeScroll)
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestSimulation_VimStateTimeout(t *testing.T) {
	sim := vimKeymapHarness(t, map[string]string{"vv": "w"}, vimThreeWords)
	events := subscribeEvents(t, sim)
	sim.pressHotkey(vimHotkey)
	events.expect(vimEntered())
	sim.press("v")
	checkVimStatus(t, sim, domain.ModeNameVim, vimStateNormal)
	events.expect(vimChanged(vimStateVisual))
	checkVimStatus(t, sim, domain.ModeNameVim, vimStateVisual)
}

func TestSimulation_VimStateHook(t *testing.T) {
	out := filepath.Join(t.TempDir(), "state")
	t.Setenv("NERU_TEST_OUT", out)
	sim := vimKeymapHarness(t, nil, vimThreeWords, func(cfg *config.Config) {
		useRecordShell(t, cfg)
		cfg.Hooks.OnVimStateChange = config.StringOrStringArray{
			recordEnvStep("NERU_VIM_STATE", "NERU_TEST_OUT"),
		}
	})

	sim.pressHotkey(vimHotkey)
	sim.waitMode(domain.ModeVim)
	sim.press("v")
	sim.waitFor("hook recorded the visual state", func() bool {
		got, readErr := os.ReadFile(out)
		return readErr == nil && string(got) == vimStateVisual
	})
}

// A status bar starting mid-selection sees the current state, then changes.
func TestSimulation_VimStateWatch(t *testing.T) {
	sim := vimHarness(t, vimThreeWords)
	sim.pressHotkey(vimHotkey)
	sim.waitMode(domain.ModeVim)
	sim.press("v")

	ctx, cancel := context.WithTimeout(t.Context(), simWaitHeadroom)
	defer cancel()

	cmd := ipc.Command{Action: domain.CommandWatch, Args: []string{"--event=vim_state_change"}}

	var lines []ipc.WatchLine

	err := sim.app.Watch(ctx, cmd, func(value any) error {
		line, ok := value.(ipc.WatchLine)
		if !ok {
			t.Fatalf("watch returned %T", value)
		}

		lines = append(lines, line)
		if len(lines) == 1 {
			sim.press("Ctrl+v")
		} else {
			cancel()
		}

		return nil
	})
	if err != nil || len(lines) != 2 {
		t.Fatalf("watch returned %d lines, want a snapshot and a change: %v", len(lines), err)
	}

	status := lines[0].Status
	if status == nil || status.Mode != domain.ModeNameVim || status.VimState != vimStateVisual {
		t.Fatal("watch did not start in visual mode")
	}

	change := lines[1]
	if change.Event != "vim_state_change" || change.Mode != domain.ModeNameVim ||
		change.VimState != "visual_block" {
		t.Fatalf("watch reported %q for %q/%q", change.Event, change.Mode, change.VimState)
	}
}
