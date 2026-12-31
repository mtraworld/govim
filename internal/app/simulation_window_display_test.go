package app_test

import (
	"context"
	"image"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/y3owk1n/neru/v2/internal/adapter/ipc"
	"github.com/y3owk1n/neru/v2/internal/config"
	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/domain"
	"github.com/y3owk1n/neru/v2/internal/domain/element"
	"github.com/y3owk1n/neru/v2/internal/ports"
)

// The pointer rests on the main display and the focused window is on the
// second one (#2346).
var (
	windowDisplay   = image.Rect(1920, 0, 3840, 1080)
	windowElsewhere = image.Rect(2200, 100, 3000, 700)
	pointerAtRest   = image.Pt(700, 300)
)

// newWindowElsewhereSim opens that desktop with globalToggleChord bound to
// binding.
func newWindowElsewhereSim(
	t *testing.T,
	cfg *config.Config,
	binding string,
	elements []*element.Element,
) *simHarness {
	t.Helper()

	cfg.Hotkeys.Bindings[globalToggleChord] = []string{binding}
	cfg.Hotkeys.Bindings[moveMonitorHotkey] = []string{moveMonitorBinding}

	sim := newSimHarnessWithDisplays(t, cfg, elements, []simDisplay{
		{name: mainDisplayName, bounds: simScreen},
		{name: secondDisplayName, bounds: windowDisplay},
	})
	sim.desktop.focusWindow(windowElsewhere)
	sim.cursor.moveTo(pointerAtRest)

	return sim
}

// drawnRegion is the region the open grid mode covers, in global coordinates.
func (h *simHarness) drawnRegion(mode domain.Mode) image.Rectangle {
	h.t.Helper()

	var region image.Rectangle

	h.waitFor("the mode drawn", func() bool {
		grid := h.overlay.lastGrid()

		if mode == domain.ModeGrid && grid != nil {
			for _, cell := range grid.AllCells() {
				region = region.Union(cell.Bounds())
			}
		}

		if mode == domain.ModeRecursiveGrid {
			region, _ = h.overlay.lastRecursiveGridBounds()
		}

		if mode == domain.ModeBisect {
			frame, _ := h.overlay.lastBisectFrame()
			region = frame.Bounds
		}

		return !region.Empty()
	})

	return region.Add(h.overlay.screen().Min)
}

// A mode opened again over a window that moved without resizing follows it.
func TestSimulation_WindowDisplay_SameSizeMoved(t *testing.T) {
	for _, mode := range []domain.Mode{
		domain.ModeGrid, domain.ModeRecursiveGrid, domain.ModeBisect,
	} {
		t.Run(domain.ModeString(mode), func(t *testing.T) {
			sim := newWindowElsewhereSim(t, simConfig(),
				domain.ModeString(mode)+" --capture-scope window --cursor-selection-mode hold", nil)

			for _, window := range []image.Rectangle{
				windowElsewhere,
				windowElsewhere.Add(image.Pt(300, 200)),
				windowElsewhere.Sub(image.Pt(1900, 0)),
			} {
				sim.desktop.focusWindow(window)
				sim.pressHotkey(globalToggleChord)
				sim.waitMode(mode)
				sim.waitFor("the mode over "+window.String(), func() bool {
					return sim.drawnRegion(mode) == window
				})
				sim.press("Escape")
				sim.waitMode(domain.ModeIdle)
			}
		})
	}
}

