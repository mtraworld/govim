//go:build linux

package atspi

import (
	"context"
	"errors"
	"hash/fnv"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"
	"go.uber.org/zap"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform"
)

// isVirtualKeyboardApp reports whether an AT-SPI app is an on screen keyboard,
// which is never the focused window.
func isVirtualKeyboardApp(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "plasma-keyboard", "maliit-keyboard", "maliit-server", "squeekboard":
		return true
	default:
		return false
	}
}

// isDesktopShellApp reports whether an AT-SPI app is the KDE desktop shell.
// KWin marks it ACTIVE whenever the pointer crosses the desktop, such as after
// a hint moves the cursor. It's a last resort, so the desktop stays hintable
// when it really is focused.
func isDesktopShellApp(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "plasmashell", "org.kde.plasmashell":
		return true
	default:
		return false
	}
}

// isNonTargetSurfaceApp reports whether an AT-SPI app is a system surface that
// is never picked. The XWayland video bridge and KDE portal dialog take ACTIVE
// when libei moves the cursor. Keep in sync with the blocklist in
// internal/adapter/platform/kwin.
func isNonTargetSurfaceApp(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "xwaylandvideobridge",
		"org.freedesktop.impl.portal.desktop.kde":
		return true
	default:
		return false
	}
}

// activeFrame is the window findActiveFrame picked. shared means several
// windows have the same app and title, so it is a guess until the PID confirms
// it.
type activeFrame struct {
	accRef

	shared bool
}

