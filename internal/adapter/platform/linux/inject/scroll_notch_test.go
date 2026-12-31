//go:build linux

package inject

import (
	"math"
	"sync"
	"testing"
	"time"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/scrollanim"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// notchSession records what an animated scroll sends at X11 notch
// granularity, and closes done when the animation closes the session.
type notchSession struct {
	mu    sync.Mutex
	total float64
	done  chan struct{}
}

func (s *notchSession) Granularity() float64 { return scrollPixelsPerNotch }

func (s *notchSession) Inject(_, deltaY float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.total += deltaY

	return nil
}

func (s *notchSession) Close() { close(s.done) }

// animatedTravel runs one animated scroll of delta pixels through the X11
// animator setup and returns the distance traveled.
func animatedTravel(t *testing.T, delta int) float64 {
	t.Helper()

	session := &notchSession{done: make(chan struct{})}
	animator := scrollanim.New(
		func(action.Modifiers) (scrollanim.Session, error) { return session, nil },
		maxScrollNotches,
	)

	defer animator.Stop()

	animator.Animate(0, delta, 0, 20, 20, 0.01)

	select {
	case <-session.done:
	case <-time.After(5 * time.Second):
		t.Fatalf("the animated scroll of %d px never finished", delta)
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	return session.total
}

func TestScrollNotches_Rounding(t *testing.T) {
	const notch = scrollPixelsPerNotch

	tests := []struct {
		pixels int
		want   int
	}{
		{pixels: 1, want: 1},
		{pixels: 29, want: 1},
		{pixels: 30, want: 1},
		{pixels: 44, want: 1},
		{pixels: 45, want: 2},
		{pixels: 50, want: 2},
		{pixels: 59, want: 2},
		{pixels: 60, want: 2},
		{pixels: 500, want: 17},
	}

	for _, testCase := range tests {
		for _, delta := range []int{testCase.pixels, -testCase.pixels} {
			if got := scrollNotches(delta); got != testCase.want {
				t.Errorf("scrollNotches(%d) = %d, want %d", delta, got, testCase.want)
			}

			want := float64(testCase.want * notch)
			if delta < 0 {
				want = -want
			}

			animated := animatedTravel(t, delta)
			if animated != want {
				t.Errorf("animated %d px travels %v, want %v (the unanimated %d notches)",
					delta, animated, want, testCase.want)
			}
		}
	}
}

// A smooth scroll and one sent at once travel the same.
func TestWholeNotches(t *testing.T) {
	const longest = maxScrollNotches * scrollPixelsPerNotch

	tests := []struct {
		pixels int
		want   float64
	}{
		{pixels: 0, want: 0},
		{pixels: 1, want: 30},
		{pixels: -50, want: -60},
		{pixels: -1_800, want: -1_800},
		{pixels: 1_000_000, want: longest},
		{pixels: -1_000_000, want: -longest},
	}

	for _, testCase := range tests {
		if got := wholeNotches(testCase.pixels); got != testCase.want {
			t.Errorf("wholeNotches(%d) = %v, want %v", testCase.pixels, got, testCase.want)
		}

		if testCase.pixels == 0 {
			continue
		}

		if animated := animatedTravel(t, testCase.pixels); animated != testCase.want {
			t.Errorf("animated %d px travels %v, want %v", testCase.pixels, animated, testCase.want)
		}
	}
}

func TestWheelEvents(t *testing.T) {
	tests := []struct {
		name       string
		delta      int
		wantEvents int
		wantTotal  int
	}{
		{name: "one notch each", delta: -50, wantEvents: 2, wantTotal: -2},
		{name: "under a notch", delta: 1, wantEvents: 1, wantTotal: 1},
		{name: "at the cap", delta: 300, wantEvents: 10, wantTotal: 10},
		{name: "over the cap", delta: 500, wantEvents: 10, wantTotal: 17},
		{name: "go_bottom", delta: -1000000, wantEvents: 10, wantTotal: -33333},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			events := wheelEvents(testCase.delta, wheelAtOnce)

			total := 0
			for _, notches := range events {
				total += notches
			}

			if len(events) != testCase.wantEvents || total != testCase.wantTotal {
				t.Fatalf("wheelEvents(%d) = %d events of %d notches, want %d of %d",
					testCase.delta, len(events), total, testCase.wantEvents, testCase.wantTotal)
			}
		})
	}
}

func TestWheelFrames(t *testing.T) {
	tests := []struct {
		name  string
		delta int
		want  int
	}{
		{name: "a page goes out at once", delta: -1500, want: 0},
		{name: "over a page", delta: -1800, want: 12},
		{name: "one event per notch", delta: 3000, want: 16},
		{name: "go_bottom", delta: -1000000, want: 16},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			frames := wheelFrames(abs(testCase.delta))
			if frames != testCase.want {
				t.Fatalf("wheelFrames(%d) = %d, want %d", testCase.delta, frames, testCase.want)
			}

			var total float64
			for frame := range frames {
				total += pacedChunk(testCase.delta, frame, frames, scrollPixelsPerNotch)
			}

			want := math.Round(float64(testCase.delta)/scrollPixelsPerNotch) * scrollPixelsPerNotch
			if frames > 0 && total != want {
				t.Errorf("%d frames travel %v, want %v", frames, total, want)
			}
		})
	}
}

func TestWlrootsScrollNotch_StepVsDiscrete(t *testing.T) {
	const step = 30

	tests := []struct {
		name     string
		axis     int
		delta    int
		wantStep int
		wantDisc int
	}{
		{
			name: "vertical scroll down", axis: uinputScrollAxisVertical,
			delta: -50, wantStep: step, wantDisc: 1,
		},
		{
			name: "vertical scroll up", axis: uinputScrollAxisVertical,
			delta: 50, wantStep: -step, wantDisc: -1,
		},
		{
			name: "horizontal scroll right", axis: uinputScrollAxisHorizontal,
			delta: 50, wantStep: step, wantDisc: 1,
		},
		{
			name: "horizontal scroll left", axis: uinputScrollAxisHorizontal,
			delta: -50, wantStep: -step, wantDisc: -1,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			gotStep, gotDisc := wlrootsScrollNotch(testCase.axis, testCase.delta, step)
			if gotStep != testCase.wantStep || gotDisc != testCase.wantDisc {
				t.Fatalf("wlrootsScrollNotch(%d, %d) = (%d, %d), want (%d, %d)",
					testCase.axis, testCase.delta,
					gotStep, gotDisc,
					testCase.wantStep, testCase.wantDisc)
			}
		})
	}
}