// The window scope opens on the focused window's display, stays there while
// the indicator poller watches the pointer, and never moves the pointer.
func TestSimulation_WindowDisplay_Grids(t *testing.T) {
	const hold = " --cursor-selection-mode hold"

	cases := []struct {
		name   string
		open   string
		mode   domain.Mode
		screen image.Rectangle
		region image.Rectangle
	}{
		{
			stepGrid, "grid --capture-scope window" + hold, domain.ModeGrid,
			windowDisplay, windowElsewhere,
		},
		{
			"recursive grid", "recursive_grid --capture-scope window" + hold,
			domain.ModeRecursiveGrid, windowDisplay, windowElsewhere,
		},
		{
			domain.ModeNameBisect, "bisect --capture-scope window" + hold, domain.ModeBisect,
			windowDisplay, windowElsewhere,
		},
		{
			"grid over the window's display", "grid --capture-scope focused_screen" + hold,
			domain.ModeGrid, windowDisplay, windowDisplay,
		},
		{
			"recursive grid over the window's display",
			"recursive_grid --capture-scope focused_screen" + hold,
			domain.ModeRecursiveGrid, windowDisplay, windowDisplay,
		},
		{
			"bisect over the window's display", "bisect --capture-scope focused_screen" + hold,
			domain.ModeBisect, windowDisplay, windowDisplay,
		},
		{
			"the screen scope stays with the pointer", "recursive_grid" + hold,
			domain.ModeRecursiveGrid, simScreen, simScreen,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			sim := newWindowElsewhereSim(t, simConfig(), testCase.open, nil)

			sim.pressHotkey(globalToggleChord)
			sim.waitMode(testCase.mode)

			if got := sim.drawnRegion(testCase.mode); got != testCase.region {
				t.Errorf("region = %v, want %v", got, testCase.region)
			}

			sim.never(postSelectionQuiet, "the mode left its display or the pointer moved",
				func() bool {
					return sim.overlay.screen() != testCase.screen ||
						sim.cursor.position() != pointerAtRest
				})

			sim.press("Escape")
			sim.waitMode(domain.ModeIdle)

			if got := sim.cursor.position(); got != pointerAtRest {
				t.Errorf("cursor = %v after Esc, want it left at %v", got, pointerAtRest)
			}
		})
	}
}

// A pointer moved by hand to another display leaves an open grid where it is,
// and the next key still selects on the grid's display.
func TestSimulation_WindowDisplay_PointerLeaves(t *testing.T) {
	sim := newWindowElsewhereSim(t, simConfig(), "recursive_grid", nil)

	sim.pressHotkey(globalToggleChord)
	sim.waitMode(domain.ModeRecursiveGrid)
	sim.drawnRegion(domain.ModeRecursiveGrid)

	sim.cursor.moveTo(image.Pt(2500, 500))
	sim.never(postSelectionQuiet, "the grid followed the pointer", func() bool {
		return sim.overlay.screen() != simScreen
	})

	sim.press("r")
	sim.waitFor("the selection on the grid's display", func() bool {
		return sim.cursor.position().In(simScreen)
	})
}

// move_monitor takes an open mode along, and a repeat or a display change
// afterwards doesn't send it back to the focused window.
func TestSimulation_WindowDisplay_MonitorMove(t *testing.T) {
	displays := []simDisplay{
		{name: mainDisplayName, bounds: simScreen},
		{name: secondDisplayName, bounds: windowDisplay},
	}

	for _, mode := range []domain.Mode{
		domain.ModeGrid, domain.ModeRecursiveGrid, domain.ModeBisect,
	} {
		t.Run(domain.ModeString(mode), func(t *testing.T) {
			sim := newWindowElsewhereSim(
				t, simConfig(), domain.ModeString(mode)+" --capture-scope window", nil,
			)

			sim.pressHotkey(globalToggleChord)
			sim.waitMode(mode)
			sim.drawnRegion(mode)

			// Next is counted from the mode's display, not the pointer's.
			sim.cursor.moveTo(pointerAtRest)

			sim.pressHotkey(moveMonitorHotkey)
			sim.waitFor("the mode on the main display", func() bool {
				return sim.overlay.screen() == simScreen
			})

			if got := sim.drawnRegion(mode); got != simScreen {
				t.Errorf("region after the move = %v, want %v", got, simScreen)
			}

			sim.changeScreen(displays...)

			if got := sim.overlay.screen(); got != simScreen {
				t.Errorf("a display change moved the mode to %v", got)
			}
		})
	}
}

