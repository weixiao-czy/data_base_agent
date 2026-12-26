package main

import (
	"context"
	"errors"

	"github.com/weixiao-czy/data_base_agent/internal/citations"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

// Citations queries one hop only. Each drill-down explicitly starts a new lookup.
func (a *App) Citations(p search.Paper) (citations.Graph, error) {
	ctx, cancel := context.WithCancel(a.ctx)
	defer cancel()
	a.mu.Lock()
	if _, busy := a.jobs["citations"]; busy {
		a.mu.Unlock()
		return citations.Graph{}, errors.New("请等待当前引文查询完成或先取消")
	}
	a.jobs["citations"] = cancel
	a.mu.Unlock()
	defer func() { a.mu.Lock(); delete(a.jobs, "citations"); a.mu.Unlock() }()
	return citations.Lookup(ctx, p)
}
