//go:build linux

package inject

import (
	"math"
	"slices"
	"sync"
	"time"

	"go.uber.org/zap"

	eventtaplinux "github.com/y3owk1n/neru/v2/internal/adapter/eventtap/linux"
	linuxplatform "github.com/y3owk1n/neru/v2/internal/adapter/platform/linux"
	"github.com/y3owk1n/neru/v2/internal/adapter/platform/scrollanim"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
)

// pacedFrameMs is the gap between the bursts of a long paced scroll, the
// default smooth scroll frame (180 ms over 20 steps).
const pacedFrameMs = 9

// pacedScroll is one unanimated scroll in the queue.
type pacedScroll struct {
	deltaX, deltaY int
	modifiers      action.Modifiers
}

// pacedScroller runs unanimated scrolls one at a time, in order. A long
// one takes 180 to 290 ms, and a scroll sent meanwhile waits its turn.
type pacedScroller struct {
	// run sends one scroll and returns when it has gone out.
	run func(pacedScroll)

	mu      sync.Mutex
	queue   []pacedScroll
	running bool
	// done closes when the running scrolls have gone out.
	done chan struct{}
	// holding is the modifiers of the scroll that is going out.
	holding action.Modifiers
}

// Busy reports whether a scroll is going out or waiting.
func (p *pacedScroller) Busy() bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.running
}

// Done returns a channel that closes once the running scrolls have gone out. It
// is nil before the first scroll.
func (p *pacedScroller) Done() <-chan struct{} {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.done
}

// HoldsModifier reports whether a scroll with a modifier is going out or
// waiting.
func (p *pacedScroller) HoldsModifier() bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.holding != 0 || slices.ContainsFunc(p.queue, func(waiting pacedScroll) bool {
		return waiting.modifiers != 0
	})
}

// add queues scroll. One going the same way as the scroll waiting before it,
// with the same modifiers, joins it, so a held key builds no backlog.
func (p *pacedScroller) add(scroll pacedScroll) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if last := len(p.queue) - 1; last >= 0 && sameHeading(p.queue[last], scroll) {
		p.queue[last].deltaX += scroll.deltaX
		p.queue[last].deltaY += scroll.deltaY

		return
	}

	p.queue = append(p.queue, scroll)

	if !p.running {
		p.running = true
		p.done = make(chan struct{})

		go p.drain()
	}
}

func (p *pacedScroller) drain() {
	for {
		p.mu.Lock()

		if len(p.queue) == 0 {
			p.running = false
			p.holding = 0
			close(p.done)
			p.mu.Unlock()

			return
		}

		next := p.queue[0]
		p.queue = p.queue[1:]
		p.holding = next.modifiers
		p.mu.Unlock()

		p.run(next)
	}
}

func sameHeading(left, right pacedScroll) bool {
	return left.modifiers == right.modifiers &&
		sign(left.deltaX) == sign(right.deltaX) &&
		sign(left.deltaY) == sign(right.deltaY)
}

func sign(value int) int {
	switch {
	case value > 0:
		return 1
	case value < 0:
		return -1
	default:
		return 0
	}
}

// pacedScrolls runs every unanimated scroll while a long one is
// queued or going out.
var pacedScrolls = &pacedScroller{run: sendPacedScroll}

// scrollsOnUinputWheel reports whether unanimated scrolls go to the uinput
// wheel.
func scrollsOnUinputWheel() bool {
	return hyprlandKeepsUinputScroll() && eventtaplinux.IsUinputScrollAvailable()
}

// scrollFrames is how many frames a scroll goes out over, or 0 when it goes out
// at once.
func scrollFrames(deltaX, deltaY int) int {
	distance := max(abs(deltaX), abs(deltaY))

	if currentLinuxBackend() != linuxBackendWayland || distance == 0 {
		return 0
	}

	if scrollsOnUinputWheel() {
		return wheelFrames(distance)
	}

	onLibei, err := linuxplatform.ScrollsOnLibei()
	if err != nil || !onLibei {
		return 0
	}

	return libeiFrames(distance)
}

// libeiFrames is scrollFrames for libei.
func libeiFrames(distance int) int {
	events := min(scrollNotches(distance), maxWaylandEvents)
	if events <= waylandPerFrame {
		return 0
	}

	return (events + waylandPerFrame - 1) / waylandPerFrame
}

// wheelFrames is scrollFrames for the uinput wheel.
func wheelFrames(distance int) int {
	notches := scrollNotches(distance)
	if notches <= maxNotchesAtOnce {
		return 0
	}

	return (min(notches, maxWheelEvents) + wheelPerFrame - 1) / wheelPerFrame
}

// pacedChunk is the part of delta that goes out in one frame. Rounding the
// position and not the step keeps the total right on a granular backend.
func pacedChunk(delta, frame, frames int, granularity float64) float64 {
	position := func(done int) float64 {
		pixels := float64(delta) * float64(done) / float64(frames)
		if granularity == 0 {
			return pixels
		}

		return math.Round(pixels/granularity) * granularity
	}

	return position(frame+1) - position(frame)
}

// sendPacedScroll sends a long scroll a burst per frame, at smooth scroll's
// pace, so the compositor and the app keep up. A short one goes out at once.
// Errors are logged here, since the caller has returned.
func sendPacedScroll(scroll pacedScroll) {
	frames := scrollFrames(scroll.deltaX, scroll.deltaY)
	if frames == 0 {
		err := scrollAtCursorNow(scroll.deltaX, scroll.deltaY, scroll.modifiers)
		if err != nil {
			currentLogger().Warn("Failed to send a queued scroll", zap.Error(err))
		}

		return
	}

	begin := newWaylandScrollSession
	if scrollsOnUinputWheel() {
		begin = newHyprlandScrollSession
	}

	session, err := begin(scroll.modifiers)
	if err != nil {
		currentLogger().Warn("Failed to start a long scroll", zap.Error(err))

		return
	}
	defer session.Close()

	scroll.sendTo(session, frames)
}

// sendTo sends the scroll over frames.
func (s pacedScroll) sendTo(session scrollanim.Session, frames int) {
	for frame := range frames {
		err := session.Inject(
			pacedChunk(s.deltaX, frame, frames, session.Granularity()),
			pacedChunk(s.deltaY, frame, frames, session.Granularity()),
		)
		if err != nil {
			currentLogger().Warn("Stopped a long scroll early",
				zap.Int("frame", frame), zap.Int("frames", frames), zap.Error(err))

			return
		}

		if frame < frames-1 {
			time.Sleep(pacedFrameMs * time.Millisecond)
		}
	}
}
