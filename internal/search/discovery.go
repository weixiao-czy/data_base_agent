package search

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"unicode"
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
	run := func(b *batch) {
		papers, err := c.fetch(ctx, b.find, query, limit)
		b.papers = unique(papers, limit)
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
		result.Papers = cli.papers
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
	if len(result.Papers) == 0 && len(failures) > 0 {
		return result, fmt.Errorf("未取得结果，部分检索未完成：%w", errors.Join(failures...))
	}
	return result, nil
}

// Compare title term coverage first. Within each relevance tier, interleave
// providers by their native result position so a fast or large source cannot
// crowd out the others. The scores are never interpreted as novelty estimates.
func rank(query string, sources []batch, limit int) []Paper {
	type candidate struct {
		paper          Paper
		hits, position int
	}
	var candidates []candidate
	terms := titleTerms(query)
	for _, source := range sources {
		for i, p := range source.papers {
			hits := 0
			for word := range titleTerms(p.Title) {
				if terms[word] {
					hits++
				}
			}
			candidates = append(candidates, candidate{p, hits, i})
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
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