// findActiveFrame finds the focused top level window. The focused app_id
// (Wayland toplevel, or WM_CLASS on X11) beats ACTIVE, which marks background
// frames on wlroots and Chromium under X11. Without an app_id the order is
// ACTIVE and SHOWING, then ACTIVE, then SHOWING. An unmatched app_id falls back
// the same way on KWin and X11. On wlroots no hints appear.
func (c *Client) findActiveFrame(
	ctx context.Context,
	conn *dbus.Conn,
	focusedAppID, focusedTitle string,
) (activeFrame, bool) {
	root := accRef{Name: atspiRegistryDest, Path: atspiRootPath}

	start := time.Now()

	// Fastest path is the window:activate cache, checked against live focus.
	if frame, ok := c.activeWindowMatching(focusedAppID, focusedTitle); ok {
		c.logFrameSelection(start, "event-cache", 0, 0)

		return activeFrame{accRef: frame}, true
	}

	// The title tells apart windows sharing an app_id.
	haveFocused := focusedAppID != ""
	haveFocusedTitle := focusedTitle != ""

	backend := platform.DetectLinuxBackend()

	// ACTIVE reliably marks the focused window only on KWin.
	activeStateIdentifiesFocus := backend == platform.BackendWaylandKDE

	// On X11 ACTIVE holds within one app but not across apps, since Chromium
	// frames always claim it (#1644). One ACTIVE sibling can still decide.
	focusedActiveDisambiguates := backend == platform.BackendX11

	apps := c.children(ctx, conn, root)

	// Fast path reads only the focused app's frames. findFocusedApps stops at
	// the first match so a wedged app can't cost a timeout. Cross app fallbacks
	// are skipped, except on KWin.
	if haveFocused {
		matches, names := c.findFocusedApps(ctx, conn, apps, focusedAppID)

		c.logger.Debug("AT-SPI focused app probe",
			zap.Int("apps", len(apps)),
			zap.Int("matches", len(matches)),
			zap.Bool("have_title", haveFocusedTitle))

		if len(matches) > 0 {
			metas := make([]appMeta, len(apps))
			for index := range metas {
				metas[index].skip = true
			}

			for _, index := range matches {
				metas[index] = appMeta{matchesFocused: true}
			}

			scans, scanned := c.scanApps(
				ctx,
				conn,
				apps,
				metas,
				haveFocusedTitle,
				focusedTitle,
				true,
			)
			cand := mergeFrameScan(scans)

			c.logger.Debug("AT-SPI focused app frames",
				zap.Int("showing", cand.focusedShowingCount),
				zap.Int("title_matches", cand.focusedTitleCount),
				zap.Int("active", cand.focusedActiveCount))

			if cand.focusedTitleCount == 1 {
				c.logFrameSelection(start, "focused-title", len(apps), scanned)

				return activeFrame{accRef: cand.focusedTitleFrame}, true
			}

			if haveFocusedTitle && cand.focusedTitleCount == 0 {
				frame, copyScanned, ok := c.findFrameInOtherCopies(
					ctx, conn, apps, matches, focusedAppID, focusedTitle)
				scanned += copyScanned

				if ok {
					c.logFrameSelection(start, "focused-title-copy", len(apps), scanned)

					return frame, true
				}
			}

			if cand.focusedShowingCount == 1 {
				c.logFrameSelection(start, "focused-showing", len(apps), scanned)

				return activeFrame{accRef: cand.focusedShowingFrame}, true
			}

			if focusedActiveDisambiguates {
				cand.haveFocused = true
				cand.focusedActiveDisambiguates = true

				if frame, ok := selectFrame(cand); ok {
					c.logFrameSelection(start, "focused-active", len(apps), scanned)

					return activeFrame{accRef: frame}, true
				}
			}

			// Two copies of the app can have the same title. The compositor's PID
			// settles it later (moveToProcess).
			if cand.focusedTitleCount > 1 &&
				!focusedActiveDisambiguates && !activeStateIdentifiesFocus {
				c.logFrameSelection(start, "focused-title-shared", len(apps), scanned)

				return activeFrame{accRef: cand.focusedTitleFrame, shared: true}, true
			}
		}

		if len(matches) == 0 && haveFocusedTitle {
			frame, path, scanned, ok := c.findFocusedFrameByTitle(
				ctx, conn, apps, names, focusedAppID, focusedTitle)
			if ok || (frame.shared && !focusedActiveDisambiguates && !activeStateIdentifiesFocus) {
				c.logFrameSelection(start, path, len(apps), scanned)

				return frame, true
			}
		}

		switch {
		case activeStateIdentifiesFocus:
			// KWin falls through to the cross app ACTIVE fallback.
		case focusedActiveDisambiguates:
			// X11 with no app matching WM_CLASS. Drop the identity and scan all.
			haveFocused = false
		default:
			// wlroots. ACTIVE is unreliable, so an unresolved app gets no frame.
			c.logFrameSelection(start, "focused-unresolved", len(apps), 0)

			return activeFrame{}, false
		}
	}

	// Full scan. No app_id (GNOME without the extension), unmatched X11 focus,
	// or KWin unresolved. A wedged app can cost a timeout here.
	names := c.appNames(ctx, conn, apps)

	metas := make([]appMeta, len(apps))

	for index := range apps {
		appName := names[index]

		// Skip surfaces that steal ACTIVE after a libei cursor move.
		if isVirtualKeyboardApp(appName) || isNonTargetSurfaceApp(appName) {
			metas[index].skip = true

			continue
		}

		metas[index].isShell = isDesktopShellApp(appName)
		metas[index].matchesFocused = haveFocused && !metas[index].isShell &&
			appMatchesFocusedID(appName, focusedAppID)
	}

	scans, scanned := c.scanApps(ctx, conn, apps, metas, haveFocusedTitle, focusedTitle, false)

	cand := mergeFrameScan(scans)
	cand.haveFocused = haveFocused
	cand.activeStateIdentifiesFocus = activeStateIdentifiesFocus

	frame, ok := selectFrame(cand)

	c.logFrameSelection(start, "full-scan", len(apps), scanned)

	return activeFrame{accRef: frame}, ok
}

// copyReadTimeout bounds the name reads and the frame reads in
// findFrameInOtherCopies, so a wedged app can't cost atspiCallTimeout. Each has
// its own, since one wedged app uses up all the time for names.
const copyReadTimeout = 100 * time.Millisecond

// findFrameInOtherCopies finds the focused window by title when an app runs as
// several processes and the ones already read (indices in read) don't have it.
// Each process is its own AT-SPI app with the same name. It returns the frame
// and frames read. A miss is cached for titleMissTTL, so an app whose AT-SPI
// title never matches the compositor's doesn't pay for this every time.
func (c *Client) findFrameInOtherCopies(
	ctx context.Context,
	conn *dbus.Conn,
	apps []accRef,
	read []int,
	focusedAppID, focusedTitle string,
) (activeFrame, int, bool) {
	if c.titleScanMissed(focusedAppID, focusedTitle, apps) {
		return activeFrame{}, 0, false
	}

	// An unrelated slow app must not fail the scan, so its error stays here.
	diag := &atspiScanDiag{}
	ctx = context.WithValue(ctx, atspiScanDiagKey{}, diag)

	namesCtx, cancelNames := context.WithTimeout(ctx, copyReadTimeout)
	defer cancelNames()

	var (
		copies    []accRef
		copyNames []string
	)

	for index, name := range c.appNames(namesCtx, conn, apps) {
		if slices.Contains(read, index) || !appMatchesFocusedID(name, focusedAppID) {
			continue
		}

		copies = append(copies, apps[index])
		copyNames = append(copyNames, name)
	}

	framesCtx, cancelFrames := context.WithTimeout(ctx, copyReadTimeout)
	defer cancelFrames()

	frame, scanned, found, none := c.findFrameByTitle(
		framesCtx,
		conn,
		copies,
		copyNames,
		focusedTitle,
	)

	// A process too busy to answer may be the one with the window, so look again
	// next time.
	if none && diag.fatalErr() == nil {
		c.rememberTitleMiss(focusedAppID, focusedTitle, apps)
	}

	return frame, scanned, found
}

