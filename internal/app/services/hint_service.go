package services

import (
	"context"
	"image"
	"slices"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/config"
	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/domain"
	"github.com/y3owk1n/neru/v2/internal/domain/element"
	"github.com/y3owk1n/neru/v2/internal/domain/hint"
	"github.com/y3owk1n/neru/v2/internal/ports"
)

// HintService collects elements and labels them as hints. Generators are
// cached per label direction, so --label-direction needn't rebuild one. The
// configured direction is the default.
type HintService struct {
	BaseService

	mu               sync.RWMutex
	generators       map[string]hint.Generator // keyed by label direction
	defaultGenerator hint.Generator
	config           config.HintsConfig
	logger           *zap.Logger
	vision           ports.VisionPort
	// visionNotice is the last vision-unavailable reason shown, so it isn't
	// repeated every activation.
	visionNotice string
}

// NewHintService creates a hint service with generator as the default.
// Register other label directions with UpdateGenerator.
func NewHintService(
	accessibility ports.AccessibilityPort,
	overlay ports.OverlayPort,
	system ports.SystemPort,
	generator hint.Generator,
	config config.HintsConfig,
	logger *zap.Logger,
	vision ports.VisionPort,
) *HintService {
	if logger == nil {
		logger = zap.NewNop()
	}

	generators := make(map[string]hint.Generator)

	if generator != nil {
		generators[generator.LabelDirection().String()] = generator
	}

	return &HintService{
		BaseService:      NewBaseService(accessibility, overlay, system),
		generators:       generators,
		defaultGenerator: generator,
		config:           config,
		logger:           logger.Named("service.hints"),
		vision:           vision,
	}
}

// GenerateHints collects clickable elements and labels them without drawing,
// so modes can filter and position hints first. A non-empty bundleID skips
// the focused-app lookup, and non-empty overrides win over config. A failed
// capture strategy is logged and the other elements are kept.
func (s *HintService) GenerateHints(
	ctx context.Context,
	filterRoles []string,
	filterTextContains []string,
	bundleID string,
	strategyOverride string,
	captureScopeOverride string,
	labelDirectionOverride string,
	splitWord bool,
) ([]*hint.Interface, error) {
	return s.generate(ctx, filterRoles, filterTextContains, bundleID,
		strategyOverride, captureScopeOverride, labelDirectionOverride, splitWord, false)
}

// ProbeHints is GenerateHints for callers that report hints. A failed capture
// is returned as an error, so it can't read as an empty scan.
func (s *HintService) ProbeHints(
	ctx context.Context,
	filterRoles []string,
	filterTextContains []string,
	bundleID string,
	strategyOverride string,
	captureScopeOverride string,
	labelDirectionOverride string,
	splitWord bool,
) ([]*hint.Interface, error) {
	return s.generate(ctx, filterRoles, filterTextContains, bundleID,
		strategyOverride, captureScopeOverride, labelDirectionOverride, splitWord, true)
}

// SnapScan is a scan request from `neru action snap`. Empty fields fall back
// to the focused app's config.
type SnapScan struct {
	// Roles and Text filter like hints --role and --text.
	Roles []string
	Text  []string
	// Strategy overrides the configured strategy.
	Strategy string
	// Region, if set, is added to the capture_scope area a capture strategy
	// scans.
	Region image.Rectangle
	// Display, if set, is the one the open mode is on. A capture strategy
	// scans it when the capture_scope area is on another.
	Display image.Rectangle
	// OverlayDrawn says a mode is on screen. A capture strategy is refused if
	// its capture would include Neru's overlay.
	OverlayDrawn bool
	// BundleID is the focused app. Empty means look it up.
	BundleID string
}

// SnapCandidates collects the unlabeled elements hints would show, for
// `neru action snap`. A failed capture is an error, as for ProbeHints.
func (s *HintService) SnapCandidates(
	ctx context.Context,
	scan SnapScan,
) ([]*element.Element, error) {
	elements, _, err := s.collect(ctx, collectRequest{
		filterRoles:        scan.Roles,
		filterTextContains: scan.Text,
		bundleID:           scan.BundleID,
		strategy:           scan.Strategy,
		strict:             true,
		region:             scan.Region,
		display:            scan.Display,
		refuseOwnWindows:   scan.OverlayDrawn,
	})

	return elements, err
}

