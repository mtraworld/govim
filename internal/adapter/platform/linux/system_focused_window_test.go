//go:build linux

package linux

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/compositorcli"
	"github.com/y3owk1n/neru/v2/internal/derrors"
)

// Compositor sockets the wlroots arm reads, named once so cases set the same
// variables the reset loop clears.
const (
	niriSocketEnv        = "NIRI_SOCKET"
	swaySocketEnv        = "SWAYSOCK"
	scrollSocketEnv      = "SCROLLSOCK"
	hyprlandSignatureEnv = "HYPRLAND_INSTANCE_SIGNATURE"
	umbrielSocketEnv     = "UMBRIEL_SOCKET"
	staleSwaySocket      = "/run/sway.sock"
	scrollSocket         = "/run/scroll.sock"
)

func TestWaylandFocusedWindowSource(t *testing.T) {
	cases := []struct {
		name    string
		backend string
		sockets map[string]string
		want    focusedWindowSource
	}{
		{"kde asks the KWin bridge", backendWaylandKDE, nil, focusedWindowSourceKWin},
		{
			"kde ignores a stale wlroots socket",
			backendWaylandKDE,
			map[string]string{swaySocketEnv: staleSwaySocket},
			focusedWindowSourceKWin,
		},
		{
			"wlroots picks niri by its socket",
			backendWaylandWlroots,
			map[string]string{niriSocketEnv: "/run/niri.sock"},
			focusedWindowSourceNiri,
		},
		{
			"wlroots picks sway by its socket",
			backendWaylandWlroots,
			map[string]string{swaySocketEnv: staleSwaySocket},
			focusedWindowSourceSway,
		},
		{
			"wlroots treats scroll as Sway",
			backendWaylandWlroots,
			map[string]string{scrollSocketEnv: scrollSocket},
			focusedWindowSourceSway,
		},
		{
			"wlroots picks Hyprland by its signature",
			backendWaylandWlroots,
			map[string]string{hyprlandSignatureEnv: "abc"},
			focusedWindowSourceHyprland,
		},
		{
			"wlroots picks Umbriel by its socket",
			backendWaylandWlroots,
			map[string]string{umbrielSocketEnv: "/run/umbriel.sock"},
			focusedWindowSourceUmbriel,
		},
		{
			"cosmic asks its toplevel protocol and ignores a stale wlroots socket",
			backendWaylandCOSMIC,
			map[string]string{niriSocketEnv: "/run/niri.sock"},
			focusedWindowSourceCosmic,
		},
		{
			"gnome asks the shell extension and ignores a stale wlroots socket",
			backendWaylandGNOME,
			map[string]string{swaySocketEnv: staleSwaySocket},
			focusedWindowSourceGNOME,
		},
		{
			"a wlroots compositor with no IPC has no source",
			backendWaylandWlroots,
			nil,
			focusedWindowSourceNone,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			for _, name := range []string{
				niriSocketEnv, swaySocketEnv, scrollSocketEnv, hyprlandSignatureEnv,
				umbrielSocketEnv,
			} {
				t.Setenv(name, testCase.sockets[name])
			}

			got := waylandFocusedWindowSource(testCase.backend)
			if got != testCase.want {
				t.Errorf("waylandFocusedWindowSource(%q) = %v, want %v",
					testCase.backend, got, testCase.want)
			}
		})
	}
}

// fakeCLIMode makes a fake compositor CLI executable by its owner only.
const fakeCLIMode = 0o700

// Compositor CLIs a case can fake, and the body of one that can't reach its
// compositor.
const (
	cliHyprctl   = "hyprctl"
	cliSwaymsg   = "swaymsg"
	cliScrollmsg = "scrollmsg"
	cliNiri      = "niri"
	cliUmbriel   = "umbriel"

	cliExitsWithAnError = "exit 1"

	cmdFocusedWindow = "focused-window"
)

