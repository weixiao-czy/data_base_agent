package main

import (
	"time"

	"github.com/weixiao-czy/data_base_agent/internal/idea"
)

func (a *App) PreviewCounter(seed idea.CounterSeed) ([]string, error) {
	return idea.PreviewCounter(seed)
}

func (a *App) CounterSearch(input idea.CounterInput) (idea.Report, error) {
	ctx, finish, err := a.startJob("counter", 90*time.Second, ideaBusy)
	if err != nil {
		return idea.Report{}, err
	}
	defer finish()
	client := a.settings().searchClient()
	return idea.CounterSearch(ctx, input, client.Discover)
}