// LabelElements labels caller-supplied elements using bundleID's label
// direction, or labelDirectionOverride if set.
func (s *HintService) LabelElements(
	ctx context.Context,
	elements []*element.Element,
	bundleID string,
	labelDirectionOverride string,
) ([]*hint.Interface, error) {
	labelDirection := labelDirectionOverride
	if labelDirection == "" {
		s.mu.RLock()
		labelDirection = s.config.LabelDirectionForApp(bundleID)
		s.mu.RUnlock()
	}

	return s.labelElements(ctx, elements, labelDirection)
}

// UpdateConfig replaces the hints config.
func (s *HintService) UpdateConfig(config config.HintsConfig) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.config = config

	s.logger.Debug("Hints configuration updated",
		zap.Bool("include_menubar", config.IncludeMenubarHints),
		zap.Bool("include_dock", config.IncludeDockHints),
		zap.Bool("include_nc", config.IncludeNCHints),
		zap.Bool("include_stage_manager", config.IncludeStageManagerHints),
		zap.Bool("include_pip", config.IncludePIPHints),
		zap.Bool("include_screen_capture", config.IncludeScreenCaptureHints))
}

// CaptureShowsOwnWindows reports whether a screen capture would include Neru's
// windows. False with no vision port.
func (s *HintService) CaptureShowsOwnWindows() bool {
	return s.vision != nil && !s.vision.CaptureExcludesOwnWindows()
}

// readTextPadding widens a hint's box before ReadText reads it. A segment box
// ends at its glyphs, and yomi misses glyphs cut at the edge.
const readTextPadding = 4

// ReadText reads one screen region for copy_text. CodeNotSupported with no
// vision port, or where the capture would read the hint labels too.
func (s *HintService) ReadText(ctx context.Context, rect image.Rectangle) (string, error) {
	if s.vision == nil {
		return "", derrors.New(derrors.CodeNotSupported, "text reading needs a vision backend")
	}

	if s.CaptureShowsOwnWindows() {
		return "", derrors.New(
			derrors.CodeNotSupported,
			"the capture would read Neru's own overlay",
		)
	}

	return s.vision.ReadText(ctx, s.padOnScreen(ctx, rect))
}

// Generator returns the generator for a label direction, or the default when
// direction is empty or unregistered (e.g. just after a config reload).
func (s *HintService) Generator(direction string) hint.Generator {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if direction != "" {
		if g, ok := s.generators[direction]; ok {
			return g
		}
	}

	return s.defaultGenerator
}

// UpdateGenerator registers a generator for its label direction. The first
// one becomes the default, and a later one for the default's direction
// replaces it, so a `hint_characters` reload updates the default too. Nil is
// ignored.
func (s *HintService) UpdateGenerator(_ context.Context, generator hint.Generator) {
	if generator == nil {
		s.logger.Warn("Attempted to set nil generator, ignoring")

		return
	}

	direction := generator.LabelDirection().String()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.defaultGenerator == nil ||
		s.defaultGenerator.LabelDirection() == generator.LabelDirection() {
		s.defaultGenerator = generator
	}

	s.generators[direction] = generator

	s.logger.Debug("Hint generator updated", zap.String("direction", direction))
}

// MissionControlActive reports whether a scan sees Mission Control.
func (s *HintService) MissionControlActive() bool {
	reporter, ok := s.accessibility.(ports.MissionControlReporter)

	return ok && reporter.MissionControlActive()
}

