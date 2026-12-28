package main

import (
	"context"
	"errors"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/weixiao-czy/data_base_agent/internal/reading"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

func (a *App) Analyze(papers []search.Paper, question string, useAI bool) (reading.Report, error) {
	return a.AnalyzeAs(papers, question, useAI, "")
}

func (a *App) AnalyzeAs(papers []search.Paper, question string, useAI bool, perspective string) (reading.Report, error) {
	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	a.mu.Lock()
	if _, busy := a.jobs["reading"]; busy {
		a.mu.Unlock()
		return reading.Report{}, errors.New("请等待当前解读完成或先取消")
	}
	a.jobs["reading"] = cancel
	a.mu.Unlock()
	defer func() { a.mu.Lock(); delete(a.jobs, "reading"); a.mu.Unlock() }()
	client, _ := a.clients()
	client.Progress = a.progress(ctx, "reading")
	return reading.AnalyzeAs(ctx, papers, question, useAI, client, perspective)
}

func (a *App) progress(ctx context.Context, task string) func(string) {
	return func(message string) {
		if ctx.Err() == nil && a.executable != "" {
			runtime.EventsEmit(a.ctx, "research-progress", task, message)
		}
	}
}