// fakeCompositorCLIs points PATH at a directory holding only the given
// compositor CLIs, each a shell script printing the case's output. A CLI
// missing from the map is one the session doesn't have.
//
// A copy lives in internal/adapter/accessibility/atspi/window_origin_test.go.
func fakeCompositorCLIs(t *testing.T, scripts map[string]string) {
	t.Helper()

	dir := t.TempDir()

	for name, body := range scripts {
		path := filepath.Join(dir, name)

		writeErr := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), fakeCLIMode)
		if writeErr != nil {
			t.Fatalf("writing the fake %s: %v", name, writeErr)
		}
	}

	t.Setenv("PATH", dir)
}

// fakeSubcommands is the body of a fake CLI that runs the command listed for its
// argument arg, such as "$1", and exits non-zero for any other.
func fakeSubcommands(arg string, commands map[string]string) string {
	var script strings.Builder

	script.WriteString(`case "` + arg + `" in` + "\n")

	for name, command := range commands {
		script.WriteString(name + ") " + command + " ;;\n")
	}

	script.WriteString("*) exit 1 ;;\nesac")

	return script.String()
}

// boundsAnswer is one focused window answer.
type boundsAnswer struct {
	rect  image.Rectangle
	found bool
	err   error
}

// assertBoundsAnswer checks the contract every arm shares. A failed query is an
// error naming the CLI. Anything else is a rectangle or a plain not-found.
func assertBoundsAnswer(t *testing.T, cli string, got, want boundsAnswer, wantErr bool) {
	t.Helper()

	if wantErr {
		if got.err == nil {
			t.Fatalf("got (%v, %v, nil); a failed query must not read as a "+
				"desktop with nothing focused", got.rect, got.found)
		}

		if got.found {
			t.Errorf("got found=true alongside the error %v", got.err)
		}

		if !strings.Contains(derrors.Message(got.err), cli) {
			t.Errorf("error %q does not name %s, so a reader cannot tell which "+
				"compositor failed", derrors.Message(got.err), cli)
		}

		return
	}

	if got.err != nil {
		t.Fatalf("got error %v, want a plain answer", got.err)
	}

	if got.found != want.found || (want.found && got.rect != want.rect) {
		t.Errorf("got (%v, %v), want (%v, %v)", got.rect, got.found, want.rect, want.found)
	}
}

// TestHyprlandFocusedWindowBounds_Empty is
// for #1493.
func TestHyprlandFocusedWindowBounds_Empty(t *testing.T) {
	cases := []struct {
		name      string
		scripts   map[string]string
		wantRect  image.Rectangle
		wantFound bool
		wantErr   bool
	}{
		{
			name:      "a focused window is reported",
			scripts:   map[string]string{cliHyprctl: echoJSON(`{"at":[958,52],"size":[946,942]}`)},
			wantRect:  image.Rect(958, 52, 1904, 994),
			wantFound: true,
		},
		{
			name:    "nothing focused is an answer, not a failure",
			scripts: map[string]string{cliHyprctl: echoJSON(`{}`)},
		},
		{
			name:    "hyprctl is not installed",
			scripts: nil,
			wantErr: true,
		},
		{
			name:    "hyprctl exited with an error",
			scripts: map[string]string{cliHyprctl: cliExitsWithAnError},
			wantErr: true,
		},
		{
			name:    "hyprctl answered with something undecodable",
			scripts: map[string]string{cliHyprctl: "echo 'Invalid request'"},
			wantErr: true,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fakeCompositorCLIs(t, testCase.scripts)

			rect, found, err := hyprlandFocusedWindowBounds()

			assertBoundsAnswer(t, cliHyprctl,
				boundsAnswer{rect, found, err},
				boundsAnswer{rect: testCase.wantRect, found: testCase.wantFound},
				testCase.wantErr)
		})
	}
}

// umbrielCLI is a fake `umbriel <what> --json`. An empty body exits non-zero,
// which is also how focused-window says nothing has focus.
func umbrielCLI(focusedWindow, windows string) map[string]string {
	answer := func(body string) string {
		if body == "" {
			return cliExitsWithAnError
		}

		return echoJSON(body)
	}

	return map[string]string{cliUmbriel: fakeSubcommands("$1", map[string]string{
		cmdFocusedWindow: answer(focusedWindow),
		"windows":        answer(windows),
	})}
}

