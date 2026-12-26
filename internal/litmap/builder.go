package litmap

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

type Builder struct {
	Search                                           func(context.Context, string, int) ([]search.Paper, error)
	Chat                                             func(context.Context, string, string) (string, error)
	Progress                                         func(string)
	MaxQueries, SeedLimit, PerTopic, TopicsPerAspect int
	interval                                         time.Duration
}

// A run owns the cross-branch state for one topic. Builder itself can be reused.
type run struct {
	Builder
	meta     *Meta
	seen     map[string]bool
	failures int
}

func (b *Builder) defaults() error {
	if b.Progress == nil {
		b.Progress = func(string) {}
	}
	if b.MaxQueries == 0 {
		b.MaxQueries = 20
	}
	if b.SeedLimit == 0 {
		b.SeedLimit = 12
	}
	if b.PerTopic == 0 {
		b.PerTopic = 3
	}
	if b.TopicsPerAspect == 0 {
		b.TopicsPerAspect = 3
	}
	if b.MaxQueries < 1 || b.SeedLimit < 1 || b.SeedLimit > 30 || b.PerTopic < 1 || b.PerTopic > 30 || b.TopicsPerAspect < 1 || b.TopicsPerAspect > 10 {
		return errors.New("检索次数应为正数，文献数上限为 30，每个维度最多 10 个方向")
	}
	if b.interval == 0 {
		b.interval = 400 * time.Millisecond
	}

	return nil
}

func (b Builder) Build(ctx context.Context, topic string) (*Map, error) {
	topic = strings.TrimSpace(topic)
	if b.Search == nil || topic == "" || utf8.RuneCountInString(topic) > 2000 {
		return nil, errors.New("需要有效检索服务和 1 至 2000 字的主题")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if err := b.defaults(); err != nil {
		return nil, err
	}
	m := &Map{Topic: topic, Root: Node{ID: "root", Label: topic, Note: "研究主题"},
		Meta: Meta{PerTopic: b.PerTopic, Errors: []string{}, Strategy: "规则模板"}}
	meta := &m.Meta
	meta.SearchTopic = b.resolve(ctx, topic)

	r := run{Builder: b, meta: meta, seen: make(map[string]bool)}
	b.Progress("[1/4] 检索种子文献 · " + meta.SearchTopic)
	seeds, err := r.lookup(ctx, meta.SearchTopic, b.SeedLimit)
	if err != nil {
		return nil, err
	}
	meta.SeedCount = len(seeds)
	if len(seeds) > 0 {
		m.Root.add("种子文献", "直接以主题检索到的代表性文献，作为发散起点").Papers = seeds
	}

	if b.MaxQueries > 1 {
		b.Progress("[2/4] 发散研究维度")
		plans, usedLLM := b.expand(ctx, meta.SearchTopic, seeds)
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if usedLLM {
			meta.Strategy = "大模型"
		} else if b.Chat != nil {
			meta.Errors = append(meta.Errors, "模型发散失败，已使用规则模板")
		}

		if err := r.addBranches(ctx, &m.Root, plans); err != nil {
			return nil, err
		}
	}
	if r.failures == meta.QueriesUsed {
		return nil, errors.New("文献检索全部失败，请检查网络和检索服务配置")
	}
	b.Progress("[4/4] 组装层级结构")
	m.GeneratedAt = time.Now().Format(time.DateTime)
	if err := m.recount(); err != nil {
		return nil, err
	}
	return m, nil
}

// Apply a global deduplication set across seeds and every branch.
func (r *run) lookup(ctx context.Context, query string, limit int) ([]Brief, error) {
	meta := r.meta
	if meta.QueriesUsed > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(r.interval):
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	meta.QueriesUsed++
	papers, err := r.Search(ctx, query, limit)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		r.failures++
		meta.Errors = append(meta.Errors, fmt.Sprintf("%s：%v", query, err))
		return nil, nil
	}
	kept := []Brief{}
	for _, p := range papers {
		key := paperKey(p)
		if r.seen[key] {
			meta.DuplicatesRemoved++
			continue
		}
		r.seen[key] = true
		abstract := p.Abstract
		if utf8.RuneCountInString(abstract) > 400 {
			abstract = clip(abstract, 400) + "…"
		}
		kept = append(kept, Brief{Title: p.Title, Authors: p.Authors[:min(6, len(p.Authors))], Year: p.Year,
			Venue: p.Venue, DOI: p.DOI, URL: p.URL, Source: p.Source, Abstract: abstract, Via: query})
		if len(kept) == limit {
			break
		}
	}
	return kept, nil
}

func (r *run) addBranches(ctx context.Context, root *Node, plans [][]direction) error {
	meta := r.meta
	// Round-robin allocation preserves coverage before spending the remaining
	// budget on the second and third question of each aspect.
	quota := make([]int, len(plans))
	budget := r.MaxQueries - 1
	for j := range r.TopicsPerAspect {
		for i, plan := range plans {
			if j < len(plan) && budget > 0 {
				quota[i]++
				budget--
			}
		}
	}
	for i, plan := range plans {
		if quota[i] == 0 {
			continue
		}
		aspect := root.add(aspects[i].label, aspects[i].note)
		for _, tp := range plan[:quota[i]] {
			r.Progress(fmt.Sprintf("[3/4] %s · %s（%d/%d）", aspect.Label, tp.Label, meta.QueriesUsed+1, r.MaxQueries-budget))
			node := aspect.add(tp.Label, "检索式："+tp.Query)
			node.Query = tp.Query
			duplicates, failed := meta.DuplicatesRemoved, r.failures
			papers, err := r.lookup(ctx, tp.Query, r.PerTopic)
			if err != nil {
				return err
			}
			node.Papers = papers
			if len(node.Papers) == 0 {
				switch {
				case failed < r.failures:
					node.Note += "（检索失败）"
				case duplicates < meta.DuplicatesRemoved:
					node.Note += "（文献均已在其他分支列出）"
				default:
					node.Note += "（该方向暂时没有检索到文献）"
				}
			}
		}
	}

	return nil
}

func paperKey(p search.Paper) string {
	if doi := strings.TrimSpace(p.DOI); doi != "" {
		return "doi:" + strings.ToLower(doi)
	}
	if u := strings.TrimSpace(p.URL); u != "" {
		return "url:" + strings.ToLower(u)
	}
	return "title:" + strings.ToLower(strings.Join(strings.Fields(p.Title), ""))
}

func clip(s string, n int) string {
	r := []rune(s)
	return string(r[:min(n, len(r))])
}
