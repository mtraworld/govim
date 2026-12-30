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

// A click waits for scrolls with a modifier, because it would carry the
// modifier too. It does not wait for plain scrolls. It fails when a scroll
// never ends.
func TestPacedScroller_WaitForModified(t *testing.T) {
	const long = 200 * time.Millisecond

	plain := pacedScroll{deltaY: -1}
	ctrlDown := pacedScroll{deltaY: -1, modifiers: action.ModCtrl}
	ctrlUp := pacedScroll{deltaY: 1, modifiers: action.ModCtrl}

	tests := []struct {
		name    string
		sent    []pacedScroll
		lasts   time.Duration
		waits   bool
		refused bool
	}{
		{"plain", []pacedScroll{plain}, long, false, false},
		{"modified", []pacedScroll{ctrlDown}, long, true, false},
		{"modified behind a plain one", []pacedScroll{plain, ctrlDown}, long, true, false},
		{"three modified", []pacedScroll{ctrlDown, ctrlUp, ctrlDown}, long, true, false},
		{"stalled", []pacedScroll{ctrlDown}, time.Minute, true, true},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				scroller := &pacedScroller{run: func(pacedScroll) { time.Sleep(testCase.lasts) }}

				for _, scroll := range testCase.sent {
					scroller.add(scroll)
				}

				start := time.Now()
				err := scroller.waitForModified()

				if waited := time.Since(start) > 0; waited != testCase.waits {
					t.Errorf("waited = %v, want %v", waited, testCase.waits)
				}

				if refused := err != nil; refused != testCase.refused {
					t.Errorf("waitForModified() = %v, want refused %v", err, testCase.refused)
				}

				if err == nil && scroller.modified() {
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
		name  string
		delta int
		want  int
	}{
		{"down to the end", -1_000_000, -33_333},
		{"up to the start", 1_000_000, 33_333},
		{"just over a page", -1_800, -60},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			device := &uinputScrollRecorder{}
			withUinputScrollRecorder(t, device)

			pacedScroll{deltaY: testCase.delta}.sendTo(
				&hyprlandScrollSession{restore: func() {}},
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

	if !scroller.busy() {
		t.Fatal("busy() = false with scrolls waiting, want true")
	}

	close(release)

	deadline := time.Now().Add(2 * time.Second)
	for scroller.busy() && time.Now().Before(deadline) {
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