func TestUmbrielFocusedWindowBounds_Empty(t *testing.T) {
	cases := []struct {
		name      string
		scripts   map[string]string
		wantRect  image.Rectangle
		wantFound bool
		wantErr   bool
	}{
		{
			name:      "a focused window is reported",
			scripts:   umbrielCLI(`{"x":958,"y":52,"w":946,"h":942}`, ""),
			wantRect:  image.Rect(958, 52, 1904, 994),
			wantFound: true,
		},
		{
			name:    "nothing focused is an answer, not a failure",
			scripts: umbrielCLI("", `[]`),
		},
		{
			name:    "umbriel is not installed",
			wantErr: true,
		},
		{
			name:    "umbriel answered with something undecodable",
			scripts: umbrielCLI("not json", `[]`),
			wantErr: true,
		},
		{
			name:    "umbriel could not reach the compositor",
			scripts: umbrielCLI("", ""),
			wantErr: true,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv(umbrielSocketEnv, "/run/umbriel.sock")

			for _, name := range []string{
				niriSocketEnv, swaySocketEnv, scrollSocketEnv, hyprlandSignatureEnv,
			} {
				t.Setenv(name, "")
			}

			fakeCompositorCLIs(t, testCase.scripts)

			rect, found, err := waylandFocusedWindowBounds(backendWaylandWlroots)

			assertBoundsAnswer(t, cliUmbriel,
				boundsAnswer{rect, found, err},
				boundsAnswer{rect: testCase.wantRect, found: testCase.wantFound},
				testCase.wantErr)
		})
	}
}

func TestUmbrielFocusedWindow_Hang(t *testing.T) {
	// Only focused-window hangs, so a second deadline would report no focus.
	fakeCompositorCLIs(t, map[string]string{
		cliUmbriel: `[ "$1" = windows ] && echo '[]' && exit 0; while :; do :; done`,
	})

	start := time.Now()
	_, found, err := compositorcli.UmbrielFocusedWindow()
	elapsed := time.Since(start)

	if err == nil || found {
		t.Errorf("got (found %v, error %v), want an error", found, err)
	}

	if elapsed >= 2*compositorcli.QueryTimeout {
		t.Errorf("took %v, want one %v timeout", elapsed, compositorcli.QueryTimeout)
	}
}

// swayTreeWithFocus is a trimmed `swaymsg -t get_tree` with the focused node
// two levels down.
const swayTreeWithFocus = `{"focused":false,"rect":{"x":0,"y":0,"width":1920,"height":1080},
 "nodes":[{"focused":false,"rect":{"x":960,"y":0,"width":960,"height":1080},
 "nodes":[{"focused":true,"rect":{"x":960,"y":0,"width":960,"height":1080},
 "nodes":[],"floating_nodes":[]}],"floating_nodes":[]}],"floating_nodes":[]}`

// swayTreeWithNoFocus is the same tree with nothing focused, a valid answer.
const swayTreeWithNoFocus = `{"focused":false,"rect":{"x":0,"y":0,"width":1920,"height":1080},
 "nodes":[],"floating_nodes":[]}`

// echoJSON makes a fake CLI print the given JSON with the shell builtin echo.
// PATH holds only the fake CLIs.
func echoJSON(body string) string {
	return "echo '" + body + "'"
}

func TestSwayFocusedWindowBounds_Empty(t *testing.T) {
	cases := []struct {
		name      string
		scripts   map[string]string
		wantRect  image.Rectangle
		wantFound bool
		wantErr   bool
	}{
		{
			name:      "the focused node's rectangle is reported",
			scripts:   map[string]string{cliSwaymsg: echoJSON(swayTreeWithFocus)},
			wantRect:  image.Rect(960, 0, 1920, 1080),
			wantFound: true,
		},
		{
			name:    "a tree with nothing focused is an answer",
			scripts: map[string]string{cliSwaymsg: echoJSON(swayTreeWithNoFocus)},
		},
		{
			name:    "swaymsg is not installed",
			scripts: nil,
			wantErr: true,
		},
		{
			name:    "swaymsg could not reach the compositor",
			scripts: map[string]string{cliSwaymsg: cliExitsWithAnError},
			wantErr: true,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv(swaySocketEnv, "")
			t.Setenv(scrollSocketEnv, "")
			fakeCompositorCLIs(t, testCase.scripts)

			rect, found, err := swayFocusedWindowBounds()

			assertBoundsAnswer(t, cliSwaymsg,
				boundsAnswer{rect, found, err},
				boundsAnswer{rect: testCase.wantRect, found: testCase.wantFound},
				testCase.wantErr)
		})
	}
}