// generate backs GenerateHints and ProbeHints. strict returns a failed capture
// as an error.
func (s *HintService) generate(
	ctx context.Context,
	filterRoles []string,
	filterTextContains []string,
	bundleID string,
	strategyOverride string,
	captureScopeOverride string,
	labelDirectionOverride string,
	splitWord bool,
	strict bool,
) ([]*hint.Interface, error) {
	elements, bundleID, err := s.collect(ctx, collectRequest{
		filterRoles:        filterRoles,
		filterTextContains: filterTextContains,
		bundleID:           bundleID,
		strategy:           strategyOverride,
		captureScope:       captureScopeOverride,
		splitWord:          splitWord,
		strict:             strict,
		// Only reporting callers show identifier and focus.
		readState: strict,
	})
	if err != nil || len(elements) == 0 {
		return nil, err
	}

	return s.LabelElements(ctx, elements, bundleID, labelDirectionOverride)
}

// readsSupplementary reports whether filter asks for anything outside the
// focused window.
func readsSupplementary(filter ports.ElementFilter) bool {
	return filter.IncludeMenubar || filter.IncludeDock ||
		filter.IncludeNotificationCenter || filter.IncludeStageManager ||
		filter.IncludePIP || filter.IncludeScreenCapture
}

// windowDisplay returns the display hints will open on, the focused window's.
// Empty means the pointer's display. That is the case with the screen scope,
// during Mission Control, on a single display, and when no window is found.
func (s *HintService) windowDisplay(ctx context.Context, captureScope string) image.Rectangle {
	if captureScope == domain.CaptureScopeScreen || s.MissionControlActive() {
		return image.Rectangle{}
	}

	screens, err := s.system.Screens(ctx)
	if err != nil || len(screens) <= 1 {
		return image.Rectangle{}
	}

	pointerScreen, err := s.system.ScreenBounds(ctx)
	if err != nil {
		return image.Rectangle{}
	}

	area, _ := FocusedWindow(ctx, s.system, pointerScreen)

	return area.Screen
}

// collectRequest selects what a scan collects. Empty overrides fall back to
// the focused app's config.
type collectRequest struct {
	filterRoles        []string
	filterTextContains []string
	// bundleID skips the focused-app lookup when set.
	bundleID     string
	strategy     string
	captureScope string
	splitWord    bool
	// strict returns a failed capture as an error.
	strict bool
	// readState reads each element's identifier and focus.
	readState bool
	// region and display are SnapScan's.
	region  image.Rectangle
	display image.Rectangle
	// refuseOwnWindows refuses a capture that would include Neru's windows.
	refuseOwnWindows bool
}