// moveToProcess points win at the focused window's process, given its pid. App
// and title don't tell two copies of an app apart, so win may be in the other
// one. It reports whether win moved. win stays as it is when no app on the bus
// has the pid (Flatpak, where a proxy holds the connection). When the process is
// known but not its window, win becomes shared.
func (c *Client) moveToProcess(
	ctx context.Context,
	conn *dbus.Conn,
	win *atspiWindow,
	pid int,
) bool {
	if !win.shared && c.busPIDs(ctx, conn, []accRef{win.ref})[0] == pid {
		return false
	}

	frame, onBus, found := c.frameInProcess(ctx, conn, pid, win.focusedTitle)
	if !onBus {
		return false
	}

	c.logger.Debug("AT-SPI frame checked against the focused process",
		zap.String("from", win.ref.Name), zap.String("to", frame.Name), zap.Bool("found", found))

	win.shared = !found

	if !found || frame == win.ref {
		return false
	}

	win.ref = frame
	c.noteWatchFrame(true, frame)

	return true
}

// frameInProcess finds the window titled focusedTitle, or the only one showing,
// in the process pid. onBus reports whether an app on the bus has that pid.
func (c *Client) frameInProcess(
	ctx context.Context,
	conn *dbus.Conn,
	pid int,
	focusedTitle string,
) (accRef, bool, bool) {
	// A failure here keeps the frame we have, so its error stays here.
	ctx = context.WithValue(ctx, atspiScanDiagKey{}, &atspiScanDiag{})

	apps := c.children(ctx, conn, accRef{Name: atspiRegistryDest, Path: atspiRootPath})
	onBus := false

	metas := make([]appMeta, len(apps))
	for index, appPID := range c.busPIDs(ctx, conn, apps) {
		metas[index] = appMeta{skip: appPID != pid, matchesFocused: true}
		onBus = onBus || appPID == pid
	}

	if !onBus {
		return accRef{}, false, false
	}

	scans, _ := c.scanApps(ctx, conn, apps, metas, focusedTitle != "", focusedTitle, true)

	cand := mergeFrameScan(scans)
	cand.haveFocused = true
	cand.focusedActiveDisambiguates = platform.DetectLinuxBackend() == platform.BackendX11

	frame, ok := selectFrame(cand)

	return frame, true, ok
}

// maxKnownPIDs bounds the PID map. A full map is cleared.
const maxKnownPIDs = 1024

// busPIDs returns the process ID behind each app's bus name, 0 when unknown.
// The bus answers this itself, so an app that hangs can't slow it down. A bus
// name is never reused on one connection, so each one is asked once.
func (c *Client) busPIDs(ctx context.Context, conn *dbus.Conn, apps []accRef) []int {
	ctx, cancel := context.WithTimeout(ctx, copyReadTimeout)
	defer cancel()

	c.pidMu.Lock()
	defer c.pidMu.Unlock()

	if c.pidConn != conn || len(c.pids) >= maxKnownPIDs {
		c.pidConn = conn
		c.pids = make(map[string]int)
	}

	calls := make(map[string]*dbus.Call)

	for _, app := range apps {
		if _, known := c.pids[app.Name]; !known {
			calls[app.Name] = conn.BusObject().
				GoWithContext(ctx, dbusGetConnectionPID, 0, nil, app.Name)
		}
	}

	for name, call := range calls {
		var pid uint32

		<-call.Done

		if call.Store(&pid) == nil {
			c.pids[name] = int(pid)
		}
	}

	pids := make([]int, len(apps))
	for index, app := range apps {
		pids[index] = c.pids[app.Name]
	}

	return pids
}