// A display change keeps a window scoped mode on the window.
func TestSimulation_WindowDisplay_ScreenChange(t *testing.T) {
	for _, mode := range []domain.Mode{
		domain.ModeGrid, domain.ModeRecursiveGrid, domain.ModeBisect,
	} {
		t.Run(domain.ModeString(mode), func(t *testing.T) {
			sim := newWindowElsewhereSim(t, simConfig(),
				domain.ModeString(mode)+" --capture-scope window --cursor-selection-mode hold", nil)

			sim.pressHotkey(globalToggleChord)
			sim.waitMode(mode)
			sim.drawnRegion(mode)

			moved := image.Rect(1920, 200, 3840, 1280)
			window := image.Rect(2200, 300, 3000, 900)

			sim.desktop.focusWindow(window)
			sim.changeScreen(
				simDisplay{name: mainDisplayName, bounds: simScreen},
				simDisplay{name: secondDisplayName, bounds: moved},
			)

			if got := sim.overlay.screen(); got != moved {
				t.Errorf("display = %v, want the window's %v", got, moved)
			}

			if got := sim.drawnRegion(mode); got != window {
				t.Errorf("region = %v, want the window %v", got, window)
			}
		})
	}
}

func TestSimulation_WindowDisplay_Hints(t *testing.T) {
	inWindow := simElement(t, "save", image.Rect(2300, 200, 2420, 240), "Save")
	alsoInWindow := simElement(t, "open", image.Rect(2300, 300, 2420, 340), "Open")
	underPointer := simElement(t, "dock", image.Rect(600, 1000, 660, 1060), "Dock")

	cases := []struct {
		name           string
		open           string
		elements       []*element.Element
		missionControl bool
		want           image.Rectangle
	}{
		{
			name: "all in the window", open: domain.ModeNameHints,
			elements: []*element.Element{inWindow, alsoInWindow}, want: windowDisplay,
		},
		{
			name: "the window beats what is under the pointer", open: domain.ModeNameHints,
			elements: []*element.Element{inWindow, underPointer}, want: windowDisplay,
		},
		{
			name: "none in the window", open: domain.ModeNameHints,
			elements: []*element.Element{underPointer}, want: simScreen,
		},
		{
			name: "the screen scope stays with the pointer", open: "hints --capture-scope screen",
			elements: []*element.Element{inWindow, underPointer}, want: simScreen,
		},
		{
			name: "the focused_screen scope", open: "hints --capture-scope focused_screen",
			elements: []*element.Element{inWindow, underPointer}, want: windowDisplay,
		},
		{
			name: "Mission Control stays with the pointer", open: domain.ModeNameHints,
			elements: []*element.Element{inWindow, underPointer}, missionControl: true,
			want: simScreen,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			sim := newWindowElsewhereSim(t, simConfig(), testCase.open, testCase.elements)
			sim.ax.setMissionControl(testCase.missionControl)

			var args []string
			if _, scope, found := strings.Cut(testCase.open, "--capture-scope "); found {
				args = []string{"--capture-scope", scope}
			}

			query := sim.app.HandleCommand(context.Background(),
				ipc.Command{Action: domain.CommandQueryHints, Args: args})
			queried, _ := query.Data.(ipc.HintsData)

			sim.pressHotkey(globalToggleChord)
			sim.waitMode(domain.ModeHints)
			sim.waitFor("hints drawn", func() bool { return sim.overlay.hintDrawCount() > 0 })

			if got, _ := sim.overlay.lastHintScreen(); got != testCase.want {
				t.Errorf("hints on %v, want %v", got, testCase.want)
			}

			onScreen := slices.DeleteFunc(slices.Clone(testCase.elements),
				func(e *element.Element) bool { return !e.Center().In(testCase.want) })
			if got := len(sim.overlay.lastHintLabels()); got != len(onScreen) {
				t.Errorf("%d labels, want the %d on that display", got, len(onScreen))
			}

			if got := len(queried.Hints); got != len(onScreen) {
				t.Errorf("query hints lists %d, want the %d hints draws", got, len(onScreen))
			}

			sim.press("Escape")
			sim.waitMode(domain.ModeIdle)

			if got := sim.cursor.position(); got != pointerAtRest {
				t.Errorf("cursor = %v after Esc, want it left at %v", got, pointerAtRest)
			}
		})
	}
}

