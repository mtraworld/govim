//go:build windows && (amd64 || arm64)

package windows

import (
	"errors"
	"image"
	"math"
	"slices"
	"testing"
	"testing/synctest"
	"time"
	"unsafe"
)

var errRefused = errors.New("refused by the test")

func TestSendInputStructLayout(t *testing.T) {
	t.Parallel()

	if got := unsafe.Sizeof(input{}); got != 40 {
		t.Fatalf("sizeof(input) = %d, want 40", got)
	}

	if got := unsafe.Sizeof(mouseInput{}); got != 32 {
		t.Fatalf("sizeof(mouseInput) = %d, want 32", got)
	}

	if got := unsafe.Offsetof(input{}.mi); got != 8 {
		t.Fatalf("offsetof(input.mi) = %d, want 8", got)
	}

	// The keyboard arm of the union pads to the same 40 bytes, so check its
	// offset too. A wVk anywhere but byte 8 makes SendInput post the wrong key.
	if got := unsafe.Sizeof(keyInput{}); got != 40 {
		t.Fatalf("sizeof(keyInput) = %d, want 40", got)
	}

	if got := unsafe.Sizeof(keyboardInput{}); got != 24 {
		t.Fatalf("sizeof(keyboardInput) = %d, want 24", got)
	}

	if got := unsafe.Offsetof(keyInput{}.ki); got != 8 {
		t.Fatalf("offsetof(keyInput.ki) = %d, want 8", got)
	}
}

// notches converts a signed wheel count into SendInput's two's-complement
// mouseData.
func notches(count int) uint32 {
	return uint32(int32(count) * wheelDelta)
}

func TestWheelNotches(t *testing.T) {
	t.Parallel()

	tests := map[int]int{
		0: 0, 1: 1, -1: -1, 50: 1, -50: -1, 149: 1, 150: 2, -500: -5, 1_000_000: 10_000,
	}

	for pixels, want := range tests {
		if got := wheelNotches(pixels); got != want {
			t.Errorf("wheelNotches(%d) = %d, want %d", pixels, got, want)
		}
	}
}

// TestWheelEvents_NegatesHorizontal needs a sign flip because Neru's
// positive deltaX means left and MOUSEEVENTF_HWHEEL's means right.
func TestWheelEvents_NegatesHorizontal(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		notchesX int
		notchesY int
		want     []wheelEvent
	}{
		{name: "no movement sends nothing"},
		{
			name:     "up is a positive wheel notch",
			notchesY: 1,
			want:     []wheelEvent{{flags: mouseeventfWheel, data: notches(1)}},
		},
		{
			name:     "left is a negative hwheel notch",
			notchesX: 1,
			want:     []wheelEvent{{flags: mouseeventfHWheel, data: notches(-1)}},
		},
		{
			name:     "two notches are two records",
			notchesX: -2,
			want: []wheelEvent{
				{flags: mouseeventfHWheel, data: notches(1)},
				{flags: mouseeventfHWheel, data: notches(1)},
			},
		},
		{
			name:     "both axes send vertical first",
			notchesX: -1,
			notchesY: -1,
			want: []wheelEvent{
				{flags: mouseeventfWheel, data: notches(-1)},
				{flags: mouseeventfHWheel, data: notches(1)},
			},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := wheelEvents(testCase.notchesX, testCase.notchesY, maxWheelRecords)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf(
					"wheelEvents(%d, %d) = %+v, want %+v",
					testCase.notchesX,
					testCase.notchesY,
					got,
					testCase.want,
				)
			}
		})
	}
}