// collect runs a scan and returns its elements and the resolved bundle ID.
func (s *HintService) collect(
	ctx context.Context,
	req collectRequest,
) ([]*element.Element, string, error) {
	// Don't hold this across the strategy switch. degradeCapture takes s.mu
	// for writing, and RWMutex isn't reentrant, so it would self-deadlock.
	s.mu.RLock()
	cfg := s.config
	s.mu.RUnlock()

	bundleID := req.bundleID
	if bundleID == "" {
		var bundleIDErr error

		bundleID, bundleIDErr = s.accessibility.FocusedAppBundleID(ctx)
		if bundleIDErr != nil {
			s.logger.Debug(
				"Failed to get focused app bundle ID for hints roles",
				zap.Error(bundleIDErr),
			)
		}
	}

	filter, usable := s.hintFilter(cfg, bundleID, req.filterRoles, req.filterTextContains)
	if !usable {
		return nil, bundleID, nil
	}

	filter.ReadElementState = req.readState

	strategy := cfg.StrategyForApp(bundleID)
	if req.strategy != "" {
		strategy = req.strategy
	}

	captureScope := cfg.CaptureScopeForApp(bundleID)
	if req.captureScope != "" {
		captureScope = req.captureScope
	}

	if req.splitWord && strategy != domain.StrategyVision {
		return nil, bundleID, derrors.New(
			derrors.CodeInvalidInput,
			"--split-word is only supported when resolved strategy is 'vision'",
		)
	}

	if req.refuseOwnWindows && strategy != domain.StrategyAXTree && s.CaptureShowsOwnWindows() {
		return nil, bundleID, derrors.Newf(
			derrors.CodeNotSupported,
			"the %s strategy cannot scan while a mode is on screen here, "+
				"because the capture would read Neru's own overlay",
			strategy,
		)
	}

	var (
		elements   []*element.Element
		genErr     error
		captureErr error
	)

	filter.Display = req.display
	if filter.Display.Empty() && readsSupplementary(filter) {
		filter.Display = s.windowDisplay(ctx, captureScope)
	}

	area := detectionArea{scope: captureScope, region: req.region, display: req.display}

	switch strategy {
	case domain.StrategyVision:
		elements, captureErr = s.generateHintsVision(
			ctx,
			filter,
			area,
			cfg.Vision,
			req.splitWord,
		)
	case domain.StrategyContour:
		elements, captureErr = s.generateHintsFromPixels(
			ctx, filter, area, strategy,
			time.Duration(cfg.Contour.RequestTimeoutMS)*time.Millisecond,
			func(ctx context.Context, region image.Rectangle) ([]*element.Element, error) {
				return s.vision.DetectContours(ctx, region, cfg.Contour)
			},
		)
	case domain.StrategySegment:
		elements, captureErr = s.generateHintsFromPixels(
			ctx, filter, area, strategy, segmentTimeout,
			func(ctx context.Context, region image.Rectangle) ([]*element.Element, error) {
				return s.vision.DetectSegments(ctx, region, cfg.Segment)
			},
		)
	default:
		elements, genErr = s.generateHintsAX(ctx, filter)
	}

	if genErr != nil {
		return nil, bundleID, genErr
	}

	if captureErr != nil {
		if req.strict {
			return nil, bundleID, captureErr
		}

		s.degradeCapture(ctx, strategy, captureErr)
	}

	if len(elements) == 0 {
		s.logger.Debug("No clickable elements found")

		return nil, bundleID, nil
	}

	s.logger.Debug("Found clickable elements", zap.Int("count", len(elements)))

	return elements, bundleID, nil
}

// generateHintsAX collects elements from the accessibility tree.
func (s *HintService) generateHintsAX(
	ctx context.Context,
	filter ports.ElementFilter,
) ([]*element.Element, error) {
	axStart := time.Now()

	elements, err := s.accessibility.ClickableElements(ctx, filter)
	if err != nil {
		return nil, derrors.WrapAccessibilityFailed(err, "get clickable elements")
	}

	s.logger.Debug("Accessibility tree scanned",
		zap.Duration("duration", time.Since(axStart)),
		zap.Int("element_count", len(elements)))

	return elements, nil
}

// generateHintsVision collects window elements by vision and system surfaces
// (menubar, dock, etc.) from the accessibility tree.
func (s *HintService) generateHintsVision(
	ctx context.Context,
	filter ports.ElementFilter,
	area detectionArea,
	visionConfig config.HintsVisionConfig,
	splitWord bool,
) ([]*element.Element, error) {
	allElements := s.supplementaryElements(ctx, filter)

	if s.vision == nil {
		s.logger.Warn("Vision strategy selected but vision port is unavailable")

		return allElements, nil
	}

	windowBounds, ok := s.resolveDetectionBounds(ctx, area)
	if !ok {
		return allElements, nil
	}

	visionStart := time.Now()

	windowElements, visionErr := s.vision.DetectElements(
		ctx,
		windowBounds,
		visionConfig,
		splitWord,
	)
	if visionErr != nil {
		return allElements, visionErr
	}

	s.logger.Debug("Vision detection finished",
		zap.Duration("duration", time.Since(visionStart)),
		zap.Int("count", len(windowElements)))

	terms := textTerms(filter)

	// Filter vision elements by role and text.
	for _, element := range windowElements {
		if len(filter.Roles) > 0 && !slices.Contains(filter.Roles, element.Role()) {
			continue
		}

		if len(terms) > 0 && !hasTextTerm(element, terms) {
			continue
		}

		allElements = append(allElements, element)
	}

	return allElements, nil
}

// textTerms returns filter's text terms in lower case, without empty ones.
func textTerms(filter ports.ElementFilter) []string {
	var terms []string

	for _, term := range append([]string{filter.TitleContains}, filter.TextContainsList...) {
		if term != "" {
			terms = append(terms, strings.ToLower(term))
		}
	}

	return terms
}