// With no focused window reported, the mode opens on the pointer's display and
// notifies once.
func TestSimulation_WindowDisplay_Unreported(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"nothing focused", nil, "No focused window was reported"},
		{
			"unsupported desktop", derrors.New(derrors.CodeNotSupported, "no source"),
			"does not report the focused window",
		},
		{
			"failed read", derrors.New(derrors.CodeActionFailed, "timed out"),
			"could not be read",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			sim := newWindowElsewhereSim(
				t, simConfig(), "recursive_grid --capture-scope window", nil,
			)
			sim.desktop.hideWindow(testCase.err)

			for range 2 {
				sim.pressHotkey(globalToggleChord)
				sim.waitMode(domain.ModeRecursiveGrid)

				if got := sim.drawnRegion(domain.ModeRecursiveGrid); got != simScreen {
					t.Errorf("region = %v, want the pointer's display %v", got, simScreen)
				}

				sim.press("Escape")
				sim.waitMode(domain.ModeIdle)
			}

			sim.waitFor("the notification", func() bool {
				return len(sim.accessibility.notified()) > 0
			})
			time.Sleep(postSelectionQuiet)

			got := sim.accessibility.notified()
			if len(got) != 1 || !strings.Contains(got[0], testCase.want) {
				t.Errorf("notifications = %q, want one saying %q", got, testCase.want)
			}
		})
	}
}

// A cursor outside the grid is in none of its cells, so a requested zoom is
// skipped and nothing is selected for it.
func TestSimulation_WindowDisplay_ZoomToDepth(t *testing.T) {
	sim := newWindowElsewhereSim(t, simConfig(),
		"recursive_grid --capture-scope window --zoom-to-depth 2 --action left_click", nil)

	sim.pressHotkey(globalToggleChord)
	sim.waitMode(domain.ModeRecursiveGrid)

	if got := sim.drawnRegion(domain.ModeRecursiveGrid); got != windowElsewhere {
		t.Errorf("region = %v, want the whole window %v", got, windowElsewhere)
	}

	if clicks := sim.ax.recordedClicks(); len(clicks) != 0 {
		t.Errorf("clicks = %+v, want none", clicks)
	}
}

// Snap in an open mode searches the display the mode is on.
func TestSimulation_WindowDisplay_Snap(t *testing.T) {
	inWindow := simElement(t, "save", image.Rect(2300, 200, 2420, 240), "Save")
	underPointer := simElement(t, "near", image.Rect(640, 280, 700, 320), "Near")

	sim := newWindowElsewhereSim(t, simConfig(),
		"recursive_grid --capture-scope window --cursor-selection-mode hold",
		[]*element.Element{inWindow, underPointer})

	sim.pressHotkey(globalToggleChord)
	sim.waitMode(domain.ModeRecursiveGrid)

	if resp := sim.snap(); !resp.Success {
		t.Fatalf("snap failed: %s (%s)", resp.Message, resp.Code)
	}

	if got := sim.cursor.position(); got != inWindow.Center() {
		t.Errorf("cursor = %v, want the element on the grid's display %v", got, inWindow.Center())
	}
}

// Vim reads the window on its display, and the whole of the display
// move_monitor takes it to.
func TestSimulation_WindowDisplay_Vim(t *testing.T) {
	sim := newWindowElsewhereSim(t, simConfig(), domain.ModeNameVim, nil)
	simWords(t, sim, map[string]image.Rectangle{
		"window":  image.Rect(2300, 200, 2420, 240),
		"pointer": image.Rect(600, 280, 720, 320),
	})

	sim.pressHotkey(globalToggleChord)
	sim.waitMode(domain.ModeVim)
	vimFrameShows(sim, "the window read", func(frame ports.VimFrame) bool {
		return frame.Screen == windowDisplay && frame.Region == windowElsewhere
	})

	sim.pressHotkey(moveMonitorHotkey)
	vimFrameShows(sim, "the main display read", func(frame ports.VimFrame) bool {
		return frame.Screen == simScreen && frame.Region == simScreen
	})
}

