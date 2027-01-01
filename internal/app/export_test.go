package app

import (
	"context"

	"github.com/y3owk1n/neru/v2/internal/adapter/ipc"
	"github.com/y3owk1n/neru/v2/internal/domain/event"
)

// HandleCommand sends one IPC command through the controller the socket
// serves, so a journey can drive what a CLI command or script sends.
func (a *App) HandleCommand(ctx context.Context, cmd ipc.Command) ipc.Response {
	return a.ipcController.HandleCommand(ctx, cmd)
}

// CheckLiveness runs one liveness check now, as the watcher does on its tick.
func (a *App) CheckLiveness() {
	a.checkLiveness()
}

// Watch runs the same stream a watch command opens.
func (a *App) Watch(ctx context.Context, cmd ipc.Command, emit func(any) error) error {
	return a.ipcController.Streams[cmd.Action](ctx, cmd, emit)
}

// HookFinished lets a journey wait until a second change can run the hook again.
func (a *App) HookFinished(name event.Name, seq uint64) bool {
	runner := a.hookRunner
	runner.mu.Lock()
	defer runner.mu.Unlock()

	state := runner.hooks[name]

	return state != nil && state.from == seq && !state.busy
}