// hasTextTerm reports whether elem's text contains any of terms. It matches as
// the accessibility adapter does, which never sees captured elements.
func hasTextTerm(elem *element.Element, terms []string) bool {
	texts := []string{elem.Title(), elem.Description(), elem.Value(), elem.SearchText()}

	for _, text := range texts {
		lowered := strings.ToLower(text)

		for _, term := range terms {
			if strings.Contains(lowered, term) {
				return true
			}
		}
	}

	return false
}

// supplementaryElements collects the include_* system surfaces (menubar, dock,
// notification center, stage manager) from the accessibility tree. It skips
// the window, which the capture strategy scans, and ignores the role filter.
func (s *HintService) supplementaryElements(
	ctx context.Context,
	filter ports.ElementFilter,
) []*element.Element {
	supplementStart := time.Now()
	supplementFilter := filter
	supplementFilter.Roles = nil
	supplementFilter.SkipWindowElements = true

	supplementElements, err := s.accessibility.ClickableElements(ctx, supplementFilter)
	if err != nil {
		s.logger.Debug("Failed to get supplementary elements via AX", zap.Error(err))

		return nil
	}

	s.logger.Debug("Supplementary elements collected",
		zap.Duration("duration", time.Since(supplementStart)),
		zap.Int("count", len(supplementElements)))

	return supplementElements
}

// segmentTimeout bounds one segment pass, capture included. Detection takes
// milliseconds, so this only catches a stalled capture backend.
const segmentTimeout = 2 * time.Second

// generateHintsFromPixels is generateHintsVision with a pixel detector. detect
// runs on the scan region under timeout.
func (s *HintService) generateHintsFromPixels(
	ctx context.Context,
	filter ports.ElementFilter,
	area detectionArea,
	strategy string,
	timeout time.Duration,
	detect func(context.Context, image.Rectangle) ([]*element.Element, error),
) ([]*element.Element, error) {
	allElements := s.supplementaryElements(ctx, filter)

	if s.vision == nil {
		s.logger.Warn("Capture strategy selected but vision port is unavailable",
			zap.String("strategy", strategy))

		return allElements, nil
	}

	// These elements have no text, so none could match.
	if terms := textTerms(filter); len(terms) > 0 {
		s.logger.Warn("Strategy reads no text, so a text filter matches nothing in the window",
			zap.String("strategy", strategy),
			zap.Int("term_count", len(terms)))

		return allElements, nil
	}

	windowBounds, ok := s.resolveDetectionBounds(ctx, area)
	if !ok {
		return allElements, nil
	}

	detectCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	started := time.Now()

	elements, err := detect(detectCtx, windowBounds)
	if err != nil {
		return allElements, err
	}

	s.logger.Debug("Pixel detection finished",
		zap.String("strategy", strategy),
		zap.Duration("duration", time.Since(started)),
		zap.Int("count", len(elements)))

	return append(allElements, elements...), nil
}

// degradeCapture logs a failed capture so hints mode can still open.
// CodeNotSupported also notifies the user, since off macOS the overlay would
// otherwise be empty with no visible cause (ADR 0002).
func (s *HintService) degradeCapture(ctx context.Context, strategy string, err error) {
	s.logger.Warn("Failed to detect elements", zap.String("strategy", strategy), zap.Error(err))

	if derrors.IsNotSupported(err) {
		s.notifyVisionUnavailable(ctx, err.Error())
	}
}

// detectionArea is what a capture strategy is asked to scan: the capture_scope
// area, plus region if set. display is the one the open mode is on, or empty.
type detectionArea struct {
	scope   string
	region  image.Rectangle
	display image.Rectangle
}

