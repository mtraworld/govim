package mocks

import (
	"context"
	"image"

	"github.com/y3owk1n/neru/v2/internal/domain/action"
	"github.com/y3owk1n/neru/v2/internal/domain/event"
	"github.com/y3owk1n/neru/v2/internal/ports"
)

// MockMousePort is a mock implementation of ports.MousePort.
type MockMousePort struct {
	PublishToFunc            func(*event.Bus)
	HeldMouseButtonsFunc     func() string
	PerformActionAtPointFunc func(context.Context, action.Type, image.Point, action.Modifiers) error
	ScrollFunc               func(context.Context, int, int, action.Modifiers) error
	ScrollDoneFunc           func() <-chan struct{}
	ReleaseHeldButtonsFunc   func(context.Context) error
}

// PublishTo implements ports.MousePort.
func (m *MockMousePort) PublishTo(bus *event.Bus) {
	if m.PublishToFunc != nil {
		m.PublishToFunc(bus)
	}
}

// HeldMouseButtons implements ports.MousePort.
func (m *MockMousePort) HeldMouseButtons() string {
	if m.HeldMouseButtonsFunc != nil {
		return m.HeldMouseButtonsFunc()
	}

	return ""
}

// PerformActionAtPoint implements ports.MousePort.
func (m *MockMousePort) PerformActionAtPoint(
	ctx context.Context,
	actionType action.Type,
	point image.Point,
	modifiers action.Modifiers,
) error {
	if m.PerformActionAtPointFunc != nil {
		return m.PerformActionAtPointFunc(ctx, actionType, point, modifiers)
	}

	return nil
}

// Scroll implements ports.MousePort.
func (m *MockMousePort) Scroll(
	ctx context.Context,
	deltaX, deltaY int,
	modifiers action.Modifiers,
) error {
	if m.ScrollFunc != nil {
		return m.ScrollFunc(ctx, deltaX, deltaY, modifiers)
	}

	return nil
}

// ScrollDone implements ports.MousePort.
func (m *MockMousePort) ScrollDone() <-chan struct{} {
	if m.ScrollDoneFunc != nil {
		return m.ScrollDoneFunc()
	}

	done := make(chan struct{})
	close(done)

	return done
}

// ReleaseHeldButtons implements ports.MousePort.
func (m *MockMousePort) ReleaseHeldButtons(ctx context.Context) error {
	if m.ReleaseHeldButtonsFunc != nil {
		return m.ReleaseHeldButtonsFunc(ctx)
	}

	return nil
}

var _ ports.MousePort = (*MockMousePort)(nil)
