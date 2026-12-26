// Package citations looks up explicit bibliographic links using stable IDs.
package citations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

type Graph struct {
	Center     search.Paper   `json:"center"`
	References []search.Paper `json:"references"`
	Citations  []search.Paper `json:"citations"`
	Warnings   []string       `json:"warnings"`
}

const (
	maxPapers = 10
	maxBytes  = 4 << 20
)

// Lookup does not access the user's LLM or search provider settings.
func Lookup(ctx context.Context, center search.Paper) (Graph, error) {
	return client{}.lookup(ctx, center)
}

type client struct{ transport http.RoundTripper }

func (c client) get(ctx context.Context, endpoint string, dest any) error {
	h := http.Client{Transport: c.transport, Timeout: 8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return errors.New("请求无效")
	}
	req.Header.Set("User-Agent", "LiteratureSearchAgent (+https://github.com/weixiao-czy/data_base_agent)")
	resp, err := h.Do(req)
	if err != nil {
		return errors.New("网络不可用或请求超时")
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 200:
	case 404:
		return errors.New("未收录该标识")
	case 429:
		return errors.New("达到请求上限，请稍后重试")
	default:
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil || len(data) > maxBytes || json.Unmarshal(data, dest) != nil {
		return errors.New("响应过大或格式无效")
	}
	return nil
}

type links func(context.Context, string, bool) ([]search.Paper, error)

// Fetch missing sides in parallel, merging results in a fixed order. A non-nil
// empty list means the provider answered successfully and needs no retry.
func (g *Graph) fill(ctx context.Context, id ids, provider, key string, fetch links) {
	sides := []struct {
		name   string
		target *[]search.Paper
		err    error
	}{
		{"参考文献", &g.References, nil},
		{"被引文献", &g.Citations, nil},
	}
	var wg sync.WaitGroup
	for i := range sides {
		side := &sides[i]
		if *side.target != nil {
			continue
		}
		wg.Go(func() {
			papers, err := fetch(ctx, key, i == 1)
			if err != nil {
				side.err = err
				return
			}
			*side.target = deduplicate(id, papers)
		})
	}
	wg.Wait()
	for _, side := range sides {
		if side.err != nil {
			g.Warnings = append(g.Warnings, fmt.Sprintf("%s %s查询失败（%v）", provider, side.name, side.err))
		}
	}
}

func (c client) lookup(ctx context.Context, center search.Paper) (Graph, error) {
	if err := ctx.Err(); err != nil {
		return Graph{}, err
	}
	id := identify(center)
	if id.semanticID() == "" && id.alex == "" {
		return Graph{}, errors.New("缺少有效的 DOI、arXiv、Semantic Scholar 或 OpenAlex 标识，无法确认引文关系")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	center.URL = search.SafeLink(center.URL)
	if center.URL == "" {
		switch {
		case id.scholar != "":
			center.URL = "https://www.semanticscholar.org/paper/" + id.scholar
		case id.alex != "":
			center.URL = "https://openalex.org/" + id.alex
		case id.arxiv != "":
			center.URL = "https://arxiv.org/abs/" + id.arxiv
		case id.doi != "":
			center.URL = "https://doi.org/" + id.doi
		}
	}
	if strings.TrimSpace(center.Title) == "" {
		center.Title = center.URL
	}
	g := Graph{Center: center, Warnings: []string{}}

	openAlex := func() {
		if id.alex == "" {
			if id.doi == "" {
				return
			}
			key, err := c.alexID(ctx, id.doi, &g.Center)
			if err != nil {
				g.Warnings = append(g.Warnings, fmt.Sprintf("OpenAlex 无法定位论文（%v）", err))
				return
			}
			id.alex = key
		}
		g.fill(ctx, id, "OpenAlex", id.alex, c.openAlex)
	}
	semantic := func() {
		if key := id.semanticID(); key != "" {
			g.fill(ctx, id, "Semantic Scholar", key, c.semantic)
		}
	}
	first, next := openAlex, semantic
	if id.scholar != "" || id.arxiv != "" && id.alex == "" {
		first, next = semantic, openAlex
	}
	first()
	if (g.References == nil || g.Citations == nil) && ctx.Err() == nil {
		next()
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return Graph{}, ctx.Err()
	}
	if g.References == nil && g.Citations == nil {
		return Graph{}, errors.New(strings.Join(g.Warnings, "。"))
	}
	if g.References == nil {
		g.References = []search.Paper{}
	}
	if g.Citations == nil {
		g.Citations = []search.Paper{}
	}
	return g, nil
}

func deduplicate(center ids, papers []search.Paper) []search.Paper {
	seen := map[string]bool{}
	out := make([]search.Paper, 0, maxPapers)
	for _, p := range papers {
		id := identify(p)
		doi := strings.ToLower(id.doi)
		if strings.TrimSpace(p.Title) == "" || p.URL == "" || seen[p.URL] || seen[doi] ||
			id.alex != "" && id.alex == center.alex ||
			id.scholar != "" && id.scholar == center.scholar ||
			doi != "" && strings.EqualFold(doi, center.doi) {
			continue
		}
		seen[p.URL] = true
		if doi != "" {
			seen[doi] = true
		}
		out = append(out, p)
		if len(out) == maxPapers {
			break
		}
	}
	return out
}