// titleMissTTL is how long a failed title scan is trusted. Short, since some
// windows get their title a moment after opening.
const titleMissTTL = 10 * time.Second

// maxTitleMatches bounds each title scan map. A full map is cleared.
const maxTitleMatches = 64

// titleMiss is a clean title scan that found nothing, with the bus apps at the
// time.
type titleMiss struct {
	apps uint64
	at   time.Time
}

// findFocusedFrameByTitle finds the focused window by title when no AT-SPI app
// name matches the app_id. GNOME apps use the binary name
// ("gnome-text-editor") for an app_id like "org.gnome.TextEditor". It returns
// the frame, the log path name, and frames read.
//
// A full read costs tens of ms, so it tries the app that last matched first. A
// clean miss is cached for titleMissTTL, so an app with no tree (foot) doesn't
// pay every time.
func (c *Client) findFocusedFrameByTitle(
	ctx context.Context,
	conn *dbus.Conn,
	apps []accRef,
	names []string,
	focusedAppID, focusedTitle string,
) (activeFrame, string, int, bool) {
	if index, ok := c.rememberedTitleApp(focusedAppID, apps); ok {
		frame, scanned, found, _ := c.findFrameByTitle(
			ctx, conn, apps[index:index+1], names[index:index+1], focusedTitle)
		if found {
			return frame, "focused-title-remembered", scanned, true
		}
	}

	if c.titleScanMissed(focusedAppID, focusedTitle, apps) {
		return activeFrame{}, "", 0, false
	}

	frame, scanned, found, none := c.findFrameByTitle(ctx, conn, apps, names, focusedTitle)
	if found {
		c.rememberTitleMatch(focusedAppID, frame.Name)

		return frame, "focused-title-only", scanned, true
	}

	if frame.shared {
		return frame, "focused-title-shared", scanned, false
	}

	if none {
		c.rememberTitleMiss(focusedAppID, focusedTitle, apps)
	}

	c.logger.Debug("AT-SPI title scan found no window",
		zap.Int("apps", len(apps)),
		zap.Int("frames_scanned", scanned),
		zap.Bool("remembered", none))

	return activeFrame{}, "", scanned, false
}

// findFrameByTitle returns the single showing frame titled focusedTitle, and
// frames read. found means one match. With several it returns the first as a
// shared guess. none means a clean scan with no match, the only result worth
// caching.
func (c *Client) findFrameByTitle(
	ctx context.Context,
	conn *dbus.Conn,
	apps []accRef,
	names []string,
	focusedTitle string,
) (activeFrame, int, bool, bool) {
	// A private diagnostic tells a clean miss from a failure, which is passed on
	// to the caller's.
	diag := &atspiScanDiag{}
	scanCtx := context.WithValue(ctx, atspiScanDiagKey{}, diag)

	metas := make([]appMeta, len(apps))
	for index, name := range names {
		metas[index] = appMeta{
			skip: isVirtualKeyboardApp(name) || isNonTargetSurfaceApp(name) ||
				isDesktopShellApp(name),
			matchesFocused: true,
			titleOnly:      true,
		}
	}

	scans, scanned := c.scanApps(scanCtx, conn, apps, metas, true, focusedTitle, true)

	failure := diag.fatalErr()
	if failure != nil {
		c.noteCallErr(ctx, failure)
	}

	cand := mergeFrameScan(scans)
	if cand.focusedTitleCount == 1 {
		return activeFrame{accRef: cand.focusedTitleFrame}, scanned, true, false
	}

	if cand.focusedTitleCount > 1 {
		return activeFrame{accRef: cand.focusedTitleFrame, shared: true}, scanned, false, false
	}

	clean := failure == nil && ctx.Err() == nil

	return activeFrame{}, scanned, false, clean
}

// rememberTitleMatch records that busName owned the window matching
// focusedAppID by title.
func (c *Client) rememberTitleMatch(focusedAppID, busName string) {
	c.titleMatchedMu.Lock()
	defer c.titleMatchedMu.Unlock()

	if c.titleMatched == nil || len(c.titleMatched) >= maxTitleMatches {
		c.titleMatched = make(map[string]string)
	}

	c.titleMatched[focusedAppID] = busName
}

