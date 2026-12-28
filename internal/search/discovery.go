package search

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/weixiao-czy/data_base_agent/internal/subject"
)

type Discovery struct {
	Papers  []Paper        `json:"papers"`
	Sources []SourceStatus `json:"sources"`
}

type SourceStatus struct {
	Name    string `json:"name"`
	Count   int    `json:"count"` // Valid candidates before cross-source deduplication and truncation.
	Warning string `json:"warning"`
}

type batch struct {
	name   string
	find   provider
	papers []Paper
	err    error
}

// Discover queries the public indexes independently. Search remains the lighter
// fallback-based path for maps, where a single topic can generate many queries.
func (c *Client) Discover(ctx context.Context, query string, limit int) (Discovery, error) {
	query = strings.TrimSpace(query)
	if err := validateQuery(query, limit); err != nil {
		return Discovery{}, err
	}
	if err := ctx.Err(); err != nil {
		return Discovery{}, err
	}
	var sources []batch
	if c.sciKey() != "" {
		sources = append(sources, batch{name: "SciMaster", find: c.sciMCP})
	}
	sources = append(sources,
		batch{name: "Crossref", find: c.crossref},
		batch{name: "arXiv", find: c.arxiv},
		batch{name: "OpenAlex", find: c.openAlex},
		batch{name: "Europe PMC", find: c.europePMC},
	)
	pool := limit
	if subject.Recognize(query).English != "" {
		pool = min(50, max(20, limit*2))
	}
	run := func(b *batch) {
		papers, err := c.fetch(ctx, b.find, query, pool)
		b.papers = unique(papers, pool)
		b.err = err
	}
	var wg sync.WaitGroup
	for i := range sources {
		wg.Go(func() { run(&sources[i]) })
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return Discovery{}, err
	}
	result := Discovery{Papers: rank(query, sources, limit)}
	if len(result.Papers) == 0 && c.EnableCLI {
		cli := batch{name: "SciMaster CLI", find: c.sciCLI}
		run(&cli)
		if err := ctx.Err(); err != nil {
			return Discovery{}, err
		}
		sources = append(sources, cli)
		result.Papers = rank(query, []batch{cli}, limit)
	}
	var failures []error
	for _, b := range sources {
		status := SourceStatus{Name: b.name, Count: len(b.papers)}
		if b.err != nil {
			switch {
			case errors.Is(b.err, context.DeadlineExceeded):
				status.Warning = b.name + " 请求超时"
			case strings.HasPrefix(b.name, "SciMaster"):
				// Process launch errors can contain local paths.
				status.Warning = b.name + " 不可用，请检查本机配置"
			default:
				status.Warning = b.err.Error()
			}
			failures = append(failures, errors.New(status.Warning))
		}
		result.Sources = append(result.Sources, status)
	}
	if len(result.Papers) == 0 && len(failures) == len(sources) {
		return result, fmt.Errorf("未取得结果，部分检索未完成：%w", errors.Join(failures...))
	}
	return result, nil
}

// Compare title term coverage first. Within each relevance tier, interleave
// providers by their native result position so a fast or large source cannot
// crowd out the others. The scores are never interpreted as novelty estimates.
func rank(query string, sources []batch, limit int) []Paper {
	type candidate struct {
		paper                 Paper
		score, hits, position int
	}
	var candidates []candidate
	terms := titleTerms(query)
	filter := newRelevance(query)
	for _, source := range sources {
		for i, p := range source.papers {
			title := titleTerms(p.Title)
			score, ok := filter.score(p, title)
			if !ok {
				continue
			}
			hits := 0
			for word := range title {
				if terms[word] {
					hits++
				}
			}
			candidates = append(candidates, candidate{p, score, hits, i})
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.score != b.score {
			return a.score > b.score
		}
		if a.hits != b.hits {
			return a.hits > b.hits
		}
		return a.position < b.position
	})
	out := make([]Paper, 0, limit)
	// Remember identifiers even if we later prefer another source's abstract.
	type record struct {
		id    paperID
		index int
	}
	var seen []record
	for _, item := range candidates {
		p := item.paper
		id := identity(p)
		i := len(out)
		for _, prev := range seen {
			if prev.id.matches(id) {
				i = prev.index
				break
			}
		}
		if i == len(out) {
			if len(out) == limit {
				continue
			}
			out = append(out, p)
		} else if out[i].Abstract == "" && p.Abstract != "" {
			// Keep the complete record from one source, including its provenance.
			out[i] = p
		}
		seen = append(seen, record{id, i})
	}
	return out
}

