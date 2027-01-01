package mouse

import (
	"context"
	"errors"
	"image"
	"slices"
	"testing"
	"time"

	"github.com/y3owk1n/neru/v2/internal/adapter/platform/mousestate"
	"github.com/y3owk1n/neru/v2/internal/derrors"
	"github.com/y3owk1n/neru/v2/internal/domain/action"
	"github.com/y3owk1n/neru/v2/internal/domain/event"
)

// errInjection is a backend injection failure.
var errInjection = errors.New("injection failed")

// releaseHeld is the recorder's log entry for releasing all held buttons.
const releaseHeld = "release held buttons"

// recorder is a backend that logs each call in order. held lists the buttons
// it reports as held down, and scrollErr is what a scroll returns.
type recorder struct {
	held      []action.MouseButton
	moveErr   error
	scrollErr error
	calls     []string
}

func (r *recorder) backend() Backend {
	return Backend{
		HeldButtons: func() []action.MouseButton { return slices.Clone(r.held) },
		ReleaseAll:  func() { r.calls = append(r.calls, releaseHeld) },
		Click: func(point image.Point, button action.MouseButton, _ action.Modifiers) error {
			r.calls = append(r.calls, button.String()+" click at "+point.String())

			return nil
		},
		Down: func(point image.Point, button action.MouseButton, _ action.Modifiers) error {
			r.calls = append(r.calls, button.String()+" down at "+point.String())

			return nil
		},
		Up: func(point image.Point, button action.MouseButton, _ action.Modifiers) error {
			r.calls = append(r.calls, button.String()+" up at "+point.String())

			return nil
		},
		Move: func(point image.Point) error {
			r.calls = append(r.calls, "move to "+point.String())

			return r.moveErr
		},
		Scroll: func(deltaX, deltaY int, _ action.Modifiers) error {
			r.calls = append(r.calls, "scroll")

			return r.scrollErr
		},
	}
}

func TestAdapter_ActionLeftClickEndsDrag(t *testing.T) {
	t.Parallel()

	point := image.Pt(40, 60)

	tests := []struct {
		name string
		held []action.MouseButton
		want []string
	}{
		{
			name: "a held left button is released where the click lands",
			held: []action.MouseButton{action.ButtonLeft},
			want: []string{"left up at (40,60)", releaseHeld},
		},
		{
			name: "a held right button is released along with a held left one",
			held: []action.MouseButton{action.ButtonLeft, action.ButtonRight},
			want: []string{"left up at (40,60)", releaseHeld},
		},
		{
			name: "a held right button is released before a normal click",
			held: []action.MouseButton{action.ButtonRight},
			want: []string{releaseHeld, "left click at (40,60)"},
		},
		{
			name: "with nothing held the click is a normal click",
			want: []string{releaseHeld, "left click at (40,60)"},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			rec := &recorder{held: testCase.held}

			err := NewAdapterWithBackend(nil, rec.backend()).
				PerformActionAtPoint(t.Context(), action.TypeLeftClick, point, 0)
			if err != nil {
				t.Fatalf("PerformActionAtPoint(left_click) failed: %v", err)
			}

			if !slices.Equal(rec.calls, testCase.want) {
				t.Errorf("calls = %q, want %q", rec.calls, testCase.want)
			}
		})
	}
}

func TestAdapter_ActionToggleHeld(t *testing.T) {
	t.Parallel()

	point := image.Pt(5, 7)

	tests := []struct {
		name string
		held []action.MouseButton
		want []string
	}{
		{name: "a free button is pressed", want: []string{"right down at (5,7)"}},
		{
			name: "a held button is released",
			held: []action.MouseButton{action.ButtonRight},
			want: []string{"right up at (5,7)"},
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			rec := &recorder{held: testCase.held}

			err := NewAdapterWithBackend(nil, rec.backend()).
				PerformActionAtPoint(t.Context(), action.TypeRightMouseToggle, point, 0)
			if err != nil {
				t.Fatalf("PerformActionAtPoint(right_mouse_toggle) failed: %v", err)
			}

			if !slices.Equal(rec.calls, testCase.want) {
				t.Errorf("calls = %q, want %q", rec.calls, testCase.want)
			}
		})
	}
}

