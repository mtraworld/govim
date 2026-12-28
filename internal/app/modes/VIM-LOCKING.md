# Vim mode: what blocks under `h.mu`

Part of the locking contract in `AGENTS.md` in this directory. Read that first for the lock order and the one-shot versus keystroke line.

Vim reads text under `h.mu` on activation, on `Ctrl+L` and after each edit, undo or click (`ReadLines`, bounded by `HintTimeout` across capture and recognition). Every fast read records its frame in the vision adapter's `lastRead`, whose mutex is a leaf held across a pointer swap. Every read and `ForgetLastRead` also take `idleRelease.mu` (`vision/release.go`), a leaf held across a timer reset. The collection it schedules runs on the timer's goroutine.

- **Waits a keystroke makes under the lock, each bounded:**
  - `vimClickSettle` (60 ms) after a caret click, and between the steps of a `gs` drag
  - the smooth-cursor glide before a click at the cursor (`vimGlideLimit`, 1 s)
  - up to `vimMaxClicks` (3) clicks, `postActionSettleDelay` (75 ms) apart
  - `vimSettleDelay` (80 ms) before a re-read
  - an edit across lines, polling the changed line until it shows (`vimAwaitLine`, `vimLandLimit`, 1 s)
- One edit command is capped at 64 places and 2000 keys (`errVimTooBig`). A key queues at most `vimMaxActs` (8) actions.
- **The accurate read and the icon pass run on a goroutine.** They re-enter through `outer.applyVimRefine`, which drops a read for a closed session (`TestSimulation_VimStaleAccurateRead`).
- The refine first waits for `VisionPort.PrepareAccurateRead`, which closes once the platform's recognizer is ready. `startRefine` calls it under `h.mu`. It is an atomic swap that starts at most one goroutine (`TestSimulation_VimPreparingNotice`). The wait ends through `outer.endVimRefineWait`.
- **A newer screen cancels an accurate read in flight while it is preparing or younger than `vimRefineLetFinish`** (1.5 s, `TestSimulation_VimAccurateReadScrolled`). An older read finishes and its result is dropped. The read for the current screen starts once it is done (`TestSimulation_VimSlowAccurateRead`). Every cancel under `h.mu` only closes a context.
- **A scroll does not read under the lock.** It scrolls, marks the text stale and moves the frame by how far the scroll moved the text (`moveVimFrame`). Then it starts a read off `h.mu` (`ReadLinesOnceChanged`) that is applied through `outer.applyScrolledVim`. The next scroll and `Exit` cancel it (`TestSimulation_VimScrollRunEnd`, `TestSimulation_VimEscapeCancelsRead`). A scroll key within `vimScrollSettle` (150 ms) of the last scroll is dropped (`TestSimulation_VimFastScrollRepeat`).
- **A key that acts on stale text reads it itself under `h.mu`** (`TestSimulation_VimKeyAfterScroll`). It cancels the scrolled read and first waits for it to stop capturing (`stopScrolledRead`), because a canceled capture can still hold KDE's screen-cast session. The wait is safe because the goroutine closes `readDone` before it takes `h.mu`. It lasts one capture or recognition step.
- `Exit`, a refresh and the end of a mapping wait the same way. The next scroll's read waits off the lock for the read it replaces (`TestSimulation_VimOneScrollRead`).
- **Linux:** a vim key feed and the edit check (`CanEdit`) take the keyboard yielder's `keyboardYielderMu` (read, across a pointer copy). On X11 they hand each key to the tap goroutine through `yieldCh`. That is bounded, because the tap goroutine never takes `h.mu`. It handles a yield while it holds the keyboard and while it waits to take it back, and gives up when its run ends. On Wayland a feed also takes `feedKeymap` (platform/linux), a leaf below `h.mu`. Under it the feed dispatches queued compositor events without blocking, compiling a new keymap when one arrived, and never connects. The first feed after launch also waits once for the compositor to add the uinput keyboard (`uinputKeyboardSettleDelay`, 100 ms).
- Every platform reads with yomi, which loads its engine once behind a `sync.OnceValues` (`vision/yomi_read.go`). The first read may wait on it under `h.mu` while the models load (20 to 50 ms, once per process). After that a read takes no lock another read waits on, so the read off the lock and a fast read for a key run side by side.
- The Linux settle probes capture with the overlay up (`CaptureScreenRegionWithOverlay`). They read the overlay's rectangles through `OwnWindowsDrawnOn`, which takes `renderMu`.
- One yomi pass reads every script, so the vision port reports on every platform that an accurate read would read what the fast one did (`AccurateReadDiffers`), and the refine reads nothing.
