package search

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const alexFixture = `{"results":[
  {"id":"https://openalex.org/W123","doi":"https://doi.org/10.123/a","title":"A & B",
   "authorships":[{"author":{"display_name":"A Yu"}}],"publication_year":2023,
   "primary_location":{"source":{"display_name":"Demo"}},
   "abstract_inverted_index":{"again":[0,2],"and":[1]}},
  {"title":"A fourth example","id":"https://openalex.org/W456"}
]}`

const pmcFixture = `{"resultList":{"result":[
  {"source":"MED","id":"123","doi":"10.111/demo","title":"Neural networks",
   "authorList":{"author":[{"fullName":"Author A"},{"fullName":"Author B"}]},
   "journalInfo":{"journal":{"title":"Example Journal"}},"pubYear":"2024",
   "abstractText":"<b>Neural</b> example."}
]}}`

func TestDiscoverQueriesAllSourcesAndRanksTitles(t *testing.T) {
	const term = "Neural networks"
	var calls atomic.Int32
	ready := make(chan struct{})
	client := Client{Timeout: time.Second, HTTPClient: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if calls.Add(1) == 4 {
			close(ready)
		}
		select {
		case <-ready:
		case <-r.Context().Done():
			t.Error("the four providers did not start concurrently")
			return nil, r.Context().Err()
		}
		if r.Header.Get("Authorization") != "" || r.URL.Query().Has("api_key") {
			t.Error("unexpected credentials")
		}
		q := r.URL.Query()
		switch r.URL.Host {
		case "api.crossref.org":
			return reply(200, crossrefFixture)
		case "export.arxiv.org":
			return reply(200, atomFixture)
		case "api.openalex.org":
			if q.Get("search") != term || q.Get("per_page") != "5" {
				t.Error("bad OpenAlex query")
			}
			return reply(200, alexFixture)
		case "www.ebi.ac.uk":
			if q.Get("query") != term || q.Get("pageSize") != "5" || q.Get("resultType") != "core" {
				t.Error("bad Europe PMC query")
			}
			return reply(200, pmcFixture)
		}
		return reply(500, "")
	})}}
	d, err := client.Discover(t.Context(), term, 5)
	if err != nil || len(d.Papers) != 1 || len(d.Sources) != 4 {
		t.Fatalf("unexpected response %+v %v", d, err)
	}
	p := d.Papers[0]
	if p.Source != "Europe PMC" || p.Abstract != "Neural example." || p.URL != "https://europepmc.org/article/MED/123" || p.DOI != "10.111/demo" || p.Year != "2024" || p.Venue != "Example Journal" || !strings.Contains(p.BibTeX, "Author A and Author B") {
		t.Fatalf("bad metadata %+v", p)
	}
	for i, s := range d.Sources {
		if s.Warning != "" || s.Count != []int{1, 3, 2, 1}[i] {
			t.Errorf("bad status %+v", s)
		}
	}
}

func TestDiscoveryPartialResults(t *testing.T) {
	client := Client{Timeout: 50 * time.Millisecond, HTTPClient: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "api.crossref.org":
			return reply(200, `{"message":{"items":[{"title":["A & B"],"DOI":"10.123/A"}]}}`)
		case "api.openalex.org":
			return reply(200, alexFixture)
		case "www.ebi.ac.uk":
			return reply(200, "{}")
		default:
			return reply(429, "")
		}
	})}}
	d, err := client.Discover(t.Context(), "a b", 2)
	if err != nil || len(d.Papers) != 2 || !strings.Contains(d.Sources[1].Warning, "超时") || d.Sources[3].Warning == "" {
		t.Fatalf("bad fallback %+v %v", d, err)
	}
	p := d.Papers[0]
	if p.Source != "OpenAlex" || p.DOI != "10.123/a" || p.Abstract != "again and again" || p.Year != "2023" || p.Venue != "Demo" || !strings.Contains(p.BibTeX, "A Yu") {
		t.Errorf("bad OpenAlex record %+v", p)
	}
}