func TestSwayFocusedWindowBounds_Scroll(t *testing.T) {
	const swayX, scrollX = 100, 200

	tree := func(x int) string {
		return echoJSON(fmt.Sprintf(
			`{"focused":true,"rect":{"x":%d,"y":0,"width":10,"height":10}}`, x))
	}

	cases := []struct {
		name         string
		sway, scroll string
		wantX        int
	}{
		{"scroll sets both to its socket", scrollSocket, scrollSocket, scrollX},
		{"a service that got only SCROLLSOCK", "", scrollSocket, scrollX},
		{"a service that got only SWAYSOCK", "/run/scroll-ipc.1000.1.sock", "", scrollX},
		{"sway", staleSwaySocket, "", swayX},
		{"sway started inside scroll", staleSwaySocket, scrollSocket, swayX},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv(swaySocketEnv, testCase.sway)
			t.Setenv(scrollSocketEnv, testCase.scroll)
			fakeCompositorCLIs(t, map[string]string{
				cliSwaymsg: tree(swayX), cliScrollmsg: tree(scrollX),
			})

			rect, found, err := swayFocusedWindowBounds()
			if err != nil || !found || rect.Min.X != testCase.wantX {
				t.Errorf("got (%v, %v, %v), want a window at x=%d",
					rect, found, err, testCase.wantX)
			}
		})
	}
}

// niriCLI is a fake `niri msg -j <what>` for the two subcommands the bounds
// query uses. An empty reply makes that subcommand exit non-zero. A case can
// then tell whether a query ran.
func niriCLI(focusedWindow, focusedOutput string) map[string]string {
	answer := func(body string) string {
		if body == "" {
			return cliExitsWithAnError
		}

		return echoJSON(body)
	}

	return map[string]string{cliNiri: fakeSubcommands("$3", map[string]string{
		cmdFocusedWindow: answer(focusedWindow),
		"focused-output": answer(focusedOutput),
	})}
}

// TestNiriFocusedWindowBounds_Tiled is for niri before niri#4711, which sets
// tile_pos_in_workspace_view for floating windows only (niri#2381).
func TestNiriFocusedWindowBounds_Tiled(t *testing.T) {
	// focused-output fails. An error here means the tiled result didn't stop
	// the second query.
	fakeCompositorCLIs(t, niriCLI(`{"layout":{"window_size":[946,942]}}`, ""))

	rect, found, err := niriFocusedWindowBounds()
	if found || err != nil {
		t.Fatalf("niriFocusedWindowBounds() = (%v, %v, %v), want not-found with no "+
			"error — a tiled window has no on-screen position, and saying so must "+
			"not warn on every activation", rect, found, err)
	}
}