func TestAdapter_ActionMoveMouse(t *testing.T) {
	t.Parallel()

	rec := &recorder{}

	err := NewAdapterWithBackend(nil, rec.backend()).
		PerformActionAtPoint(t.Context(), action.TypeMoveMouse, image.Pt(3, 4), 0)
	if err != nil {
		t.Fatalf("PerformActionAtPoint(move_mouse) error = %v, want nil", err)
	}

	if want := []string{"move to (3,4)"}; !slices.Equal(rec.calls, want) {
		t.Errorf("calls = %q, want %q", rec.calls, want)
	}
}

func TestAdapter_ActionMoveFails(t *testing.T) {
	t.Parallel()

	rec := &recorder{moveErr: errInjection}

	err := NewAdapterWithBackend(nil, rec.backend()).
		PerformActionAtPoint(t.Context(), action.TypeMoveMouse, image.Pt(3, 4), 0)
	if got := derrors.GetCode(err); got != derrors.CodeActionFailed {
		t.Errorf("PerformActionAtPoint(move_mouse) error code = %v, want %v (error %v)",
			got, derrors.CodeActionFailed, err)
	}
}

func TestAdapter_ActionScrollRefused(t *testing.T) {
	t.Parallel()

	rec := &recorder{}

	err := NewAdapterWithBackend(nil, rec.backend()).
		PerformActionAtPoint(t.Context(), action.TypeScroll, image.Pt(0, 0), 0)
	if err == nil {
		t.Fatal("PerformActionAtPoint(scroll) error = nil, want a refusal")
	}

	if len(rec.calls) != 0 {
		t.Errorf("calls = %q, want none", rec.calls)
	}
}

func TestAdapter_ScrollReleasesHeld(t *testing.T) {
	t.Parallel()

	rec := &recorder{held: []action.MouseButton{action.ButtonLeft}}

	err := NewAdapterWithBackend(nil, rec.backend()).Scroll(t.Context(), 0, -10, 0)
	if err != nil {
		t.Fatalf("Scroll() error = %v", err)
	}

	if want := []string{releaseHeld, "scroll"}; !slices.Equal(rec.calls, want) {
		t.Errorf("calls = %q, want %q", rec.calls, want)
	}
}

func TestAdapter_ScrollFailure(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		scrollErr error
		wantCode  derrors.Code
	}{
		{
			name:      "a refused modifier stays CodeNotSupported",
			scrollErr: derrors.New(derrors.CodeNotSupported, "cannot present ctrl"),
			wantCode:  derrors.CodeNotSupported,
		},
		{
			name:      "any other failure is CodeActionFailed",
			scrollErr: errInjection,
			wantCode:  derrors.CodeActionFailed,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			rec := &recorder{scrollErr: testCase.scrollErr}

			err := NewAdapterWithBackend(
				nil,
				rec.backend(),
			).Scroll(t.Context(), 0, -10, action.ModCtrl)
			if got := derrors.GetCode(err); got != testCase.wantCode {
				t.Errorf(
					"Scroll() error code = %v, want %v (error %v)",
					got,
					testCase.wantCode,
					err,
				)
			}
		})
	}
}

func TestAdapter_ReleaseHeldIdempotent(t *testing.T) {
	t.Parallel()

	rec := &recorder{}
	adapter := NewAdapterWithBackend(nil, rec.backend())

	for attempt := range 3 {
		err := adapter.ReleaseHeldButtons(t.Context())
		if err != nil {
			t.Fatalf("ReleaseHeldButtons() attempt %d error = %v, want nil", attempt+1, err)
		}
	}

	if want := []string{releaseHeld, releaseHeld, releaseHeld}; !slices.Equal(rec.calls, want) {
		t.Errorf("calls = %q, want %q", rec.calls, want)
	}
}

