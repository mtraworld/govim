package modes

import (
	"context"
	"image"
	"testing"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/app/services"
	"github.com/y3owk1n/neru/v2/internal/config"
	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/domain"
	"github.com/y3owk1n/neru/v2/internal/domain/modecmd"
	"github.com/y3owk1n/neru/v2/internal/ports"
	portmocks "github.com/y3owk1n/neru/v2/internal/ports/mocks"
)

func newCaptureScopeHandler(bundleID string, bundleErr error) *handlerState {
	return &handlerState{
		ctx:    context.Background(),
		logger: zap.NewNop(),
		actionService: services.NewActionService(
			&portmocks.MockAccessibilityPort{
				FocusedAppBundleIDFunc: func(context.Context) (string, error) {
					return bundleID, bundleErr
				},
			},
			&portmocks.MockMousePort{},
			&portmocks.MockOverlayPort{},
			&portmocks.MockSystemPort{},
			zap.NewNop(),
		),
	}
}

func TestResolveCaptureScope_Precedence(t *testing.T) {
	window := domain.CaptureScopeWindow
	withOverride := config.GridConfig{
		CaptureScope: domain.CaptureScopeScreen,
		AppConfigs: []config.AppConfig{
			{BundleID: "com.example.Windowed", CaptureScope: domain.CaptureScopeWindow},
		},
	}

	tests := []struct {
		name       string
		section    config.GridConfig
		activation modecmd.Activation
		bundleID   string
		bundleErr  error
		want       string
	}{
		{
			name:    "the section alone",
			section: config.GridConfig{CaptureScope: domain.CaptureScopeScreen},
			want:    domain.CaptureScopeScreen,
		},
		{
			name:     "the focused app's entry shadows the section",
			section:  withOverride,
			bundleID: "com.example.Windowed",
			want:     domain.CaptureScopeWindow,
		},
		{
			name:     "an app without an entry gets the section's",
			section:  withOverride,
			bundleID: "com.example.Other",
			want:     domain.CaptureScopeScreen,
		},
		{
			name:      "a failed app lookup leaves the section's in force",
			section:   withOverride,
			bundleErr: derrors.New(derrors.CodeNotSupported, "no focused app"),
			want:      domain.CaptureScopeScreen,
		},
		{
			name:       "the flag shadows everything",
			section:    config.GridConfig{CaptureScope: domain.CaptureScopeScreen},
			activation: modecmd.Activation{CaptureScope: &window},
			want:       domain.CaptureScopeWindow,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := newCaptureScopeHandler(test.bundleID, test.bundleErr)

			got := handler.resolveCaptureScope(domain.ModeNameGrid, test.activation, &test.section)
			if got != test.want {
				t.Fatalf("scope = %q, want %q", got, test.want)
			}
		})
	}
}

func TestCaptureArea(t *testing.T) {
	pointerScreen := image.Rect(0, 0, 1000, 800)
	other := image.Rect(1000, 0, 3000, 1600)

	tests := []struct {
		name       string
		scope      string
		window     image.Rectangle
		focused    bool
		err        error
		wantScreen image.Rectangle
		wantRegion image.Rectangle
	}{
		{
			name:  "the screen scope ignores the window",
			scope: domain.CaptureScopeScreen, window: image.Rect(1100, 100, 1500, 500),
			focused: true, wantScreen: pointerScreen, wantRegion: pointerScreen,
		},
		{
			name:  "the focused window under the pointer, where it is",
			scope: domain.CaptureScopeWindow, window: image.Rect(100, 100, 500, 500),
			focused: true, wantScreen: pointerScreen, wantRegion: image.Rect(100, 100, 500, 500),
		},
		{
			name:  "the focused window on another display",
			scope: domain.CaptureScopeWindow, window: image.Rect(1100, 100, 1500, 500),
			focused: true, wantScreen: other, wantRegion: image.Rect(1100, 100, 1500, 500),
		},
		{
			name:  "the whole display of a window elsewhere",
			scope: domain.CaptureScopeFocusedScreen, window: image.Rect(1100, 100, 1500, 500),
			focused: true, wantScreen: other, wantRegion: other,
		},
		{
			name:       "the focused_screen scope with nothing focused",
			scope:      domain.CaptureScopeFocusedScreen,
			wantScreen: pointerScreen,
			wantRegion: pointerScreen,
		},
		{
			name:  "a window off the edge is cut to its display",
			scope: domain.CaptureScopeWindow, window: image.Rect(2800, 1500, 3400, 2000),
			focused: true, wantScreen: other, wantRegion: image.Rect(2800, 1500, 3000, 1600),
		},
		{
			name:  "a window on no display falls back to the pointer's",
			scope: domain.CaptureScopeWindow, window: image.Rect(5000, 0, 5500, 500),
			focused: true, wantScreen: pointerScreen, wantRegion: pointerScreen,
		},
		{
			name:  "nothing focused falls back to the pointer's display",
			scope: domain.CaptureScopeWindow, wantScreen: pointerScreen, wantRegion: pointerScreen,
		},
		{
			name:  "a platform without a window source falls back to the pointer's display",
			scope: domain.CaptureScopeWindow, focused: true,
			err:        derrors.New(derrors.CodeNotSupported, "no window source"),
			wantScreen: pointerScreen, wantRegion: pointerScreen,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := &handlerState{
				ctx:    context.Background(),
				logger: zap.NewNop(),
				system: &portmocks.MockSystemPort{
					ScreenBoundsFunc: func(context.Context) (image.Rectangle, error) {
						return pointerScreen, nil
					},
					ScreensFunc: func(context.Context) ([]ports.Screen, error) {
						return []ports.Screen{{Bounds: pointerScreen}, {Bounds: other}}, nil
					},
					FocusedWindowBoundsFunc: func(context.Context) (image.Rectangle, bool, error) {
						return test.window, test.focused, test.err
					},
				},
			}

			screen, region := handler.captureArea(domain.ModeNameGrid, test.scope)
			if screen != test.wantScreen || region != test.wantRegion {
				t.Fatalf("captureArea() = %v, %v, want %v, %v",
					screen, region, test.wantScreen, test.wantRegion)
			}
		})
	}
}