// `query hints --json | hints --targets -` works with the window on another
// display. One target on the pointer's display keeps the hints there.
func TestSimulation_WindowDisplay_Targets(t *testing.T) {
	const (
		onWindowDisplay = `{"x":2300,"y":200,"width":120,"height":40}`
		underPointer    = `{"x":600,"y":280,"width":120,"height":40}`
	)

	cases := []struct {
		name    string
		targets string
		want    image.Rectangle
	}{
		{"all on the window's display", onWindowDisplay, windowDisplay},
		{"some under the pointer", onWindowDisplay + "," + underPointer, simScreen},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			sim := newWindowElsewhereSim(t, simConfig(), domain.ModeNameHints, nil)

			resp := sim.app.HandleCommand(context.Background(), ipc.Command{
				Action: domain.ModeNameHints,
				Args:   []string{`--targets={"hints":[` + testCase.targets + `]}`},
			})
			if !resp.Success {
				t.Fatalf("hints --targets failed: %s (%s)", resp.Message, resp.Code)
			}

			sim.waitFor("hints drawn", func() bool { return sim.overlay.hintDrawCount() > 0 })

			if got, _ := sim.overlay.lastHintScreen(); got != testCase.want {
				t.Errorf("targets on %v, want %v", got, testCase.want)
			}
		})
	}
}

// Hints warn too when no focused window is reported, unless every element is on
// the pointer's display.
func TestSimulation_WindowDisplay_HintsUnreported(t *testing.T) {
	button := simElement(t, "button", image.Rect(640, 280, 700, 320), "Button")
	elsewhere := simElement(t, "elsewhere", image.Rect(2300, 200, 2420, 240), "Elsewhere")

	cases := []struct {
		name     string
		elements []*element.Element
		notices  int
	}{
		{"split over both displays", []*element.Element{button, elsewhere}, 1},
		{"all under the pointer", []*element.Element{button}, 0},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			sim := newWindowElsewhereSim(
				t, simConfig(), domain.ModeNameHints, testCase.elements,
			)
			sim.desktop.hideWindow(nil)

			sim.pressHotkey(globalToggleChord)
			sim.waitMode(domain.ModeHints)
			sim.waitFor("hints drawn", func() bool { return sim.overlay.hintDrawCount() > 0 })
			time.Sleep(postSelectionQuiet)

			if got := sim.accessibility.notified(); len(got) != testCase.notices {
				t.Errorf("notifications = %q, want %d", got, testCase.notices)
			}

			if got, _ := sim.overlay.lastHintScreen(); got != simScreen {
				t.Errorf("hints on %v, want the pointer's display %v", got, simScreen)
			}
		})
	}
}

// scanContours makes a contour scan return the elements inside the region it
// is given. during, if set, runs inside the first scan.
func (h *simHarness) scanContours(during func(), elements ...*element.Element) {
	var once sync.Once

	h.vision.ExcludesOwnWindows = true
	h.vision.DetectContoursFunc = func(
		_ context.Context, region image.Rectangle, _ config.HintsContourConfig,
	) ([]*element.Element, error) {
		if during != nil {
			once.Do(during)
		}

		return slices.DeleteFunc(slices.Clone(elements), func(e *element.Element) bool {
			return !e.Center().In(region)
		}), nil
	}
}

// The hints still show when the pointer changes display during a scan.
func TestSimulation_WindowDisplay_PointerCrossesDuringScan(t *testing.T) {
	near := simElement(t, "near", image.Rect(640, 280, 700, 320), "Near")

	sim := newWindowElsewhereSim(
		t, simConfig(), "hints --strategy contour --capture-scope screen", nil,
	)
	sim.scanContours(func() { sim.cursor.moveTo(image.Pt(2500, 500)) }, near)

	sim.pressHotkey(globalToggleChord)
	sim.waitMode(domain.ModeHints)
	sim.waitFor("hints drawn", func() bool { return sim.overlay.hintDrawCount() > 0 })

	if got, _ := sim.overlay.lastHintScreen(); got != simScreen {
		t.Errorf("hints on %v, want the scanned display %v", got, simScreen)
	}
}