func TestNiriFocusedWindowBounds_Empty(t *testing.T) {
	const floating = `{"layout":{"window_size":[946,942],` +
		`"tile_pos_in_workspace_view":[958,52]}}`

	const output = `{"logical":{"x":100,"y":10}}`

	cases := []struct {
		name      string
		scripts   map[string]string
		wantRect  image.Rectangle
		wantFound bool
		wantErr   bool
	}{
		{
			name:      "a floating window sits at the output origin plus its tile",
			scripts:   niriCLI(floating, output),
			wantRect:  image.Rect(1058, 62, 2004, 1004),
			wantFound: true,
		},
		{
			name: "a bordered window starts inside its tile",
			scripts: niriCLI(`{"layout":{"window_size":[930,926],`+
				`"tile_pos_in_workspace_view":[958,52],"window_offset_in_tile":[8,8]}}`, output),
			wantRect:  image.Rect(1066, 70, 1996, 996),
			wantFound: true,
		},
		{
			name:    "no window focused at all is an answer",
			scripts: niriCLI(`null`, output),
		},
		{
			name:    "niri is not installed",
			scripts: nil,
			wantErr: true,
		},
		{
			name:    "the focused-window query failed",
			scripts: niriCLI("", output),
			wantErr: true,
		},
		{
			name:    "the focused-output query failed",
			scripts: niriCLI(floating, ""),
			wantErr: true,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fakeCompositorCLIs(t, testCase.scripts)

			rect, found, err := niriFocusedWindowBounds()

			assertBoundsAnswer(t, cliNiri,
				boundsAnswer{rect, found, err},
				boundsAnswer{rect: testCase.wantRect, found: testCase.wantFound},
				testCase.wantErr)
		})
	}
}

// niri and Sway report no focused window while any layer surface has the
// keyboard. Under Neru's overlay the window that had focus is the answer. Under
// a launcher nothing is.
func TestWaylandFocusedWindowBounds_LayerHasKeyboard(t *testing.T) {
	niri := func(active string) map[string]string {
		return map[string]string{cliNiri: fakeSubcommands("$3", map[string]string{
			cmdFocusedWindow: echoJSON(`null`),
			"workspaces": echoJSON(`[{"is_focused":false,"active_window_id":4},` +
				`{"is_focused":true,"active_window_id":` + active + `}]`),
			"windows": echoJSON(`[{"id":4,"layout":{"window_size":[10,10],` +
				`"tile_pos_in_workspace_view":[0,0]}},{"id":7,"layout":{"window_size":[946,942],` +
				`"tile_pos_in_workspace_view":[958,52]}}]`),
			"focused-output": echoJSON(`{"logical":{"x":100,"y":10}}`),
		})}
	}

	sway := func(focus string) map[string]string {
		return map[string]string{cliSwaymsg: echoJSON(`{"id":1,"focus":[2],"nodes":[{"id":2,` +
			`"focus":` + focus + `,"nodes":[{"id":3,"pid":30,"rect":{"width":10,"height":10}}],` +
			`"floating_nodes":[{"id":4,"pid":40,` +
			`"rect":{"x":960,"y":20,"width":900,"height":1000}}]}]}`)}
	}

	cases := []struct {
		name    string
		socket  string
		cli     string
		scripts map[string]string
		overlay bool
		want    boundsAnswer
	}{
		{
			"niri under the overlay", niriSocketEnv, cliNiri, niri("7"), true,
			boundsAnswer{rect: image.Rect(1058, 62, 2004, 1004), found: true},
		},
		{"niri under a launcher", niriSocketEnv, cliNiri, niri("7"), false, boundsAnswer{}},
		{"niri with no window", niriSocketEnv, cliNiri, niri("null"), true, boundsAnswer{}},
		{
			"sway under the overlay", swaySocketEnv, cliSwaymsg, sway("[4,3]"), true,
			boundsAnswer{rect: image.Rect(960, 20, 1860, 1020), found: true},
		},
		{"sway under a launcher", swaySocketEnv, cliSwaymsg, sway("[4,3]"), false, boundsAnswer{}},
		{"sway with no window", swaySocketEnv, cliSwaymsg, sway("[]"), true, boundsAnswer{}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			for _, name := range []string{niriSocketEnv, swaySocketEnv, scrollSocketEnv} {
				t.Setenv(name, "")
			}

			t.Setenv(testCase.socket, "/run/compositor.sock")
			fakeCompositorCLIs(t, testCase.scripts)
			compositorcli.SetOverlayHasKeyboard(testCase.overlay)
			t.Cleanup(func() { compositorcli.SetOverlayHasKeyboard(false) })

			rect, found, err := waylandFocusedWindowBounds(backendWaylandWlroots)

			assertBoundsAnswer(
				t, testCase.cli, boundsAnswer{rect, found, err}, testCase.want, false)
		})
	}
}