// rememberedTitleApp returns the index in apps of the app that last matched
// focusedAppID by title, if still on the bus.
func (c *Client) rememberedTitleApp(focusedAppID string, apps []accRef) (int, bool) {
	c.titleMatchedMu.Lock()
	busName, ok := c.titleMatched[focusedAppID]
	c.titleMatchedMu.Unlock()

	if !ok {
		return 0, false
	}

	for index, app := range apps {
		if app.Name == busName {
			return index, true
		}
	}

	return 0, false
}

// rememberTitleMiss records that no window among apps had focusedTitle.
func (c *Client) rememberTitleMiss(focusedAppID, focusedTitle string, apps []accRef) {
	c.titleMatchedMu.Lock()
	defer c.titleMatchedMu.Unlock()

	if c.titleMissed == nil || len(c.titleMissed) >= maxTitleMatches {
		c.titleMissed = make(map[string]titleMiss)
	}

	c.titleMissed[focusedAppID+"\x00"+focusedTitle] = titleMiss{
		apps: busFingerprint(apps),
		at:   time.Now(),
	}
}

// titleScanMissed reports whether a title scan for this app_id and title missed
// within titleMissTTL with the same apps on the bus.
func (c *Client) titleScanMissed(focusedAppID, focusedTitle string, apps []accRef) bool {
	c.titleMatchedMu.Lock()
	defer c.titleMatchedMu.Unlock()

	miss, ok := c.titleMissed[focusedAppID+"\x00"+focusedTitle]

	return ok && time.Since(miss.at) < titleMissTTL && miss.apps == busFingerprint(apps)
}

// busFingerprint hashes the bus names of apps. It changes when an app starts
// or exits.
func busFingerprint(apps []accRef) uint64 {
	hash := fnv.New64a()
	for _, app := range apps {
		_, _ = hash.Write([]byte(app.Name))
		_, _ = hash.Write([]byte{0})
	}

	return hash.Sum64()
}

// appMeta classifies an AT-SPI app for frame selection: skipped, desktop
// shell, or focused.
type appMeta struct {
	skip           bool
	isShell        bool
	matchesFocused bool
	// titleOnly skips windows without the focused title.
	titleOnly bool
}

// scannedFrame is one app frame from the registry scan, with its state bits.
type scannedFrame struct {
	ref          accRef
	active       bool
	showing      bool
	titleMatches bool
}

// appFramesScan holds one app's scanned frames and its classification.
type appFramesScan struct {
	scanned        bool
	isShell        bool
	matchesFocused bool
	frames         []scannedFrame
}

// appNames reads every app's Name in parallel, so the probe costs the slowest
// reply. A semaphore caps the load on the bus.
func (c *Client) appNames(ctx context.Context, conn *dbus.Conn, apps []accRef) []string {
	names := make([]string, len(apps))

	sem := make(chan struct{}, collectionMaxWorkers)

	var waitGroup sync.WaitGroup

	for index, app := range apps {
		waitGroup.Add(1)

		sem <- struct{}{}

		go func(slot int, app accRef) {
			defer waitGroup.Done()
			defer func() { <-sem }()

			names[slot] = c.name(ctx, conn, app)
		}(index, app)
	}

	waitGroup.Wait()

	return names
}

// findFocusedApps returns indices of apps whose name matches focusedAppID. It
// probes in parallel and cancels the rest on the first match, so a wedged app
// can't cost atspiCallTimeout. Keyboards, system surfaces and the shell never
// match. With no match it returns the names read, for the title fallback.
func (c *Client) findFocusedApps(
	ctx context.Context,
	conn *dbus.Conn,
	apps []accRef,
	focusedAppID string,
) ([]int, []string) {
	names := make([]string, len(apps))

	probeCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	matchCh := make(chan int, len(apps))

	go func() {
		sem := make(chan struct{}, collectionMaxWorkers)

		var waitGroup sync.WaitGroup

		for index, app := range apps {
			if probeCtx.Err() != nil {
				break
			}

			waitGroup.Add(1)

			sem <- struct{}{}

			go func(index int, app accRef) {
				defer waitGroup.Done()
				defer func() { <-sem }()

				if probeCtx.Err() != nil {
					return
				}

				name := c.name(probeCtx, conn, app)
				names[index] = name

				if name == "" ||
					isVirtualKeyboardApp(name) ||
					isNonTargetSurfaceApp(name) ||
					isDesktopShellApp(name) {
					return
				}

				if appMatchesFocusedID(name, focusedAppID) {
					select {
					case matchCh <- index:
					case <-probeCtx.Done():
					}
				}
			}(index, app)
		}

		waitGroup.Wait()
		close(matchCh)
	}()

	var matches []int

	// Take the first match, then drain any already delivered, so two apps
	// sharing an app_id read as ambiguous. A match after the drain is missed.
	first, ok := <-matchCh
	if !ok {
		return matches, names
	}

	matches = append(matches, first)

	for drained := false; !drained; {
		select {
		case index, more := <-matchCh:
			if !more {
				drained = true

				break
			}

			matches = append(matches, index)
		default:
			drained = true
		}
	}

	// Stop probing. The goroutine closes matchCh once the probes return.
	cancel()

	return matches, nil
}

