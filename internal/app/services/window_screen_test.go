package services_test

import (
	"context"
	"image"
	"testing"

	"github.com/y3owk1n/neru/v2/internal/app/services"
	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/ports"
	"github.com/y3owk1n/neru/v2/internal/ports/mocks"
)

func TestFocusedWindow_Screen(t *testing.T) {
	t.Parallel()

	left := image.Rect(0, 0, 1000, 800)
	right := image.Rect(1000, 0, 2000, 800)
	spanning := image.Rect(900, 100, 1700, 500)
	errUnread := derrors.New(derrors.CodeActionFailed, "not read")

	tests := []struct {
		name       string
		window     image.Rectangle
		pointer    image.Point
		pointerErr error
		screensErr error
		want       image.Rectangle
	}{
		{
			name: "under the pointer", window: image.Rect(100, 100, 500, 500),
			want: left,
		},
		{
			name: "on the other display", window: image.Rect(1100, 100, 1500, 500),
			want: right,
		},
		{
			name: "across both, with the pointer inside", window: spanning,
			pointer: image.Pt(950, 200), want: left,
		},
		{
			name: "across both, with the pointer outside", window: spanning,
			pointer: image.Pt(50, 50), want: right,
		},
		{
			name: "across both, with the pointer unread", window: spanning,
			pointerErr: errUnread, want: right,
		},
		{name: "on no display", window: image.Rect(5000, 0, 5500, 500)},
		{name: "empty", window: image.Rectangle{}},
		{
			name: "displays unread, partly under the pointer", window: spanning,
			screensErr: errUnread, want: left,
		},
		{
			name: "displays unread, elsewhere", window: image.Rect(1100, 100, 1500, 500),
			screensErr: errUnread,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			system := &mocks.MockSystemPort{
				CursorPositionFunc: func(context.Context) (image.Point, error) {
					return test.pointer, test.pointerErr
				},
				ScreensFunc: func(context.Context) ([]ports.Screen, error) {
					return []ports.Screen{{Bounds: left}, {Bounds: right}}, test.screensErr
				},
				FocusedWindowBoundsFunc: func(context.Context) (image.Rectangle, bool, error) {
					return test.window, true, nil
				},
			}

			got, _ := services.FocusedWindow(context.Background(), system, left)
			if got.Screen != test.want {
				t.Errorf("window %v is on %v, want %v", test.window, got.Screen, test.want)
			}
		})
	}
}

// screenOnlySystem knows the focused window's display, but not its position.
type screenOnlySystem struct {
	*mocks.MockSystemPort

	screen image.Rectangle
}

func (s screenOnlySystem) FocusedWindowScreen(context.Context) (image.Rectangle, bool) {
	return s.screen, !s.screen.Empty()
}

func TestFocusedWindow(t *testing.T) {
	t.Parallel()

	left := image.Rect(0, 0, 1000, 800)
	right := image.Rect(1000, 0, 2000, 800)
	errUnread := derrors.New(derrors.CodeNotSupported, "no window source")

	tests := []struct {
		name     string
		window   image.Rectangle
		err      error
		reported image.Rectangle
		want     services.FocusedArea
		wantErr  bool
	}{
		{
			name: "past its display's edge", window: image.Rect(1800, 100, 2300, 500),
			want: services.FocusedArea{Window: image.Rect(1800, 100, 2300, 500), Screen: right},
		},
		{
			name: "position before the reported display", window: image.Rect(100, 100, 500, 500),
			reported: right,
			want:     services.FocusedArea{Window: image.Rect(100, 100, 500, 500), Screen: left},
		},
		{
			name: "only the display is known", err: errUnread, reported: right,
			want: services.FocusedArea{Screen: right},
		},
		{name: "nothing is known", err: errUnread, wantErr: true},
		{name: "nothing has focus"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			system := screenOnlySystem{
				MockSystemPort: &mocks.MockSystemPort{
					ScreensFunc: func(context.Context) ([]ports.Screen, error) {
						return []ports.Screen{{Bounds: left}, {Bounds: right}}, nil
					},
					FocusedWindowBoundsFunc: func(context.Context) (image.Rectangle, bool, error) {
						return test.window, !test.window.Empty(), test.err
					},
				},
				screen: test.reported,
			}

			got, err := services.FocusedWindow(context.Background(), system, left)
			if got != test.want || (err != nil) != test.wantErr {
				t.Errorf("FocusedWindow() = %v, %v, want %v, error %v",
					got, err, test.want, test.wantErr)
			}
		})
	}
}
