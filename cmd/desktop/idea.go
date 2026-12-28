package main

import (
	"context"
	"errors"
	"time"

	"github.com/weixiao-czy/data_base_agent/internal/idea"
)

func (a *App) ideaTask(id string) (context.Context, func(), error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, busy := a.jobs[id]; busy {
		return nil, nil, errors.New("请等待当前任务完成或先取消")
	}
	timeout := 90 * time.Second
	if id == "review" {
		timeout = 2*time.Duration(max(180, a.config.ModelTimeout))*time.Second + 10*time.Second
	}
	ctx, cancel := context.WithTimeout(a.ctx, timeout)
	a.jobs[id] = cancel
	return ctx, func() {
		cancel()
		a.mu.Lock()
		defer a.mu.Unlock()
		delete(a.jobs, id)
	}, nil
}

func (a *App) CheckIdea(input idea.Input) (idea.Report, error) {
	ctx, done, err := a.ideaTask("idea")
	if err != nil {
		return idea.Report{}, err
	}
	defer done()
	_, client := a.clients()
	return idea.Analyze(ctx, input, client.Discover)
}

// Only called by the separate, opt-in review dialog.
func (a *App) ReviewIdea(input idea.ReviewInput) (idea.ReviewReport, error) {
	return a.ReviewWithDepth(input, "")
}

func (a *App) ReviewWithDepth(input idea.ReviewInput, depth string) (idea.ReviewReport, error) {
	ctx, done, err := a.ideaTask("review")
	if err != nil {
		return idea.ReviewReport{}, err
	}
	defer done()
	llm, _ := a.clients()
	llm.Progress = a.progress(ctx, "review")
	return idea.ReviewAtDepth(ctx, input, llm, depth)
}