// scanApps reads app frames in parallel, returning one appFramesScan per app
// in registry order and the frame count. onlyMatching limits it to focused
// apps. Each goroutine writes its own slot, so no lock.
func (c *Client) scanApps(
	ctx context.Context,
	conn *dbus.Conn,
	apps []accRef,
	metas []appMeta,
	haveFocusedTitle bool,
	focusedTitle string,
	onlyMatching bool,
) ([]appFramesScan, int) {
	results := make([]appFramesScan, len(apps))

	sem := make(chan struct{}, collectionMaxWorkers)

	var waitGroup sync.WaitGroup

	for index := range apps {
		meta := metas[index]
		if meta.skip || (onlyMatching && !meta.matchesFocused) {
			continue
		}

		waitGroup.Add(1)

		sem <- struct{}{}

		go func(slot int, meta appMeta) {
			defer waitGroup.Done()
			defer func() { <-sem }()

			results[slot] = c.scanOneApp(
				ctx,
				conn,
				apps[slot],
				meta,
				haveFocusedTitle,
				focusedTitle,
			)
		}(index, meta)
	}

	waitGroup.Wait()

	framesScanned := 0
	for i := range results {
		framesScanned += len(results[i].frames)
	}

	return results, framesScanned
}

// scanOneApp reads an app's frames and their ACTIVE and SHOWING bits. In the
// focused app, only windows with the focused title are read when one is showing.
// An app can have hundreds of windows. Safe for concurrent use.
func (c *Client) scanOneApp(
	ctx context.Context,
	conn *dbus.Conn,
	app accRef,
	meta appMeta,
	haveFocusedTitle bool,
	focusedTitle string,
) appFramesScan {
	res := appFramesScan{scanned: true, isShell: meta.isShell, matchesFocused: meta.matchesFocused}

	refs := c.children(ctx, conn, app)

	if meta.matchesFocused && haveFocusedTitle {
		res.frames = c.readFrames(ctx, conn, c.titledFrames(ctx, conn, refs, focusedTitle))
		for index := range res.frames {
			res.frames[index].titleMatches = true
		}

		isShowing := func(frame scannedFrame) bool { return frame.showing }
		if meta.titleOnly || slices.ContainsFunc(res.frames, isShowing) {
			return res
		}
	}

	res.frames = c.readFrames(ctx, conn, refs)

	return res
}

// titledFrames returns the refs whose name is focusedTitle.
func (c *Client) titledFrames(
	ctx context.Context,
	conn *dbus.Conn,
	refs []accRef,
	focusedTitle string,
) []accRef {
	var titled []accRef

	readBatched(ctx, conn, refs, func(ctx context.Context, obj dbus.BusObject) *dbus.Call {
		return obj.GoWithContext(ctx, atspiPropertiesGet, 0, nil, atspiAccessibleIfc, "Name")
	}, func(ref accRef, call *dbus.Call) {
		if titleMatchesFocused(c.propertyString(ctx, call), focusedTitle) {
			titled = append(titled, ref)
		}
	})

	return titled
}

// readFrames returns the top level windows among refs, with their state bits.
func (c *Client) readFrames(ctx context.Context, conn *dbus.Conn, refs []accRef) []scannedFrame {
	var windows []accRef

	readBatched(ctx, conn, refs, func(ctx context.Context, obj dbus.BusObject) *dbus.Call {
		return obj.GoWithContext(ctx, atspiAccessibleIfc+".GetRoleName", 0, nil)
	}, func(ref accRef, call *dbus.Call) {
		var role string
		if c.callStore(ctx, call, &role) && isWindowRole(role) {
			windows = append(windows, ref)
		}
	})

	frames := make([]scannedFrame, 0, len(windows))

	readBatched(ctx, conn, windows, func(ctx context.Context, obj dbus.BusObject) *dbus.Call {
		return obj.GoWithContext(ctx, atspiAccessibleIfc+".GetState", 0, nil)
	}, func(ref accRef, call *dbus.Call) {
		frame := scannedFrame{ref: ref}

		var states []uint32
		if c.callStore(ctx, call, &states) && len(states) > 0 {
			frame.active = atspiStateBit(states, atspiStateActive)
			frame.showing = atspiStateBit(states, atspiStateShowing)
		}

		frames = append(frames, frame)
	})

	return frames
}