// resolveDetectionBounds returns the region a capture strategy scans for area.
// It's never cropped to region, since the pixel detectors miss a control cut
// through its outline.
func (s *HintService) resolveDetectionBounds(
	ctx context.Context,
	area detectionArea,
) (image.Rectangle, bool) {
	bounds, resolved := s.scopeBounds(ctx, area.scope)
	if !area.display.Empty() && !bounds.Overlaps(area.display) {
		bounds, resolved = area.display, true
	}

	if area.region.Empty() {
		return bounds, resolved
	}

	if !resolved {
		return area.region, true
	}

	return bounds.Union(area.region), true
}

// scopeBounds returns the area captureScope names, or the active screen when no
// focused window is found. A failed window read is logged at warn.
func (s *HintService) scopeBounds(
	ctx context.Context,
	captureScope string,
) (image.Rectangle, bool) {
	screenBounds, screenErr := s.system.ScreenBounds(ctx)

	if captureScope != domain.CaptureScopeScreen {
		area, areaErr := FocusedWindow(ctx, s.system, screenBounds)

		switch {
		case areaErr != nil:
			s.logger.Warn(
				"Could not read the focused window, scanning the whole screen instead",
				zap.Error(areaErr),
			)
		case area.Screen.Empty():
			s.logger.Debug("No focused window, scanning the whole screen")
		case captureScope == domain.CaptureScopeFocusedScreen || area.Window.Empty():
			return area.Screen, true
		default:
			region, visible := s.clipToScreens(ctx, area.Window)
			if visible {
				return region, true
			}
		}
	}

	if screenErr != nil {
		s.logger.Warn("Failed to get screen bounds for detection", zap.Error(screenErr))

		return image.Rectangle{}, false
	}

	return screenBounds, true
}

// padOnScreen widens rect by readTextPadding and clips it to the screen that
// holds it. Linux and Windows refuse a capture that runs past the edge. It
// returns rect unchanged when no single screen holds it.
func (s *HintService) padOnScreen(ctx context.Context, rect image.Rectangle) image.Rectangle {
	screens, err := s.system.Screens(ctx)
	if err != nil {
		return rect
	}

	for _, screen := range screens {
		if rect.In(screen.Bounds) {
			return rect.Inset(-readTextPadding).Intersect(screen.Bounds)
		}
	}

	return rect
}

// clipToScreens returns the bounding box of window's on-screen parts, and
// false when none is visible. Linux capture backends refuse a region past a
// screen edge, even by a 1px frame. Clipping is per screen, since wlroots and
// the portal capture one output at a time. If screens can't be listed, window
// is returned as is.
func (s *HintService) clipToScreens(
	ctx context.Context,
	window image.Rectangle,
) (image.Rectangle, bool) {
	screens, err := s.system.Screens(ctx)
	if err != nil || len(screens) == 0 {
		s.logger.Debug("Could not list the screens, scanning the focused window uncut",
			zap.Error(err))

		return window, true
	}

	var onScreen image.Rectangle
	for _, screen := range screens {
		onScreen = onScreen.Union(window.Intersect(screen.Bounds))
	}

	return onScreen, !onScreen.Empty()
}

// notifyVisionUnavailable notifies the user once per distinct reason that the
// vision strategy can't run. reason is the port's message and never screen text.
//
// It sends on a goroutine, since most callers hold the mode handler's lock and
// Linux notifications are a D-Bus round trip. It drops ctx's cancellation,
// which callers fire right after this returns. The Linux path sets its own
// deadline. A failed send clears visionNotice so a later activation retries.
//
// s.mu sits below the mode handler's lock and nothing under it does I/O
// (internal/app/modes/AGENTS.md).
func (s *HintService) notifyVisionUnavailable(ctx context.Context, reason string) {
	if s.system == nil {
		return
	}

	s.mu.Lock()

	alreadyTold := s.visionNotice == reason
	if !alreadyTold {
		s.visionNotice = reason
	}
	s.mu.Unlock()

	if alreadyTold {
		return
	}

	notifyCtx := context.WithoutCancel(ctx)
	system, log := s.system, s.logger

	go func() {
		err := system.ShowNotification(notifyCtx, "neru hints", reason)
		if err == nil {
			return
		}

		log.Warn("Could not notify that the vision strategy is unavailable", zap.Error(err))

		s.mu.Lock()
		if s.visionNotice == reason {
			s.visionNotice = ""
		}
		s.mu.Unlock()
	}()
}

