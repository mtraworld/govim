//go:build linux

package fdwatch

import (
	"sync"

	"golang.org/x/sys/unix"

	"github.com/y3owk1n/neru/v2/internal/derrors"
)

// Watcher signals Ready while a descriptor has unread input. It never reads the
// descriptors, and the caller keeps owning them.
type Watcher struct {
	ready  chan struct{}
	stop   chan struct{}
	done   chan struct{}
	stopFD int
	close  sync.Once
}

// New watches fds until Close. Close it before closing the descriptors.
func New(fds ...int) (*Watcher, error) {
	stopFD, err := unix.Eventfd(0, unix.EFD_CLOEXEC|unix.EFD_NONBLOCK)
	if err != nil {
		return nil, derrors.Wrap(err, derrors.CodeInternal, "failed to create an eventfd")
	}

	watcher := &Watcher{
		ready:  make(chan struct{}),
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
		stopFD: stopFD,
	}

	polled := []unix.PollFd{{Fd: int32(stopFD), Events: unix.POLLIN}}
	for _, fd := range fds {
		polled = append(polled, unix.PollFd{Fd: int32(fd), Events: unix.POLLIN})
	}

	go watcher.run(polled)

	return watcher, nil
}

// Ready receives when there may be input. Read until there is none, then wait
// again. It can also receive once after the input is already read.
//
// It keeps receiving after a hangup, so stop when a read fails.
func (w *Watcher) Ready() <-chan struct{} { return w.ready }

// Close stops the watcher and waits for it. Later calls do nothing.
func (w *Watcher) Close() {
	w.close.Do(func() {
		close(w.stop)
		// An eventfd takes 8 bytes. It is ours and empty, so this can't fail.
		_, _ = unix.Write(w.stopFD, []byte{1, 0, 0, 0, 0, 0, 0, 0})
		<-w.done
		_ = unix.Close(w.stopFD)
	})
}

func (w *Watcher) run(polled []unix.PollFd) {
	defer close(w.done)

	for {
		_, err := unix.Poll(polled, -1)
		if err != nil {
			continue // a signal interrupted it
		}

		select {
		case <-w.stop:
			return
		case w.ready <- struct{}{}:
		}
	}
}