// A snap that captures reads the display the mode is on, with every hints
// capture scope.
func TestSimulation_WindowDisplay_SnapCapture(t *testing.T) {
	inWindow := simElement(t, "save", image.Rect(2300, 200, 2420, 240), "Save")
	underPointer := simElement(t, "near", image.Rect(640, 280, 700, 320), "Near")

	for _, scope := range []string{
		domain.CaptureScopeWindow, domain.CaptureScopeScreen, domain.CaptureScopeFocusedScreen,
	} {
		t.Run(scope, func(t *testing.T) {
			cfg := simConfig()
			cfg.Hints.CaptureScope = scope

			sim := newWindowElsewhereSim(t, cfg,
				"recursive_grid --capture-scope window --cursor-selection-mode hold", nil)
			sim.scanContours(nil, inWindow, underPointer)

			sim.pressHotkey(globalToggleChord)
			sim.waitMode(domain.ModeRecursiveGrid)

			if resp := sim.snap("--strategy", "contour"); !resp.Success {
				t.Fatalf("snap failed: %s (%s)", resp.Message, resp.Code)
			}

			if got := sim.cursor.position(); got != inWindow.Center() {
				t.Errorf("cursor = %v, want %v", got, inWindow.Center())
			}
		})
	}
}

// A mode that changes display during a snap's scan drops the snap.
func TestSimulation_WindowDisplay_MoveDuringSnap(t *testing.T) {
	inWindow := simElement(t, "save", image.Rect(2300, 200, 2420, 240), "Save")

	sim := newWindowElsewhereSim(t, simConfig(),
		"grid --capture-scope window --cursor-selection-mode hold", nil)
	sim.scanContours(func() {
		sim.pressHotkey(moveMonitorHotkey)
		sim.waitFor("the grid on the main display", func() bool {
			return sim.overlay.screen() == simScreen
		})
	}, inWindow)

	sim.pressHotkey(globalToggleChord)
	sim.waitMode(domain.ModeGrid)

	if resp := sim.snap("--strategy", "contour"); resp.Success {
		t.Error("the snap landed after the grid had left that display")
	}

	if got := sim.cursor.position(); !got.In(simScreen) {
		t.Errorf("cursor = %v, want it left on %v", got, simScreen)
	}
}

// After a failed move_monitor the mode stays on its display and still follows
// the focused window.
func TestSimulation_WindowDisplay_FailedMonitorMove(t *testing.T) {
	inWindow := simElement(t, "save", image.Rect(2300, 200, 2420, 240), "Save")

	cases := []struct {
		open string
		mode domain.Mode
	}{
		{stepContourHints, domain.ModeHints},
		{"grid --capture-scope window --cursor-selection-mode hold", domain.ModeGrid},
		{
			"recursive_grid --capture-scope window --cursor-selection-mode hold",
			domain.ModeRecursiveGrid,
		},
		{"bisect --capture-scope window --cursor-selection-mode hold", domain.ModeBisect},
	}

	for _, testCase := range cases {
		t.Run(domain.ModeString(testCase.mode), func(t *testing.T) {
			sim := newWindowElsewhereSim(t, simConfig(), testCase.open, nil)
			sim.scanContours(nil, inWindow)

			sim.pressHotkey(globalToggleChord)
			sim.waitMode(testCase.mode)

			sim.system.MoveCursorToPointFunc = func(context.Context, image.Point, bool) error {
				return derrors.New(derrors.CodeActionFailed, "refused")
			}

			if resp := sim.action("move_monitor"); resp.Success {
				t.Fatal("move_monitor succeeded without moving the pointer")
			}

			sim.changeScreen(
				simDisplay{name: mainDisplayName, bounds: simScreen},
				simDisplay{name: secondDisplayName, bounds: windowDisplay},
			)

			if got := sim.app.CurrentMode(); got != testCase.mode {
				t.Errorf("mode = %v, want %v still open", got, testCase.mode)
			}

			if got := sim.overlay.screen(); got != windowDisplay {
				t.Errorf("display = %v, want %v", got, windowDisplay)
			}
		})
	}
}
