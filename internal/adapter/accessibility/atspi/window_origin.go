//go:build linux

package atspi

import (
	"image"
	"os"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform"
	"github.com/y3owk1n/neru/v2/internal/adapter/platform/linux"
	"github.com/y3owk1n/neru/v2/internal/derrors"
)

// Origin sources for Wayland. A Wayland client can't know its position, so
// AT-SPI reports window coordinates and a per-compositor source gives the
// screen origin. KWin pushes it over D-Bus. niri, Sway, Hyprland and Umbriel
// answer via
// [github.com/y3owk1n/neru/v2/internal/adapter/platform/compositorcli]. Every
// source falls back to window coordinates, but keeps "no origin" (routine)
// apart from a failed query (fixable).

// coordPairLen is the length of an [x,y] or [w,h] pair in compositor JSON.
const coordPairLen = 2

// reportOriginFailure warns that the window position is unknown and hints will
// be misplaced. It runs every activation, so a repeated reason goes to debug.
func (c *Client) reportOriginFailure(err error) {
	reason := derrors.Message(err)

	if previous := c.originFailure.Load(); previous != nil && *previous == reason {
		c.logger.Debug("Focused window position still unavailable", zap.Error(err))

		return
	}

	c.originFailure.Store(&reason)

	c.logger.Warn(
		"Could not read the focused window's position; hints may be offset",
		zap.Error(err),
	)
}

// monitorOrigin returns the corner of the monitor the focused window is on, for
// an app that does not know where its window is. Such an app reports the same
// frame in screen and window coordinates. XWayland apps report the real
// position, and Qt reports the monitor's corner.
func (c *Client) monitorOrigin(inScreen, inWindow image.Rectangle) (image.Point, bool) {
	if inScreen != inWindow {
		return image.Point{}, false
	}

	monitor, known, err := c.focusedMonitor()
	if err != nil {
		c.logger.Debug("Could not read the focused window's monitor", zap.Error(err))

		return image.Point{}, false
	}

	return monitor.Min, known
}

// clearOriginFailure forgets the last reason, so a later failure warns again.
// Any answer clears it, even one with no origin.
func (c *Client) clearOriginFailure() { c.originFailure.Store(nil) }

// windowOriginSizeTolerance is the max difference in px, per side, between the
// compositor's window size and the AT-SPI frame. Past it the origin belongs to
// another window. Qt matches exactly, GTK with CSD can be off by a title bar.
const windowOriginSizeTolerance = 32