func TestAdapter_ReleaseHeldCanceled(t *testing.T) {
	t.Parallel()

	rec := &recorder{}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := NewAdapterWithBackend(nil, rec.backend()).ReleaseHeldButtons(ctx)
	if err == nil {
		t.Fatal("ReleaseHeldButtons() on a canceled context error = nil, want an error")
	}

	if len(rec.calls) != 0 {
		t.Errorf("calls = %q, want none", rec.calls)
	}
}

// A failed post can change the held set, and a successful cleanup need not
// release every button. Only the tracker's settled state decides.
func TestAdapter_HeldMouseButtons(t *testing.T) {
	t.Parallel()

	var tracker mousestate.Tracker

	backend := (&recorder{scrollErr: errInjection}).backend()
	backend.HeldButtons = tracker.HeldButtons
	backend.Down = func(p image.Point, button action.MouseButton, mods action.Modifiers) error {
		tracker.SetDown(button, p, mods)

		if button != action.ButtonLeft {
			return nil
		}

		tracker.Clear(button) // macOS rolls a failed press back.

		return errInjection
	}
	backend.Up = func(_ image.Point, button action.MouseButton, _ action.Modifiers) error {
		if button == action.ButtonMiddle {
			tracker.Clear(button) // A failed move can still post the up.
		}

		return errInjection
	}
	backend.ReleaseAll = func() { tracker.Clear(action.ButtonRight) }

	bus := event.NewBus(nil)

	events, stop := bus.Subscribe(8)
	defer stop()

	adapter := NewAdapterWithBackend(nil, backend)
	adapter.PublishTo(bus)

	check := func(want string, changed bool) {
		t.Helper()

		if got := adapter.HeldMouseButtons(); got != want {
			t.Fatalf("held = %q, want %q", got, want)
		}

		if changed {
			select {
			case evt := <-events:
				if evt.Name != event.HeldMouseButtons || evt.HeldMouseButtons != want {
					t.Fatalf("event = %+v, want held buttons %q", evt, want)
				}
			default:
				t.Fatalf("no event for %q", want)
			}
		}

		if len(events) != 0 {
			t.Fatalf("unexpected event: %+v", <-events)
		}
	}

	perform := func(kind action.Type, wantErr bool) {
		t.Helper()

		err := adapter.PerformActionAtPoint(t.Context(), kind, image.Point{}, 0)
		if (err != nil) != wantErr {
			t.Fatalf("%s returned %v, wantErr %t", kind, err, wantErr)
		}
	}

	perform(action.TypeLeftMouseDown, true)
	check("", false)

	perform(action.TypeMiddleMouseDown, false)
	check("middle", true)
	perform(action.TypeRightMouseDown, false)
	check("right,middle", true)
	perform(action.TypeRightMouseUp, true)
	check("right,middle", false)

	err := adapter.ReleaseHeldButtons(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	check("middle", true)

	perform(action.TypeMiddleMouseToggle, true)
	check("", true)

	perform(action.TypeRightMouseDown, false)
	check("right", true)

	err = adapter.Scroll(t.Context(), 0, 1, 0)
	if err == nil {
		t.Fatal("scroll did not report injection failure")
	}

	check("", true)

	// Cleanup releases right but leaves middle held for the next attempt.
	perform(action.TypeRightMouseDown, false)
	check("right", true)
	perform(action.TypeMiddleMouseDown, false)
	check("right,middle", true)
	perform(action.TypeMiddleClick, true)
	check("middle", true)
	perform(action.TypeMiddleClick, true)
	check("middle", false)
}

func TestAdapter_PressDuringClick(t *testing.T) {
	t.Parallel()

	point := image.Pt(5, 7)
	pressed := make(chan error, 1)

	var adapter *Adapter

	rec := &recorder{}
	backend := rec.backend()
	backend.Click = func(_ image.Point, _ action.MouseButton, _ action.Modifiers) error {
		// Mode exit can release holds while a plain click is still posting.
		done := make(chan error, 1)
		go func() { done <- adapter.ReleaseHeldButtons(t.Context()) }()

		select {
		case err := <-done:
			if err != nil {
				return err
			}
		case <-time.After(time.Second):
			t.Error("cleanup waited for the click")

			return errInjection
		}

		// A new press must wait for the click's up.
		go func() {
			pressed <- adapter.PerformActionAtPoint(t.Context(), action.TypeRightMouseDown, point, 0)
		}()

		select {
		case err := <-pressed:
			t.Errorf("press finished during the click: %v", err)

			return errInjection
		case <-time.After(50 * time.Millisecond):
			return nil
		}
	}
	adapter = NewAdapterWithBackend(nil, backend)

	err := adapter.PerformActionAtPoint(t.Context(), action.TypeRightClick, point, 0)
	if err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-pressed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("press did not resume after the click")
	}

	want := []string{releaseHeld, releaseHeld, "right down at (5,7)"}
	if !slices.Equal(rec.calls, want) {
		t.Errorf("calls = %q, want %q", rec.calls, want)
	}
}

