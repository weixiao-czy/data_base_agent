// Package idea compares a private research idea with published titles and
// abstracts. Only the search phrases explicitly supplied by the user go out.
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

type Input struct {
	Idea    string   `json:"idea"`
	Queries []string `json:"queries"`
}

type Report struct {
	Total       int      `json:"total"`
	Queries     []Query  `json:"queries"`
	Matches     []Match  `json:"matches"`
	Suggestions []string `json:"suggestions"`
	Warning     string   `json:"warning"`
}

type Query struct {
	Query   string                `json:"query"`
	Sources []search.SourceStatus `json:"sources"`
	Count   int                   `json:"count"`
	Warning string                `json:"warning"`
}

type Match struct {
	Paper      search.Paper `json:"paper"`
	Overlap    []string     `json:"overlap"`
	Unverified []string     `json:"unverified"`
	Evidence   string       `json:"evidence"`
	Field      string       `json:"field"`
	Queries    []string     `json:"queries"`
}

func validate(input Input) ([]string, error) {
	valid := func(text string, max int) bool {
		return text != "" && !strings.ContainsRune(text, 0) && utf8.RuneCountInString(text) <= max
	}
	if !valid(strings.TrimSpace(input.Idea), 2000) {
		return nil, errors.New("请用 1 到 2000 个字符描述研究想法")
	}
	if len(input.Queries) < 1 || len(input.Queries) > 3 {
		return nil, errors.New("请明确填写 1 到 3 条可发送给论文数据库的检索词")
	}
	var queries []string
	for _, raw := range input.Queries {
		q := strings.TrimSpace(raw)
		if !valid(q, 200) || len(terms(q)) == 0 {
			return nil, errors.New("每条检索词需含有效术语，最长 200 个字符")
		}
		if !slices.ContainsFunc(queries, func(prev string) bool { return strings.EqualFold(prev, q) }) {
			queries = append(queries, q)
		}
	}
	return queries, nil
}

// Analyze validates all queries before making any requests. Each Discover call
// already fans out to multiple sources, so don't multiply that concurrency.
func Analyze(ctx context.Context, input Input, find func(context.Context, string, int) (search.Discovery, error)) (Report, error) {
	queries, err := validate(input)
	if err != nil {
		return Report{}, err
	}
	if find == nil {
		return Report{}, errors.New("检索服务不可用")
	}
	const limit = 15
	var candidates []Match
	failed := 0
	report := Report{Matches: []Match{}, Warning: "仅在已返回的标题与摘要中匹配原词，不自动翻译。术语重合不等于方法相同，未匹配也不能证明创新。"}
	for _, q := range queries {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}
		d, err := find(ctx, q, limit)
		if ctx.Err() != nil {
			return Report{}, ctx.Err()
		}
		info := Query{Query: q, Count: len(d.Papers), Sources: append([]search.SourceStatus{}, d.Sources...)}
		if err != nil && len(d.Papers) == 0 {
			failed++
			info.Warning = "本次检索失败，请稍后重试"
		} else if err != nil || slices.ContainsFunc(d.Sources, func(s search.SourceStatus) bool { return s.Warning != "" }) {
			info.Warning = "部分来源未完整返回，请查看来源详情"
		}
		report.Queries = append(report.Queries, info)
		for _, paper := range d.Papers {
			candidates = merge(candidates, paper, q)
		}
	}
	if failed == len(queries) {
		return Report{}, errors.New("所有检索均失败，无法评估重合情况。请检查网络或稍后重试")
	}
	report.Total = len(candidates)
	report.Matches = rank(candidates, queries, input.Idea)
	report.Suggestions = suggest(report.Matches)
	return report, ctx.Err()
}

func suggest(matches []Match) []string {
	if len(matches) == 0 {
		return []string{
			"本次没有可核对的术语重合。先分别检索方法、研究对象，再组合两者并尝试英文同义词。",
			"选一篇已知相关论文，沿引文网络查找使用不同术语的研究。",
		}
	}
	top := matches[0]
	shared := strings.Join(top.Overlap[:min(3, len(top.Overlap))], "、")
	out := []string{
		fmt.Sprintf("先读《%s》的方法和实验部分，确认「%s」是否真正用于解决与你相同的问题，还是只在背景中提及。", top.Paper.Title, shared),
	}
	if len(top.Unverified) == 0 {
		return append(out, "这篇论文已出现本次提取的全部术语。以它为基线，固定数据和评价指标，只改变你提出的关键步骤，验证改进能否重复。")
	}
	next := top.Unverified[0]
	for i, other := range matches[1:] {
		if slices.Contains(other.Overlap, next) {
			return append(out, fmt.Sprintf("第 %d 篇出现「%s」。对照两篇的研究对象和实验条件，检查是否已有工作把它与「%s」结合，再设计组合与单独使用的对照实验。", i+2, next, shared))
		}
	}
	return append(out, fmt.Sprintf("先核对第一篇全文是否涉及「%s」。用它的同义词与「%s」补检，若仍有差异，设计只改变这一条件的对照实验。", next, shared))
}
