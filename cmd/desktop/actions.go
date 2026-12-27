package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/weixiao-czy/data_base_agent/internal/litmap"
	"github.com/weixiao-czy/data_base_agent/internal/planning"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

type Request struct {
	ID      string           `json:"id"`
	Action  string           `json:"action"`
	Topic   string           `json:"topic"`
	Focus   string           `json:"focus"`
	History []planning.Entry `json:"history"`
	Round   int              `json:"round"`
}
type Reply struct {
	Question *planning.Question    `json:"question,omitempty"`
	Card     *planning.Card        `json:"card,omitempty"`
	Papers   []search.Paper        `json:"papers,omitempty"`
	Sources  []search.SourceStatus `json:"sources,omitempty"`
	Map      *Document             `json:"map,omitempty"`
	Warning  string                `json:"warning,omitempty"`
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

func (a *App) Run(r Request) (Reply, error) {
	var out Reply
	if r.ID == "" || strings.TrimSpace(r.Topic) == "" || utf8.RuneCountInString(r.Topic) > 2000 {
		return out, errors.New("请输入 1 到 2000 个字符")
	}
	ctx, cancel := context.WithTimeout(a.ctx, 10*time.Minute)
	defer cancel()
	a.mu.Lock()
	if _, ok := a.jobs[r.ID]; ok {
		a.mu.Unlock()
		return out, errors.New("请求重复")
	}
	a.jobs[r.ID] = cancel
	cfg := a.config
	a.mu.Unlock()
	defer func() { a.mu.Lock(); delete(a.jobs, r.ID); a.mu.Unlock() }()
	llm, provider := a.clients()
	var err error
	switch r.Action {
	case "restate":
		q := llm.Restate(ctx, r.Topic)
		out.Question = &q
	case "probe":
		select {
		case a.slots <- struct{}{}:
			defer func() { <-a.slots }()
		case <-ctx.Done():
			return out, ctx.Err()
		}
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		q := llm.Probe(ctx, r.Focus, r.History, r.Round, cfg.Rounds)
		out.Question = &q
	case "plan":
		card, warn := llm.Plan(ctx, r.Topic, r.Focus, r.History)
		out.Card, out.Warning = &card, warn
	case "search":
		result, e := provider.Discover(ctx, r.Topic, cfg.Limit)
		out.Papers, out.Sources, err = result.Papers, result.Sources, e
	case "map":
		b := litmap.Builder{Search: provider.Search, Progress: func(s string) { runtime.EventsEmit(a.ctx, "progress", r.ID, s) }}
		if cfg.Key != "" {
			b.Chat = llm.Chat
		}
		m, e := b.Build(ctx, r.Topic)
		if e != nil {
			return out, e
		}
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		out.Map, err = a.saveMap(m)
		if len(m.Meta.Errors) > 0 {
			out.Warning = fmt.Sprintf("有 %d 条检索提示，详见地图 JSON。", len(m.Meta.Errors))
		}
	default:
		return out, errors.New("未知操作")
	}
	if ctx.Err() != nil {
		return Reply{}, ctx.Err()
	}
	return out, err
}

func (a *App) OpenLink(raw string) error {
	link := search.SafeLink(raw)
	if link == "" {
		return errors.New("链接无效")
	}
	runtime.BrowserOpenURL(a.ctx, link)
	return nil
}
