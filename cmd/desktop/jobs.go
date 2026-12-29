package main

import (
	"context"
	"errors"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// A canceled job keeps its ID until its owner returns and calls finish.
// A zero timeout inherits the desktop context's deadline.
func (a *App) startJob(id string, timeout time.Duration, busy string) (context.Context, func(), error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, exists := a.jobs[id]; exists {
		return nil, nil, errors.New(busy)
	}
	var ctx context.Context
	var cancel context.CancelFunc
	if timeout > 0 {
		ctx, cancel = context.WithTimeout(a.ctx, timeout)
	} else {
		ctx, cancel = context.WithCancel(a.ctx)
	}
	a.jobs[id] = cancel
	finish := func() {
		cancel()
		a.mu.Lock()
		defer a.mu.Unlock()
		delete(a.jobs, id)
	}
	return ctx, finish, nil
}

func (a *App) Cancel() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, cancel := range a.jobs {
		cancel()
	}
}

func (a *App) CancelJob(id string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if cancel := a.jobs[id]; cancel != nil {
		cancel()
	}
}

func (a *App) progress(ctx context.Context, task string) func(string) {
	return func(message string) {
		if ctx.Err() == nil && a.executable != "" {
			runtime.EventsEmit(a.ctx, "research-progress", task, message)
		}
	}
}
