package main

import "github.com/weixiao-czy/data_base_agent/internal/idea"

func (a *App) PreviewCounter(seed idea.CounterSeed) ([]string, error) {
	return idea.PreviewCounter(seed)
}

func (a *App) CounterSearch(input idea.CounterInput) (idea.Report, error) {
	ctx, done, err := a.ideaTask("counter")
	if err != nil {
		return idea.Report{}, err
	}
	defer done()
	_, client := a.clients()
	return idea.CounterSearch(ctx, input, client.Discover)
}
