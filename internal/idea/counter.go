package idea

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

// CounterSeed deliberately excludes the idea and the first report's inferred
// terms. Both may contain private information that should never become queries.
type CounterSeed struct {
	Queries []string       `json:"queries"`
	Papers  []search.Paper `json:"papers,omitempty"`
}

type CounterInput struct {
	Seed    CounterSeed `json:"seed"`
	Idea    string      `json:"idea"`
	Queries []string    `json:"queries"`
}

func (s CounterSeed) check() error {
	if len(s.Papers) > 10 {
		return errors.New("请提供首轮展示的最多 10 篇论文")
	}
	for _, p := range s.Papers {
		if utf8.RuneCountInString(p.Title) > 2000 || len(p.DOI)+len(p.URL) > 8192 {
			return errors.New("首轮文献信息过长")
		}
	}
	_, err := validate(Input{Idea: "preview", Queries: s.Queries})
	return err
}

func queryKey(q string) string {
	return strings.Join(strings.Fields(strings.ToLower(q)), " ")
}

// PreviewCounter works offline. Expand the search in three directions:
// alternative terminology, neighboring work in titles and combined concepts.
func PreviewCounter(seed CounterSeed) ([]string, error) {
	if err := seed.check(); err != nil {
		return nil, err
	}
	used := map[string]bool{}
	var anchors []string
	for _, q := range seed.Queries {
		used[queryKey(q)] = true
		t := terms(q)
		anchors = append(anchors, t[:min(2, len(t))]...)
	}
	var out []string
	add := func(q string) {
		k := queryKey(q)
		if len(out) < 3 && !used[k] && utf8.RuneCountInString(k) <= 200 && len(terms(k)) > 0 {
			out = append(out, k)
			used[k] = true
		}
	}
	// Expand common technical vocabulary without depending on a model or
	// silently sending the original topic to a translation service.
	public := index(strings.Join(seed.Queries, " "))
	if public.has("rag") || public.has("retrieval") && public.has("generation") || public.has("检索增强") {
		add("active retrieval augmented generation")
		if public.has("citation") || public.has("attribution") || public.has("引用") || public.has("hallucination") {
			add("post hoc attribution revision language models")
		}
	}
	// A term found across several titles is a stronger expansion candidate
	// than a one-off word. Preserve the input order for ties.
	count := map[string]int{}
	var related []string
	for _, p := range seed.Papers {
		for _, w := range terms(p.Title) {
			if public.has(w) || strings.Contains(" review survey analysis approach methods systematic model models ", " "+w+" ") {
				continue
			}
			if count[w] == 0 {
				related = append(related, w)
			}
			count[w]++
		}
	}
	slices.SortStableFunc(related, func(a, b string) int { return count[b] - count[a] })
	first := terms(seed.Queries[0])
	base := strings.Join(first[:min(2, len(first))], " ")
	if len(related) > 0 {
		add(base + " " + related[0])
	}
	add(strings.Join(anchors, " "))
	add(base + " comparative evaluation")
	add(base + " replication")
	add(base + " alternative methods")
	return out, nil
}

// CounterSearch runs only caller-confirmed queries. It never implicitly runs
// the preview. Count only papers not present in the supplied first-round list.
func CounterSearch(ctx context.Context, input CounterInput, find func(context.Context, string, int) (search.Discovery, error)) (Report, error) {
	if err := input.Seed.check(); err != nil {
		return Report{}, err
	}
	if find == nil {
		return Report{}, errors.New("检索服务不可用")
	}
	for _, q := range input.Queries {
		for _, old := range input.Seed.Queries {
			if queryKey(q) == queryKey(old) {
				return Report{}, errors.New("反驳检索需要不同于首轮的检索词")
			}
		}
	}
	fresh := func(ctx context.Context, q string, limit int) (search.Discovery, error) {
		d, err := find(ctx, q, limit)
		d.Papers = slices.DeleteFunc(slices.Clone(d.Papers), func(p search.Paper) bool {
			return slices.ContainsFunc(input.Seed.Papers, func(old search.Paper) bool {
				return search.SamePaper(old, p)
			})
		})
		return d, err
	}
	r, err := Analyze(ctx, Input{Idea: input.Idea, Queries: input.Queries}, fresh)
	if err != nil {
		return Report{}, err
	}
	r.Warning = "已排除提供的首轮论文。候选仅提示可能的反例，不能据此断定已有相同工作或证明首创。"
	if len(r.Matches) == 0 {
		r.Suggestions = []string{"未检出可核对的新线索。可尝试方法别名、相邻领域术语，或沿相关论文的引文网络继续核实。"}
		return r, nil
	}
	// Prefer candidates bridging first-round terminology and new vocabulary.
	type priority struct{ groups, hits int }
	score := func(m Match) priority {
		d := index(m.Paper.Title + " " + m.Paper.Abstract)
		var p priority
		for _, q := range input.Seed.Queries {
			hit := false
			for _, term := range terms(q) {
				if d.has(term) {
					p.hits++
					hit = true
				}
			}
			if hit {
				p.groups++
			}
		}
		return p
	}
	slices.SortStableFunc(r.Matches, func(a, b Match) int {
		x, y := score(a), score(b)
		if x.groups != y.groups {
			return y.groups - x.groups
		}
		return y.hits - x.hits
	})
	top := r.Matches[0]
	clue := strings.Join(top.Overlap[:min(3, len(top.Overlap))], "、")
	r.Suggestions = []string{
		fmt.Sprintf("先核对《%s》中的「%s」。如果它已在同一任务、相同约束下实现你提出的关键步骤，就需要收窄创新主张。", top.Paper.Title, clue),
		"核查原文方法、发表时间和实验基线，区分已有实现与背景提及。若仅效果不同，检查是否在同一数据、指标和资源预算下比较。",
	}
	return r, nil
}
