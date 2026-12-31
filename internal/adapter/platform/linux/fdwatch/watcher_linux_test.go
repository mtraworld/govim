//go:build linux

package fdwatch_test

import (
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/linux/fdwatch"
)

const (
	arrives = 5 * time.Second
	quiet   = 50 * time.Millisecond
)

func newPipe(t *testing.T) (int, int) {
	t.Helper()

	var pipe [2]int

	err := unix.Pipe2(pipe[:], unix.O_CLOEXEC)
	if err != nil {
		t.Fatalf("Pipe2() error = %v", err)
	}

	return pipe[0], pipe[1]
}

func TestWatcher_Ready(t *testing.T) {
	reader, writer := newPipe(t)

	watcher, err := fdwatch.New(reader)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer watcher.Close()

	select {
	case <-watcher.Ready():
		t.Fatal("Ready() received with nothing to read")
	case <-time.After(quiet):
	}

	buf := make([]byte, 1)

	for range 3 {
		_, err = unix.Write(writer, buf)
		if err != nil {
			t.Fatalf("Write() error = %v", err)
		}

		select {
		case <-watcher.Ready():
		case <-time.After(arrives):
			t.Fatal("Ready() never received after a write")
		}

		_, err = unix.Read(reader, buf)
		if err != nil {
			t.Fatalf("Read() error = %v", err)
		}

		// One late signal is allowed.
		select {
		case <-watcher.Ready():
		case <-time.After(quiet):
		}
	}

	_ = unix.Close(writer)

	select {
	case <-watcher.Ready():
	case <-time.After(arrives):
		t.Fatal("Ready() never received after a hangup")
	}
}

func TestWatcher_Close(t *testing.T) {
	tests := []struct {
		name  string
		input bool
	}{
		{"asleep", false},
		{"with a signal nobody receives", true},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			reader, writer := newPipe(t)

			watcher, err := fdwatch.New(reader)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}

			if testCase.input {
				_, err = unix.Write(writer, []byte{1})
				if err != nil {
					t.Fatalf("Write() error = %v", err)
				}
			}

			closed := make(chan struct{})

			go func() {
				watcher.Close()
				watcher.Close()
				close(closed)
			}()

			select {
			case <-closed:
			case <-time.After(arrives):
				t.Fatal("Close() never returned")
			}
		})
	}
}