func TestWheelEvents_LongScrollSplit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		notches     int
		maxRecords  int
		wantRecords int
		wantNotches int
	}{
		{"half a page", -5, maxWheelRecords, 5, -5},
		{"more notches than records", 20, maxWheelRecords, 16, 20},
		{"go_top", 10_000, maxWheelRecords, 16, maxWheelNotches},
		{"go_bottom", -10_000, maxWheelRecords, 16, -maxWheelNotches},
		{"more notches than one record holds", 300, 1, 2, 300},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			events := wheelEvents(0, testCase.notches, testCase.maxRecords)
			total := 0

			for _, event := range events {
				// Apps read the low 16 bits, signed.
				delta := int(int16(event.data))
				if delta != int(int32(event.data)) || delta%wheelDelta != 0 {
					t.Errorf("sent %+v, which an application reads as %d", event, delta)
				}

				total += delta / wheelDelta
			}

			if len(events) != testCase.wantRecords || total != testCase.wantNotches {
				t.Errorf("%d records travel %d notches, want %d records and %d notches",
					len(events), total, testCase.wantRecords, testCase.wantNotches)
			}
		})
	}
}

func TestFrameEvents(t *testing.T) {
	t.Parallel()

	for notches, want := range map[int]int{1: 1, 4: 4, -4: 4, 5: 1, 273: 1, 274: 2} {
		if got := len(frameEvents(0, notches)); got != want {
			t.Errorf("frameEvents(0, %d) has %d records, want %d", notches, got, want)
		}
	}
}

// Two full records with no gap between them scroll the wrong way.
func TestSendWheelRecords(t *testing.T) {
	events := wheelEvents(0, -3, maxWheelRecords)

	tests := []struct {
		name     string
		failAt   int // the record that is refused, 0 for none
		wantSent int
	}{
		{name: "all in order", wantSent: len(events)},
		{name: "stops at an error", failAt: 2, wantSent: 2},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var sent []wheelEvent

				start := time.Now()

				err := sendWheelRecords(events, func(flags, data uint32) error {
					if got, want := time.Since(
						start,
					), time.Duration(
						len(sent),
					)*wheelRecordGap; got != want {
						t.Errorf("record %d sent after %v, want %v", len(sent), got, want)
					}

					sent = append(sent, wheelEvent{flags: flags, data: data})
					if len(sent) == testCase.failAt {
						return errRefused
					}

					return nil
				})
				if (err != nil) != (testCase.failAt > 0) {
					t.Errorf("sendWheelRecords() error = %v", err)
				}

				if !slices.Equal(sent, events[:testCase.wantSent]) {
					t.Errorf("sent %+v, want %+v", sent, events[:testCase.wantSent])
				}
			})
		})
	}
}

func TestDragGlidePath_EvenSteps(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		from   image.Point
		target image.Point
		steps  int
		want   []image.Point
	}{
		{
			name:   "an even split reaches the target on the last step",
			from:   image.Point{X: 100, Y: 50},
			target: image.Point{X: 500, Y: 250},
			steps:  4,
			want: []image.Point{
				{X: 200, Y: 100},
				{X: 300, Y: 150},
				{X: 400, Y: 200},
				{X: 500, Y: 250},
			},
		},
		{
			name:   "steps rounding onto one pixel collapse to it",
			from:   image.Point{X: 100, Y: 50},
			target: image.Point{X: 102, Y: 50},
			steps:  4,
			want: []image.Point{
				{X: 101, Y: 50},
				{X: 102, Y: 50},
			},
		},
		{
			name:   "a one pixel glide is the target alone",
			from:   image.Point{X: 100, Y: 50},
			target: image.Point{X: 101, Y: 50},
			steps:  4,
			want:   []image.Point{{X: 101, Y: 50}},
		},
		{
			name:   "one step is the target alone",
			from:   image.Point{X: 100, Y: 50},
			target: image.Point{X: 500, Y: 250},
			steps:  1,
			want:   []image.Point{{X: 500, Y: 250}},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := dragGlidePath(testCase.from, testCase.target, testCase.steps)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("dragGlidePath() = %v, want %v", got, testCase.want)
			}
		})
	}

	if got := dragGlidePath(image.Point{X: 1, Y: 2}, image.Point{X: 1, Y: 2}, 4); got != nil {
		t.Fatalf("no distance gives %v, want nil", got)
	}
}