const (
	// frameBatch is how many windows are asked at once. An app answers one call
	// at a time, so a larger batch could run into atspiCallTimeout.
	frameBatch = 64

	// maxLateReplies is how many late replies in a row readBatched waits for
	// before it gives up on the app.
	maxLateReplies = 4
)

// readBatched sends one call per ref, frameBatch at a time, and hands each to
// read, which takes the reply. One slow window can hold up its whole batch, so
// the late ones are asked again, each with its own timeout.
func readBatched(
	ctx context.Context,
	conn *dbus.Conn,
	refs []accRef,
	send func(ctx context.Context, obj dbus.BusObject) *dbus.Call,
	read func(ref accRef, call *dbus.Call),
) {
	late := 0

	for batch := range slices.Chunk(refs, frameBatch) {
		for _, ref := range readBatch(ctx, conn, batch, send, read) {
			callCtx, cancel := context.WithTimeout(ctx, atspiCallTimeout)
			read(ref, send(callCtx, conn.Object(ref.Name, ref.Path)))

			timedOut := callCtx.Err() != nil

			cancel()

			if !timedOut {
				late = 0

				continue
			}

			late++
			if late == maxLateReplies {
				return
			}
		}
	}
}

// readBatch sends one call per ref at once, and returns the refs whose reply
// was late.
func readBatch(
	ctx context.Context,
	conn *dbus.Conn,
	refs []accRef,
	send func(ctx context.Context, obj dbus.BusObject) *dbus.Call,
	read func(ref accRef, call *dbus.Call),
) []accRef {
	ctx, cancel := context.WithTimeout(ctx, atspiCallTimeout)
	defer cancel()

	calls := make([]*dbus.Call, len(refs))
	for index, ref := range refs {
		calls[index] = send(ctx, conn.Object(ref.Name, ref.Path))
	}

	var late []accRef

	for index, call := range calls {
		<-call.Done

		if errors.Is(call.Err, context.DeadlineExceeded) {
			late = append(late, refs[index])

			continue
		}

		// read waits for the reply too.
		call.Done <- call

		read(refs[index], call)
	}

	return late
}

// mergeFrameScan folds per-app scans into frameCandidates in registry order.
// The shell is set aside, the focused app's windows are counted, and the first
// ACTIVE and SHOWING frames become the cross app fallbacks.
func mergeFrameScan(scans []appFramesScan) frameCandidates {
	var cand frameCandidates

	for _, scan := range scans {
		if !scan.scanned {
			continue
		}

		for _, frame := range scan.frames {
			// The shell is used only if no real app frame is found.
			if scan.isShell {
				if frame.showing && !cand.haveShell {
					cand.shellShowing = frame.ref
					cand.haveShell = true
				}

				continue
			}

			// Counts let selectFrame tell a unique match from an ambiguous one.
			if scan.matchesFocused && frame.showing {
				cand.focusedShowingCount++

				if cand.focusedShowingCount == 1 {
					cand.focusedShowingFrame = frame.ref
				}

				if frame.active {
					cand.focusedActiveCount++

					if cand.focusedActiveCount == 1 {
						cand.focusedActiveFrame = frame.ref
					}
				}

				if frame.titleMatches {
					cand.focusedTitleCount++

					if cand.focusedTitleCount == 1 {
						cand.focusedTitleFrame = frame.ref
					}
				}
			}

			if frame.active && frame.showing && !cand.haveActiveShowing {
				cand.activeShowing = frame.ref
				cand.haveActiveShowing = true
			}

			if frame.active && !cand.haveActiveAny {
				cand.activeAny = frame.ref
				cand.haveActiveAny = true
			}

			if frame.showing && !cand.haveShowingAny {
				cand.showingAny = frame.ref
				cand.haveShowingAny = true
			}
		}
	}

	return cand
}