func titleTerms(text string) map[string]bool {
	terms := make(map[string]bool)
	for _, word := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}) {
		terms[word] = true
		// Adjacent Han pairs also match a phrase embedded in a longer title.
		var prev rune
		for _, r := range word {
			if unicode.Is(unicode.Han, prev) && unicode.Is(unicode.Han, r) {
				terms[string(prev)+string(r)] = true
			}
			prev = r
		}
	}
	return terms
}

var supplemental = regexp.MustCompile(`(?i)^\s*(?:(?:supplementary )?(?:fig(?:ure)?\.?|table|video|dataset)\s*\d+\s*[:.]|review of:)`)
var generic = titleTerms("理论分析 理论研究 实践应用 机制原理 数学推导 参数作用 研究方法 方法研究 对比分析 相关领域 影响因素 research analysis study theory theoretical comparison application method effects the and with from for")
var theory = regexp.MustCompile(`(?i)expressiv|representation power|theoretical|capacity|approximation|low.rank|bottleneck|geometric analysis|表达能力|理论分析|低秩`)

type relevance struct {
	query                string
	concept              subject.Concept
	compare, theoretical bool
	anchors              map[string]bool
}

func newRelevance(query string) relevance {
	c := subject.Recognize(query)
	r := relevance{query: query, concept: c, compare: c.CompareHeads(query), theoretical: theory.MatchString(query), anchors: map[string]bool{}}
	for word := range titleTerms(query) {
		if generic[word] || utf8.RuneCountInString(word) < 2 {
			continue
		}
		r.anchors[word] = true
	}
	return r
}

func (r relevance) score(p Paper, title map[string]bool) (int, bool) {
	if supplemental.MatchString(p.Title) {
		return 0, false
	}
	if r.concept.English != "" {
		inTitle := r.concept.Matches(p.Title)
		if !inTitle && !r.concept.Matches(p.Abstract) {
			return 0, false
		}
		if r.compare && !r.concept.CompareHeads(p.Title) && !r.concept.CompareHeads(p.Abstract) {
			return 0, false
		}
		if r.theoretical && !theory.MatchString(p.Title) && !theory.MatchString(p.Abstract) {
			return 0, false
		}
		score := 1
		if inTitle {
			score += 2
		}
		if r.compare && r.concept.CompareHeads(p.Title) || r.theoretical && theory.MatchString(p.Title) {
			score += 4
		}
		return score, true
	}
	// Allow identifier lookup and very short names. Otherwise a candidate
	// must have a non-generic title or abstract match, not just provider rank.
	if len(r.anchors) == 0 {
		return 0, true
	}
	hits := 0
	for term := range title {
		if r.anchors[term] {
			hits++
		}
	}
	if hits > 0 {
		return hits + 1, true
	}
	for term := range titleTerms(p.Abstract) {
		if r.anchors[term] {
			return 1, true
		}
	}
	identifier := strings.TrimPrefix(strings.ToLower(r.query), "arxiv:")
	return 0, (p.DOI != "" && strings.EqualFold(bareDOI(p.DOI), bareDOI(r.query))) || strings.EqualFold(p.URL, r.query) || strings.EqualFold(p.URL, "https://arxiv.org/abs/"+identifier)
}
