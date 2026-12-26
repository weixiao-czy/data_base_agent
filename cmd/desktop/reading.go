package main

import (
	"context"
	"errors"

	"github.com/weixiao-czy/data_base_agent/internal/reading"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

func (a *App) Analyze(papers []search.Paper, question string, useAI bool) (reading.Report, error) {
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
	return reading.Analyze(ctx, papers, question, useAI, client)
}