func TestAdapter_ClickAfterFailedRelease(t *testing.T) {
	t.Parallel()

	var tracker mousestate.Tracker
	tracker.SetDown(action.ButtonRight, image.Pt(1, 2), 0)

	rec := &recorder{}
	backend := rec.backend()
	backend.HeldButtons = tracker.HeldButtons

	var releases int

	backend.ReleaseAll = func() {
		releases++
		if releases == 2 {
			tracker.Clear(action.ButtonRight)
		}
	}

	adapter := NewAdapterWithBackend(nil, backend)
	point := image.Pt(5, 7)

	err := adapter.PerformActionAtPoint(t.Context(), action.TypeRightClick, point, 0)
	if !derrors.IsCode(err, derrors.CodeActionFailed) {
		t.Errorf("click after failed release returned %v, want an action failure", err)
	}

	if releases != 1 || !tracker.IsDown(action.ButtonRight) || len(rec.calls) != 0 {
		t.Fatalf("cleanups = %d, held = %v, calls = %q", releases, tracker.HeldButtons(), rec.calls)
	}

	if got := adapter.HeldMouseButtons(); got != "right" {
		t.Errorf("held after failed cleanup = %q, want right", got)
	}

	err = adapter.PerformActionAtPoint(t.Context(), action.TypeRightClick, point, 0)
	if err != nil {
		t.Fatal(err)
	}

	if tracker.AnyDown() || !slices.Equal(rec.calls, []string{"right click at (5,7)"}) {
		t.Errorf("held = %v, calls = %q, want only the new click", tracker.HeldButtons(), rec.calls)
	}

	if got := adapter.HeldMouseButtons(); got != "" {
		t.Errorf("held after retry = %q, want none", got)
	}
}

// Status must not wait under the mode lock for a press that could roll back.
func TestAdapter_HeldMouseButtonsDuringPress(t *testing.T) {
	t.Parallel()

	var tracker mousestate.Tracker
	tracker.SetDown(action.ButtonLeft, image.Point{}, 0)

	var adapter *Adapter

	backend := (&recorder{}).backend()
	backend.HeldButtons = tracker.HeldButtons
	backend.Down = func(p image.Point, button action.MouseButton, mods action.Modifiers) error {
		tracker.SetDown(button, p, mods)

		status := make(chan string, 1)

		go func() { status <- adapter.HeldMouseButtons() }()

		select {
		case got := <-status:
			if got != "left" {
				t.Errorf("held during post = %q, want left", got)
			}
		case <-time.After(time.Second):
			t.Error("status waited for injection")
		}

		return nil
	}
	adapter = NewAdapterWithBackend(nil, backend)

	err := adapter.PerformActionAtPoint(t.Context(), action.TypeRightMouseDown, image.Point{}, 0)
	if err != nil {
		t.Fatal(err)
	}

	if got := adapter.HeldMouseButtons(); got != "left,right" {
		t.Errorf("held after post = %q, want left,right", got)
	}
}
