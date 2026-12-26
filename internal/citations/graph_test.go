package citations

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

type fixture func(*http.Request) (*http.Response, error)

func (f fixture) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(status int, text string) (*http.Response, error) {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(text))}, nil
}

func TestDOIDirectionsAndDrillDown(t *testing.T) {
	c := client{fixture(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.openalex.org" {
			t.Errorf("unexpected host: %s", r.URL.Host)
		}
		if r.URL.Path == "/works/https://doi.org/10.1000/Example" {
			return response(200, `{"id":"https://openalex.org/W1","title":"Center","publication_year":2020}`)
		}
		switch r.URL.Query().Get("filter") {
		case "cited_by:W1":
			return response(200, `{"results":[{"id":"https://openalex.org/W2","title":"Ref","doi":"https://doi.org/10.1200/Ref","publication_year":2011,"authorships":[{"author":{"display_name":"Test"}}]},{"id":"https://openalex.org/W1","title":"Self"},{"id":"https://openalex.org/W3","title":"Duplicate","doi":"10.1200/ref"}]}`)
		case "cites:W1":
			return response(200, `{"results":[{"id":"https://openalex.org/W4","title":"Citing"}]}`)
		case "cites:W2", "cited_by:W2":
			return response(200, `{"results":[]}`)
		default:
			t.Errorf("unexpected URL %v", r.URL)
			return response(500, "")
		}
	})}
	g, err := c.lookup(t.Context(), search.Paper{DOI: "https://doi.org/10.1000/Example"})
	if err != nil || len(g.Warnings) != 0 || len(g.References) != 1 || len(g.Citations) != 1 {
		t.Fatalf("%+v %v", g, err)
	}
	p := g.References[0]
	if g.Center.Title != "Center" || g.Center.Year != "2020" || p.Title != "Ref" || p.Year != "2011" || p.DOI != "10.1200/Ref" || strings.Join(p.Authors, ",") != "Test" || g.Citations[0].Title != "Citing" {
		t.Fatalf("wrong sides or metadata %+v", g)
	}
	next, err := c.lookup(t.Context(), p)
	if err != nil || next.Citations == nil || next.References == nil || len(next.Warnings) > 0 {
		t.Fatalf("drill down: %+v %v", next, err)
	}
}

func TestFallbackForOneDirection(t *testing.T) {
	c := client{fixture(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "api.semanticscholar.org":
			switch r.URL.Path {
			case "/graph/v1/paper/ARXIV:1706.03762/citations":
				return response(200, `{"data":[{"citingPaper":{"paperId":"0123456789abcdef0123456789abcdef01234567","title":"Citing","year":2018}}]}`)
			case "/graph/v1/paper/ARXIV:1706.03762/references":
				return response(429, "")
			}
		case "api.openalex.org":
			if r.URL.Path == "/works/https://doi.org/10.48550/arXiv.1706.03762" {
				return response(200, `{"id":"https://openalex.org/W1"}`)
			}
			if r.URL.Query().Get("filter") == "cited_by:W1" {
				return response(200, `{"results":[{"id":"https://openalex.org/W2","title":"Ref"}]}`)
			}
		}
		t.Errorf("unexpected request %s", r.URL)
		return response(500, "")
	})}
	g, err := c.lookup(t.Context(), search.Paper{URL: "https://arxiv.org/pdf/1706.03762v2.pdf"})
	if err != nil || len(g.Warnings) != 1 || len(g.References) != 1 || len(g.Citations) != 1 || g.Citations[0].Source != "Semantic Scholar" || g.References[0].Source != "OpenAlex" {
		t.Fatalf("%+v %v", g, err)
	}
	if got := identify(g.Citations[0]).semanticID(); got != "0123456789abcdef0123456789abcdef01234567" {
		t.Fatalf("wrong scholar ID %s", got)
	}
}

func TestLimitsAndFailClosed(t *testing.T) {
	var nodes []search.Paper
	for i := range 20 {
		nodes = append(nodes, search.Paper{Title: "Example", URL: fmt.Sprintf("https://openalex.org/W%d", i)})
	}
	if len(deduplicate(ids{}, nodes)) != 10 {
		t.Error("result limit not enforced")
	}
	for _, p := range []search.Paper{{Title: "Ambiguous"}, {URL: "https://evil.example/abs/1234.56789"}, {DOI: "10.1000/../secrets"}, {DOI: "10.1000/bad?token=123"}} {
		c := client{fixture(func(*http.Request) (*http.Response, error) {
			t.Error("bad identifier reached provider")
			return response(500, "")
		})}
		if _, err := c.lookup(t.Context(), p); err == nil {
			t.Errorf("accepted invalid identifier %+v", p)
		}
	}
	for _, text := range []string{"{}", "{", strings.Repeat(" ", maxBytes+1) + `{"results":[]}`} {
		c := client{fixture(func(*http.Request) (*http.Response, error) { return response(200, text) })}
		if _, err := c.lookup(t.Context(), nodes[0]); err == nil {
			t.Error("invalid result reported as success")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	c := client{fixture(func(*http.Request) (*http.Response, error) { return response(500, "") })}
	if _, err := c.lookup(ctx, nodes[0]); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
}
