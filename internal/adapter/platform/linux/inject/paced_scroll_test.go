//go:build linux

package inject

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

func TestWaitForScrollers(t *testing.T) {
	const long = 200 * time.Millisecond

	plain := pacedScroll{deltaY: -1}
	ctrlDown := pacedScroll{deltaY: -1, modifiers: action.ModCtrl}
	ctrlUp := pacedScroll{deltaY: 1, modifiers: action.ModCtrl}

	tests := []struct {
		name  string
		click action.Modifiers
		sent  []pacedScroll
		lasts time.Duration
		waits bool
		fails bool
	}{
		{"plain", 0, []pacedScroll{plain}, long, false, false},
		{"modified", 0, []pacedScroll{ctrlDown}, long, true, false},
		{"modified behind plain", 0, []pacedScroll{plain, ctrlDown}, long, true, false},
		{"three modified", 0, []pacedScroll{ctrlDown, ctrlUp, ctrlDown}, long, true, false},
		{"stalled", 0, []pacedScroll{ctrlDown}, time.Minute, true, true},
		{"Ctrl+click", action.ModCtrl, []pacedScroll{plain}, long, true, false},
		{"Ctrl+click, stalled", action.ModCtrl, []pacedScroll{plain}, time.Minute, true, false},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				paced := &pacedScroller{run: func(pacedScroll) { time.Sleep(testCase.lasts) }}

				for _, scroll := range testCase.sent {
					paced.add(scroll)
				}

				start := time.Now()
				err := waitForScrollers(testCase.click, scrollWaitTimeout, paced)

				if waited := time.Since(start) > 0; waited != testCase.waits {
					t.Errorf("waited = %v, want %v", waited, testCase.waits)
				}

				if failed := err != nil; failed != testCase.fails {
					t.Errorf("waitForScrollers() = %v, want an error: %v", err, testCase.fails)
				}

				if err == nil && paced.HoldsModifier() {
					t.Error("the click goes out while a scroll holds Ctrl")
				}

				// synctest fails when a scroll is still running at the end.
				time.Sleep(time.Duration(len(testCase.sent)) * testCase.lasts)
			})
		})
	}
}

// The kernel drops every waiting wheel event when too many come at once, so
// this counts the events that reach the device.
func TestPacedScroll_SendTo(t *testing.T) {
	tests := []struct {
		name    string
		delta   int
		answers bool
		want    int
	}{
		{"down to the end", -1_000_000, true, -8_333},
		{"up to the start", 1_000_000, true, 8_333},
		{"just over a page", -7_200, true, -60},
		{"Hyprland reads nothing", -1_000_000, false, -4_167},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			device := &uinputScrollRecorder{}
			withUinputScrollRecorder(t, device)

			pacedScroll{deltaY: testCase.delta}.sendTo(
				&hyprlandScrollSession{
					restore: func() {},
					answers: func(time.Duration) bool { return testCase.answers },
				},
				wheelFrames(abs(testCase.delta)),
			)

			var notches, events int
			for _, batch := range device.batches {
				if len(batch.values) > wheelPerFrame {
					t.Errorf("one frame has %d events, want at most %d",
						len(batch.values), wheelPerFrame)
				}

				events += len(batch.values)
				for _, value := range batch.values {
					notches += value
				}
			}

			if events > maxWheelEvents || notches != testCase.want {
				t.Errorf("sent %d events of %d notches, want at most %d of %d",
					events, notches, maxWheelEvents, testCase.want)
			}
		})
	}
}

// Scrolls sent while a long one goes out run after it, in order. A scroll
// joins the one waiting before it only when it goes the same way with the
// same modifiers.
func TestPacedScroller_Order(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})

	var (
		ranMu sync.Mutex
		ran   []pacedScroll
	)

	first := true
	scroller := &pacedScroller{run: func(scroll pacedScroll) {
		if first {
			first = false

			<-release
		}

		ranMu.Lock()
		defer ranMu.Unlock()

		ran = append(ran, scroll)
	}}

	goBottom := pacedScroll{deltaY: -1_000_000}
	scrollUp := pacedScroll{deltaY: 50}
	goTop := pacedScroll{deltaY: 1_000_000}
	shiftUp := pacedScroll{deltaY: 50, modifiers: action.ModShift}
	scrollDown := pacedScroll{deltaY: -50}

	scroller.add(goBottom)
	scroller.add(scrollUp)
	scroller.add(goTop)
	scroller.add(shiftUp)
	scroller.add(scrollDown)
	scroller.add(scrollDown)

	if !scroller.Busy() {
		t.Fatal("Busy() = false with scrolls waiting, want true")
	}

	close(release)

	deadline := time.Now().Add(2 * time.Second)
	for scroller.Busy() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}

	want := []pacedScroll{
		goBottom,
		{deltaY: 1_000_050}, // scroll_up and go_top go the same way
		shiftUp,
		{deltaY: -100},
	}

	ranMu.Lock()
	defer ranMu.Unlock()

	if !slices.Equal(ran, want) {
		t.Errorf("ran %v, want %v", ran, want)
	}
}