func TestDragGlidePath_Monotonic(t *testing.T) {
	t.Parallel()

	from := image.Point{X: 40, Y: 900}

	for _, target := range []image.Point{
		{X: 41, Y: 901},
		{X: 45, Y: 905},
		{X: 52, Y: 888},
		{X: 3000, Y: 20},
		{X: 40, Y: 60},
	} {
		previous := 0.0

		for index, step := range dragGlidePath(from, target, dragGlideSteps) {
			traveled := math.Hypot(
				float64(step.X-from.X),
				float64(step.Y-from.Y),
			)

			if traveled < previous {
				t.Fatalf(
					"glide to %v steps backwards at index %d: %v is %g pixels along, after %g",
					target, index, step, traveled, previous,
				)
			}

			previous = traveled
		}
	}
}

// TestDragApproachPoint_ShortFinalMove matters because apps read
// the last move as the drag's end. Windows doubles moves past its mouse
// thresholds.
func TestDragApproachPoint_ShortFinalMove(t *testing.T) {
	t.Parallel()

	from := image.Point{X: 500, Y: 400}

	for _, target := range []image.Point{
		{X: 4000, Y: 400},
		{X: 500, Y: 12},
		{X: 740, Y: 400},
		{X: 3000, Y: 1800},
		{X: 20, Y: 30},
	} {
		approach, split := dragApproachPoint(from, target)
		if !split {
			t.Fatalf("dragApproachPoint(%v, %v) reported no split", from, target)
		}

		landingX := max(target.X-approach.X, approach.X-target.X)
		landingY := max(target.Y-approach.Y, approach.Y-target.Y)

		if landingX > dragLandingApproach || landingY > dragLandingApproach {
			t.Fatalf(
				"landing move to %v is (%d, %d) pixels, want at most %d on each axis",
				target, landingX, landingY, dragLandingApproach,
			)
		}
	}
}

func TestDragApproachPoint_ShortStep(t *testing.T) {
	t.Parallel()

	from := image.Point{X: 500, Y: 400}

	for _, target := range []image.Point{
		{X: 500, Y: 400},
		{X: 501, Y: 400},
		{X: 503, Y: 402},
		{X: 504, Y: 400},
	} {
		_, split := dragApproachPoint(from, target)
		if split {
			t.Fatalf("dragApproachPoint(%v, %v) split a short step", from, target)
		}
	}
}

// TestAbsoluteCoordinate_RoundTrip follows Windows'
// floor(value * size / 65536).
func TestAbsoluteCoordinate_RoundTrip(t *testing.T) {
	t.Parallel()

	// Written out so a wrong production constant can't cancel itself here.
	const windowsAbsoluteDivisor = 65536

	tests := []struct {
		name   string
		origin int
		size   int
	}{
		{name: "single 1080p monitor", origin: 0, size: 1920},
		{name: "monitor left of the primary", origin: -2560, size: 5120},
		{name: "4k pair", origin: 0, size: 7680},
		{name: "odd width", origin: -7, size: 1361},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			for pixel := test.origin; pixel < test.origin+test.size; pixel++ {
				value := absoluteCoordinate(pixel, test.origin, test.size)

				back := test.origin + int(value)*test.size/windowsAbsoluteDivisor
				if back != pixel {
					t.Fatalf("pixel %d maps to %d and back to %d", pixel, value, back)
				}
			}
		})
	}
}

func TestAbsoluteCoordinate_Clamps(t *testing.T) {
	t.Parallel()

	if got := absoluteCoordinate(-50, 0, 1920); got != 0 {
		t.Fatalf("below the desktop = %d, want 0", got)
	}

	if got := absoluteCoordinate(5000, 0, 1920); got != absoluteCoordinate(1919, 0, 1920) {
		t.Fatalf("past the desktop = %d, want the last pixel's value", got)
	}

	if got := absoluteCoordinate(10, 0, 0); got != 0 {
		t.Fatalf("empty desktop = %d, want 0", got)
	}
}
