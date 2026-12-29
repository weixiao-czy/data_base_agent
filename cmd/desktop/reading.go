package main

import (
	"github.com/weixiao-czy/data_base_agent/internal/reading"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

func (a *App) Analyze(papers []search.Paper, question string, useAI bool) (reading.Report, error) {
	return a.AnalyzeAs(papers, question, useAI, "")
}

func (a *App) AnalyzeAs(papers []search.Paper, question string, useAI bool, perspective string) (reading.Report, error) {
	ctx, finish, err := a.startJob("reading", 0, "请等待当前解读完成或先取消")
	if err != nil {
		return reading.Report{}, err
	}
	defer finish()
	client := a.settings().modelClient()
	client.Progress = a.progress(ctx, "reading")
	return reading.AnalyzeAs(ctx, papers, question, useAI, client, perspective)
}