// absInt returns the absolute value of v.
func absInt(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

// windowFrame is the AT-SPI frame an origin is asked for, so a source can
// check its focused window is the one being walked.
type windowFrame struct {
	// Width and Height are the frame's AT-SPI extents.
	Width, Height int

	// FocusedAppID and FocusedTitle are the focused identity at selection.
	// Empty on X11 and GNOME. Empty is not a mismatch, so sources go on to the
	// size check.
	FocusedAppID string
	FocusedTitle string

	// moveToProcess moves the walk to the process that owns the focused window
	// and returns its frame. Nil keeps this one.
	moveToProcess func(pid int) windowFrame

	// fitToWindow takes the compositor's size for the window. See sized.
	fitToWindow func(size image.Point) windowFrame
}

// sized returns the frame to check the focused window against, given the
// window's size. A shadow the app drew is left out of it. A source calls this
// once the window is known to be frame's, even if it then has no origin to give.
func (f windowFrame) sized(width, height int) windowFrame {
	if f.fitToWindow == nil {
		return f
	}

	return f.fitToWindow(image.Pt(width, height))
}

// inProcess returns the frame to check the focused window against, given the
// window's pid. A source that knows the pid calls it before the size check.
// pid is 0 when unknown.
func (f windowFrame) inProcess(pid int) windowFrame {
	if pid == 0 || f.moveToProcess == nil {
		return f
	}

	return f.moveToProcess(pid)
}

// windowOriginSource gives the focused window's screen origin, to offset
// AT-SPI window coordinates.
type windowOriginSource interface {
	// start does one time setup. Best effort, logs failures.
	start()
	// originFor returns the focused window's screen origin if that window is
	// frame's. ok false with nil error means no origin (nothing focused,
	// another window, tiled niri). An error means the source failed, which
	// the user can fix. Both fall back to unoffset coordinates.
	originFor(frame windowFrame) (origin image.Point, ok bool, err error)
}

// noWindowOrigin is the source for X11, where AT-SPI already reports screen
// coordinates, and for Wayland compositors with no geometry source. It never
// reports an origin.
type noWindowOrigin struct {
	logger  *zap.Logger
	backend platform.LinuxBackend
}

func newNoWindowOrigin(logger *zap.Logger, backend platform.LinuxBackend) noWindowOrigin {
	if logger == nil {
		logger = zap.NewNop()
	}

	return noWindowOrigin{logger: logger.Named("accessibility.windoworigin"), backend: backend}
}

func (s noWindowOrigin) start() {
	s.logger.Debug(
		"No window-origin source for this backend; hint coordinates stay window-relative",
		zap.String("backend", s.backend.String()),
	)
}

// originFor returns no origin on X11, which is correct. On Wayland without a
// source (River, Wayfire) it returns CodeNotSupported, per "Stubs are loud" in
// internal/adapter/platform/AGENTS.md.
func (s noWindowOrigin) originFor(frame windowFrame) (image.Point, bool, error) {
	if s.backend == platform.BackendX11 {
		frame.inProcess(linux.X11FocusedWindowPID())

		return image.Point{}, false, nil
	}

	return image.Point{}, false, derrors.New(
		derrors.CodeNotSupported,
		"no window-origin source on linux backend "+s.backend.String()+
			": this compositor exposes no way to ask where the focused window is",
	)
}

// focusedMonitorSource returns what tells the focused window's monitor. Only
// zwlr_foreign_toplevel_manager_v1 does.
func focusedMonitorSource(backend platform.LinuxBackend) func() (image.Rectangle, bool, error) {
	if backend == platform.BackendWaylandWlroots || backend == platform.BackendWaylandKDE {
		return linux.WaylandFocusedWindowScreen
	}

	return func() (image.Rectangle, bool, error) { return image.Rectangle{}, false, nil }
}

// newWindowOriginSource picks the geometry source for backend. The backend
// decides first because the KWin bridge is costly and must not start on X11
// (#1430). Compositor sockets are read only for wlroots.
func newWindowOriginSource(backend platform.LinuxBackend, logger *zap.Logger) windowOriginSource {
	switch backend {
	case platform.BackendWaylandKDE:
		return newKWinOriginSource(logger)
	case platform.BackendWaylandWlroots:
		return newWlrootsOriginSource(logger)
	case platform.BackendWaylandCOSMIC:
		return newCosmicOriginSource(logger)
	case platform.BackendWaylandGNOME:
		return newGNOMEOriginSource(logger)
	case platform.BackendX11,
		platform.BackendWaylandOther,
		platform.BackendUnknown:
		return newNoWindowOrigin(logger, backend)
	}

	return newNoWindowOrigin(logger, backend)
}

// newWlrootsOriginSource picks the wlroots source by the compositor's IPC
// socket variable.
func newWlrootsOriginSource(logger *zap.Logger) windowOriginSource {
	switch {
	case os.Getenv("NIRI_SOCKET") != "":
		return newNiriOriginSource(logger)
	case os.Getenv("SWAYSOCK") != "" || os.Getenv("SCROLLSOCK") != "":
		return newSwayOriginSource(logger)
	case os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "":
		return newHyprlandOriginSource(logger)
	case os.Getenv("UMBRIEL_SOCKET") != "":
		return newUmbrielOriginSource(logger)
	default:
		return newNoWindowOrigin(logger, platform.BackendWaylandWlroots)
	}
}