func TestDiscoveryErrorsAndEmptyResults(t *testing.T) {
	var calls atomic.Int32
	client := Client{HTTPClient: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls.Add(1)
		return nil, errors.New(r.URL.String())
	})}}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := client.Discover(ctx, "test", 2); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	if _, err := client.Discover(t.Context(), " ", 1); err == nil {
		t.Error("invalid query")
	}
	if _, err := client.Discover(t.Context(), "term", 51); err == nil || calls.Load() != 0 {
		t.Error("unexpected request")
	}
	d, err := client.Discover(t.Context(), "private", 2)
	if err == nil || strings.Contains(err.Error(), "private") || len(d.Sources) != 4 {
		t.Errorf("unsafe or missing error %v", err)
	}
	client.HTTPClient.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "export.arxiv.org" {
			return reply(200, "<feed/>")
		}
		return reply(200, `{"message":{"items":[]},"results":[],"resultList":{"result":[]}}`)
	})
	d, err = client.Discover(t.Context(), "absent", 2)
	if err != nil || d.Papers == nil || len(d.Papers) != 0 {
		t.Errorf("bad empty response %+v %v", d, err)
	}
}

func TestDiscoveryMatching(t *testing.T) {
	for _, index := range []map[string][]int{{"x": {-1}}, {"x": {0, 0}}, {"x": {10000000}}, {"x": {1}}} {
		if alexAbstract(index) != "" {
			t.Error("bad offsets accepted")
		}
	}
	if !SamePaper(Paper{DOI: "DOI: 10.100/A"}, Paper{DOI: "https://doi.org/10.100/a"}) || !SamePaper(Paper{Title: "A – B"}, Paper{Title: "a b"}) || SamePaper(Paper{}, Paper{}) {
		t.Error("identity mismatch")
	}
	p := rank("文献检索", []batch{{papers: []Paper{{Title: "other"}, {Title: "支持中文文献检索的方法"}}}, {papers: []Paper{{Title: "文献检索效率优化"}}}}, 2)
	if len(p) != 2 || p[0].Title != "文献检索效率优化" || p[1].Title == "other" {
		t.Errorf("ranking %+v", p)
	}
	linked := rank("title", []batch{{papers: []Paper{
		{Title: "First title", DOI: "10.1/example"},
		{Title: "New title", DOI: "10.1/example", Abstract: "Abstract"},
		{Title: "First title"},
		{Title: "New title"},
	}}}, 3)
	if len(linked) != 1 || linked[0].Abstract == "" {
		t.Errorf("duplicate variants: %+v", linked)
	}
}

func TestDiscoveryLive(t *testing.T) {
	if os.Getenv("DISCOVERY_LIVE") != "1" {
		t.Skip("set DISCOVERY_LIVE=1 to query public indexes")
	}
	client := Client{Timeout: 25 * time.Second}
	d, err := client.Discover(t.Context(), "graph neural networks", 10)
	for _, s := range d.Sources {
		t.Logf("%s: %d %s", s.Name, s.Count, s.Warning)
		if (s.Name == "OpenAlex" || s.Name == "Europe PMC") && s.Count == 0 {
			t.Errorf("%s returned no results", s.Name)
		}
	}
	if err != nil || len(d.Papers) == 0 {
		t.Fatalf("discovery failed: %v", err)
	}
}

func TestRelevanceRequiresSubjectAndComparison(t *testing.T) {
	papers := []Paper{
		{Title: "马克思早期著作中的异化理论与现代数字劳动的关系适用性分析"},
		{Title: "高中数学课堂运用导学案调查分析"},
		{Title: "Multi-head Attention for Single Image Super-Resolution"},
		{Title: "Figure 1: Single-head vs multi-head attention"},
		{Title: "A theory of attention", Abstract: "We compare single-head and multi-headed attention."},
		{Title: "多头注意力与单头注意力对比"},
	}
	input := []batch{{papers: papers}}
	for _, query := range []string{"multi-head attention single-head", "多头注意力机制 与单头注意力对比"} {
		got := rank(query, input, 10)
		if len(got) != 2 || got[0].Title != papers[5].Title {
			t.Fatalf("%s: %+v", query, got)
		}
	}
	if len(rank("机制原理与理论分析 多头注意力的数学推导 参数作用", []batch{{papers: papers[:2]}}, 10)) != 0 {
		t.Fatal("irrelevant filler")
	}
	if len(rank("催化剂失活 理论分析", []batch{{papers: papers[:2]}}, 10)) != 0 {
		t.Fatal("generic terms")
	}
}

func TestRejectNoOverlapWithoutPadding(t *testing.T) {
	in := []batch{{papers: []Paper{{Title: "An economic analysis"}, {Title: "Rare event simulation", Abstract: "We study episodic memory."}}}}
	got := rank("episodic memory", in, 10)
	if len(got) != 1 || got[0].Title != "Rare event simulation" {
		t.Fatal(got)
	}
	if len(rank("coastal erosion", in, 10)) != 0 {
		t.Fatal("unrelated result was used as padding")
	}
}