// hintFilter builds the element filter for one activation. It returns false
// when every requested role belongs to another platform, so nothing is hinted
// (`neru roles --explain` and `neru doctor` report why).
func (s *HintService) hintFilter(
	cfg config.HintsConfig,
	bundleID string,
	filterRoles []string,
	filterTextContains []string,
) (ports.ElementFilter, bool) {
	filter := ports.DefaultElementFilter()

	// requested is the unresolved list, to tell "no filter" from "resolved to
	// nothing".
	var roles, requested []string

	if len(filterRoles) > 0 {
		// `neru hints --role ...` resolves like the config.
		requested = filterRoles

		resolution := element.ResolveRolesForCurrentPlatform(filterRoles)
		roles = resolution.Native

		s.logger.Debug("Using override roles from activation options",
			zap.Int("requested", len(requested)),
			zap.Int("role_count", len(roles)))

		for _, message := range resolution.FatalMessages() {
			s.logger.Warn("Ignoring role filter entry", zap.String("reason", message))
		}
	} else {
		requested = cfg.MergedForApp(bundleID).ClickableRoles
		roles = cfg.ClickableRolesForApp(bundleID)

		s.logger.Debug("Resolved clickable roles for hints",
			zap.String("bundle_id", bundleID),
			zap.Int("requested", len(requested)),
			zap.Int("role_count", len(roles)))
	}

	filter.Roles = make([]element.Role, 0, len(roles))
	for _, role := range roles {
		if role == "" {
			continue
		}

		filter.Roles = append(filter.Roles, element.Role(role))
	}

	if len(filter.Roles) == 0 && len(requested) > 0 {
		s.logger.Warn(
			"No configured role applies on this platform; showing no hints",
			zap.Int("requested", len(requested)),
		)

		return filter, false
	}

	filter.IncludeMenubar = cfg.IncludeMenubarHints
	filter.AdditionalMenubarTargets = cfg.AdditionalMenubarHintsTargets
	filter.IncludeDock = cfg.IncludeDockHints
	filter.IncludeNotificationCenter = cfg.IncludeNCHints
	filter.IncludeStageManager = cfg.IncludeStageManagerHints
	filter.IncludePIP = cfg.IncludePIPHints
	filter.IncludeScreenCapture = cfg.IncludeScreenCaptureHints

	// Text filter: an element matches when any term matches.
	if len(filterTextContains) > 0 {
		filter.TitleContains = filterTextContains[0]
		filter.DescriptionContains = filterTextContains[0]

		filter.ValueContains = filterTextContains[0]
		if len(filterTextContains) > 1 {
			filter.TextContainsList = filterTextContains[1:]
		}

		s.logger.Debug("Applying text filter",
			zap.Int("term_count", len(filterTextContains)))
	}

	return filter, true
}

// labelElements turns collected elements into labeled hints.
func (s *HintService) labelElements(
	ctx context.Context,
	elements []*element.Element,
	labelDirection string,
) ([]*hint.Interface, error) {
	gen := s.Generator(labelDirection)

	maxHints := gen.MaxHints()
	if maxHints > 0 && len(elements) > maxHints {
		s.logger.Warn(
			"Clickable element count exceeds available hint key combinations; showing as many as possible",
			zap.Int("element_count", len(elements)),
			zap.Int("max_hints", maxHints),
			zap.Int("omitted_count", len(elements)-maxHints),
		)
	}

	genStart := time.Now()

	hints, elementsErr := gen.Generate(ctx, elements)
	if elementsErr != nil {
		return nil, derrors.WrapInternalFailed(elementsErr, "generate hints")
	}

	s.logger.Debug("Hints generated",
		zap.Duration("duration", time.Since(genStart)),
		zap.Int("element_count", len(elements)),
		zap.Int("hint_count", len(hints)),
		zap.String("label_direction", gen.LabelDirection().String()))

	return hints, nil
}
