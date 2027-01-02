//go:build darwin

package darwin

import (
	"image"
	"testing"
	"testing/synctest"
	"time"

	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// kCGEventMouseMoved and kCGMouseButtonLeft. Test files cannot import C.
const (
	eventMouseMoved = 5
	buttonLeft      = 0
)

func TestCursorStep(t *testing.T) {
	right := eventsForButton(action.ButtonRight)

	tests := []struct {
		name string
		held []action.MouseButton
		want [2]uint32
	}{
		{"no button held moves", nil, [2]uint32{eventMouseMoved, buttonLeft}},
		{
			"right held drags right",
			[]action.MouseButton{action.ButtonRight},
			[2]uint32{uint32(right.dragged), uint32(right.button)},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, button := range test.held {
				heldButtons.SetDown(button, image.Point{}, 0)
				t.Cleanup(func() { heldButtons.Clear(button) })
			}

			var got [2]uint32

			step := cursorStep(func(_ image.Point, eventType, button uint32) {
				got = [2]uint32{eventType, button}
			})

			err := step(image.Point{X: 10, Y: 20})
			if err != nil {
				t.Fatalf("step returned %v", err)
			}

			if got != test.want {
				t.Fatalf("step posted {eventType, button} = %v, want %v", got, test.want)
			}
		})
	}
}

func TestTrackMouseDown(t *testing.T) {
	first, next := image.Pt(1, 2), image.Pt(3, 4)

	const button = action.ButtonRight

	for _, test := range []struct {
		name           string
		repeat, posted bool
		wantPoint      image.Point
		wantMods       action.Modifiers
	}{
		{"first press fails", false, false, image.Point{}, 0},
		{"first press succeeds", false, true, next, action.ModShift},
		{"repeat fails", true, false, first, action.ModAlt},
		{"repeat succeeds", true, true, next, action.ModShift},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Cleanup(func() { heldButtons.Clear(button) })

			if test.repeat {
				heldButtons.SetDown(button, first, action.ModAlt)
			}

			err := trackMouseDown(next, button, action.ModShift, func() bool {
				if !heldButtons.IsDown(button) {
					t.Error("button is not recorded as held while the press posts")
				}

				return test.posted
			})
			if (err == nil) != test.posted {
				t.Fatalf("posted = %t, error = %v", test.posted, err)
			}

			point, down := heldButtons.DownPosition(button)
			mods, _ := heldButtons.DownModifiers(button)

			wantDown := test.repeat || test.posted
			if down != wantDown || point != test.wantPoint || mods != test.wantMods {
				t.Errorf("down, point, modifiers = %t, %v, %v, want %t, %v, %v",
					down, point, mods, wantDown, test.wantPoint, test.wantMods)
			}
		})
	}
}

func TestReleaseMoveType(t *testing.T) {
	left := eventsForButton(action.ButtonLeft)
	right := eventsForButton(action.ButtonRight)

	tests := []struct {
		name    string
		held    []action.MouseButton
		release action.MouseButton
		want    [2]uint32
	}{
		{"nothing held moves", nil, action.ButtonLeft, [2]uint32{eventMouseMoved, buttonLeft}},
		{
			"held button drags as itself",
			[]action.MouseButton{action.ButtonRight},
			action.ButtonRight,
			[2]uint32{uint32(right.dragged), uint32(right.button)},
		},
		{
			"released button wins over another held one",
			[]action.MouseButton{action.ButtonLeft, action.ButtonRight},
			action.ButtonRight,
			[2]uint32{uint32(right.dragged), uint32(right.button)},
		},
		{
			"another held button drags as that one",
			[]action.MouseButton{action.ButtonLeft},
			action.ButtonRight,
			[2]uint32{uint32(left.dragged), uint32(left.button)},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, button := range test.held {
				heldButtons.SetDown(button, image.Point{}, 0)
				t.Cleanup(func() { heldButtons.Clear(button) })
			}

			eventType, button := releaseMoveType(test.release)
			if got := [2]uint32{uint32(eventType), uint32(button)}; got != test.want {
				t.Fatalf("releaseMoveType(%s) = %v, want %v", test.release, got, test.want)
			}
		})
	}
}

// clickTestEpoch moves each run of TestNextClickCount far past the last, since
// the click state outlives a run.
var clickTestEpoch int64

// Each button counts its own clicks. A click continues the sequence within the
// interval and a few points of the last one.
func TestNextClickCount(t *testing.T) {
	const defaultMs = 500

	clickTestEpoch += 1_000_000_000

	first := image.Pt(100, 100)
	far := image.Pt(120, 100)

	steps := []struct {
		name       string
		button     action.MouseButton
		point      image.Point
		nowMs      int64
		intervalMs float64
		want       int
	}{
		{"first click", action.ButtonLeft, first, clickTestEpoch, defaultMs, 1},
		{
			"second click close by",
			action.ButtonLeft,
			image.Pt(102, 100),
			clickTestEpoch + 200,
			defaultMs,
			2,
		},
		{
			"right starts its own count",
			action.ButtonRight,
			first,
			clickTestEpoch + 250,
			defaultMs,
			1,
		},
		{"right double clicks", action.ButtonRight, first, clickTestEpoch + 300, defaultMs, 2},
		{"left keeps counting", action.ButtonLeft, first, clickTestEpoch + 400, defaultMs, 3},
		{
			"middle starts its own count",
			action.ButtonMiddle,
			first,
			clickTestEpoch + 450,
			defaultMs,
			1,
		},
		{
			"a full interval later starts over",
			action.ButtonLeft,
			first,
			clickTestEpoch + 900,
			defaultMs,
			1,
		},
		{
			"a click farther away starts over",
			action.ButtonLeft,
			far,
			clickTestEpoch + 1000,
			defaultMs,
			1,
		},
		// The same 700 ms gap counts under a slow setting and not a fast one.
		{"slow setting continues", action.ButtonLeft, far, clickTestEpoch + 1700, 1000, 2},
		{"fast setting starts over", action.ButtonLeft, far, clickTestEpoch + 2400, defaultMs, 1},
		{"faster setting first click", action.ButtonRight, first, clickTestEpoch + 3000, 250, 1},
		{"a gap past the faster setting", action.ButtonRight, first, clickTestEpoch + 3300, 250, 1},
	}

	for _, step := range steps {
		got := nextClickCount(step.button, step.point, step.nowMs, step.intervalMs)
		if got != step.want {
			t.Errorf("%s: click count = %d, want %d", step.name, got, step.want)
		}
	}
}

// A posted move reaches the cursor a little later, so the first reads are old.
func TestAwaitMove(t *testing.T) {
	from, target := image.Pt(10, 10), image.Pt(500, 400)

	tests := []struct {
		name     string
		move     bool
		age      time.Duration // since the move was posted
		arrives  int           // read that first returns target, 0 for never
		wantWait time.Duration
	}{
		{name: "nothing posted"},
		{name: "arrives late", move: true, arrives: 4, wantWait: 3 * arrivalPoll},
		{name: "never arrives", move: true, wantWait: arrivalTimeout},
		{name: "posted long ago", move: true, age: time.Hour},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var move *postedMove
				if testCase.move {
					move = &postedMove{point: target, at: time.Now().Add(-testCase.age)}
				}

				reads, start := 0, time.Now()

				awaitMove(move, func() image.Point {
					reads++
					if testCase.arrives > 0 && reads >= testCase.arrives {
						return target
					}

					return from
				})

				if got := time.Since(start); got != testCase.wantWait {
					t.Errorf("waited %v, want %v", got, testCase.wantWait)
				}
			})
		})
	}
}
