package main

import (
	"github.com/weixiao-czy/data_base_agent/internal/citations"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

// Citations queries one hop only. Each drill-down explicitly starts a new lookup.
func (a *App) Citations(p search.Paper) (citations.Graph, error) {
	ctx, finish, err := a.startJob("citations", 0, "请等待当前引文查询完成或先取消")
	if err != nil {
		return citations.Graph{}, err
	}
	defer finish()
	return citations.Lookup(ctx, p)
}
