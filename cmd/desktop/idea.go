package main

import (
	"time"

	"github.com/weixiao-czy/data_base_agent/internal/idea"
)

const ideaBusy = "请等待当前任务完成或先取消"

func (a *App) CheckIdea(input idea.Input) (idea.Report, error) {
	ctx, finish, err := a.startJob("idea", 90*time.Second, ideaBusy)
	if err != nil {
		return idea.Report{}, err
	}
	defer finish()
	client := a.settings().searchClient()
	return idea.Analyze(ctx, input, client.Discover)
}

// Only called by the separate, opt-in review dialog.
func (a *App) ReviewIdea(input idea.ReviewInput) (idea.ReviewReport, error) {
	return a.ReviewWithDepth(input, "")
}

func (a *App) ReviewWithDepth(input idea.ReviewInput, depth string) (idea.ReviewReport, error) {
	cfg := a.settings()
	// A deep review may need two model calls.
	timeout := 2*time.Duration(max(180, cfg.ModelTimeout))*time.Second + 10*time.Second
	ctx, finish, err := a.startJob("review", timeout, ideaBusy)
	if err != nil {
		return idea.ReviewReport{}, err
	}
	defer finish()
	llm := cfg.modelClient()
	llm.Progress = a.progress(ctx, "review")
	return idea.ReviewAtDepth(ctx, input, llm, depth)
}