// logFrameSelection logs how frame selection resolved and how much of the bus
// it scanned.
func (c *Client) logFrameSelection(start time.Time, path string, apps, framesScanned int) {
	c.logger.Debug("AT-SPI frame selection complete",
		zap.String("path", path),
		zap.Int("apps", apps),
		zap.Int("frames_scanned", framesScanned),
		zap.Duration("elapsed", time.Since(start)))
}

// frameCandidates holds the frames findActiveFrame found, ranked by how
// reliably each marks the focused window, plus the compositor signals.
type frameCandidates struct {
	// Focused app frames, with counts that show ambiguity.
	focusedTitleFrame   accRef // first window whose title matched the focused toplevel
	focusedTitleCount   int    // windows of the focused app matching that title
	focusedShowingFrame accRef // first showing window of the focused app
	focusedShowingCount int    // showing windows of the focused app
	focusedActiveFrame  accRef // first ACTIVE showing window of the focused app
	focusedActiveCount  int    // ACTIVE showing windows of the focused app

	// Cross app ACTIVE and SHOWING fallbacks, reliable only on KDE.
	activeShowing     accRef
	haveActiveShowing bool
	activeAny         accRef
	haveActiveAny     bool
	showingAny        accRef
	haveShowingAny    bool

	// Desktop shell, the last resort.
	shellShowing accRef
	haveShell    bool

	// haveFocused is true if the compositor reported a focused app_id.
	haveFocused bool
	// activeStateIdentifiesFocus is true where ACTIVE marks focus (KWin).
	activeStateIdentifiesFocus bool
	// focusedActiveDisambiguates is true where ACTIVE holds within one app but
	// not across apps (X11). Ambiguous siblings resolve only to a single ACTIVE
	// window.
	focusedActiveDisambiguates bool
}

// selectFrame picks the focused frame from the candidates. It's split out of
// findActiveFrame so tests don't need a live bus.
func selectFrame(cand frameCandidates) (accRef, bool) {
	switch {
	case cand.focusedTitleCount == 1:
		// One focused app window has the focused title.
		return cand.focusedTitleFrame, true
	case cand.focusedShowingCount == 1:
		// The focused app has one showing window.
		return cand.focusedShowingFrame, true
	case cand.haveFocused:
		// No unique window. KWin's ACTIVE still marks it (GTK "Files" vs
		// org.gnome.Nautilus, duplicate titles). On wlroots return nothing.
		if cand.activeStateIdentifiesFocus && cand.haveActiveShowing {
			return cand.activeShowing, true
		}

		if cand.activeStateIdentifiesFocus && cand.haveActiveAny {
			return cand.activeAny, true
		}

		// X11 takes exactly one ACTIVE sibling. Hints in the wrong sibling are
		// worse than none.
		if cand.focusedActiveDisambiguates && cand.focusedActiveCount == 1 {
			return cand.focusedActiveFrame, true
		}

		return accRef{}, false
	case cand.haveActiveShowing:
		return cand.activeShowing, true
	case cand.haveActiveAny:
		return cand.activeAny, true
	case cand.haveShowingAny:
		return cand.showingAny, true
	case cand.haveShell:
		return cand.shellShowing, true
	default:
		return accRef{}, false
	}
}

// titleMatchesFocused reports whether a frame title equals the focused title,
// trimmed. Both come from xdg_toplevel.title. Empty never matches.
func titleMatchesFocused(frameTitle, focusedTitle string) bool {
	frameTitle = strings.TrimSpace(frameTitle)

	return frameTitle != "" && frameTitle == strings.TrimSpace(focusedTitle)
}

// appMatchesFocusedID reports whether an AT-SPI app name matches appID,
// ignoring case. "Firefox" matches "org.mozilla.firefox" by the last dot
// segment.
func appMatchesFocusedID(atspiName, appID string) bool {
	name := strings.ToLower(strings.TrimSpace(atspiName))
	focusedID := strings.ToLower(strings.TrimSpace(appID))

	if name == "" || focusedID == "" {
		return false
	}

	if name == focusedID {
		return true
	}

	if seg := lastDotSegment(focusedID); seg != "" && seg == name {
		return true
	}

	if seg := lastDotSegment(name); seg != "" && seg == focusedID {
		return true
	}

	return false
}

// lastDotSegment returns the text after the last '.', or "" if there is none
// or nothing follows it.
func lastDotSegment(value string) string {
	i := strings.LastIndex(value, ".")
	if i < 0 || i == len(value)-1 {
		return ""
	}

	return value[i+1:]
}
