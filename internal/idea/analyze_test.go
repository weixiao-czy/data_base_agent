package idea

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

func TestOnlyApprovedQueriesGoOut(t *testing.T) {
	input := Input{
		Idea:    "library scheduling with privatePrototype",
		Queries: []string{" scheduling ", "SCHEDULING", "library"},
	}
	var sent []string
	result, err := Analyze(t.Context(), input, func(_ context.Context, q string, limit int) (search.Discovery, error) {
		sent = append(sent, q)
		if limit != 15 {
			t.Fatalf("unexpected request limit %d", limit)
		}
		p := search.Paper{Title: "Library scheduling", DOI: "10.1234/abc"}
		if q == "library" {
			p.DOI = "10.1234/ABC"
			p.Title = "Scheduling and queues"
			p.Abstract = "We study scheduling methods in a library."
		}
		return search.Discovery{Papers: []search.Paper{p}}, nil
	})
	if err != nil || !slices.Equal(sent, []string{"scheduling", "library"}) {
		t.Fatalf("requests %v, err %v", sent, err)
	}
	if len(result.Queries) != 2 || result.Total != 1 || len(result.Matches) != 1 {
		t.Fatalf("deduplication failed: %+v", result)
	}
	m := result.Matches[0]
	if !slices.Equal(m.Queries, sent) || !slices.Equal(m.Overlap, sent) ||
		!slices.Equal(m.Unverified, []string{"privateprototype"}) || m.Evidence != m.Paper.Abstract || m.Field != "摘要" {
		t.Fatalf("lost provenance or evidence: %+v", m)
	}
}

func TestValidateBeforeFirstRequest(t *testing.T) {
	for _, input := range []Input{
		{" ", []string{"graph"}},
		{strings.Repeat("图", 2001), []string{"graph"}},
		{"idea", nil},
		{"idea", []string{"graph", " "}},
		{"idea", []string{"query", "ab\x00c"}},
		{"idea", []string{"graph", strings.Repeat("甲", 201)}},
		{"idea", []string{"graph", "model", "network", "search"}},
	} {
		if _, err := Analyze(t.Context(), input, func(context.Context, string, int) (search.Discovery, error) {
			t.Fatal("search started before validating the entire list")
			return search.Discovery{}, nil
		}); err == nil {
			t.Fatalf("invalid input accepted: %v", input)
		}
	}
}

func TestFailuresDoNotImplyNovelty(t *testing.T) {
	find := func(_ context.Context, q string, _ int) (search.Discovery, error) {
		if q == "error" {
			return search.Discovery{}, errors.New("provider diagnostics")
		}
		return search.Discovery{Sources: []search.SourceStatus{{Name: "source", Warning: "limit"}}}, nil
	}
	r, err := Analyze(t.Context(), Input{"idea", []string{"error", "empty"}}, find)
	if err != nil || r.Queries[0].Warning == "" || r.Queries[1].Warning == "" || r.Matches == nil ||
		len(r.Matches) != 0 || r.Warning == "" || len(r.Suggestions) == 0 {
		t.Fatalf("missing coverage warnings: %+v, %v", r, err)
	}
	if _, err := Analyze(t.Context(), Input{"idea", []string{"error"}}, find); err == nil ||
		strings.Contains(err.Error(), "diagnostics") {
		t.Fatalf("unhandled lookup failure %v", err)
	}
}

func TestCancelStopsFurtherLookups(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	n := 0
	_, err := Analyze(ctx, Input{"topic", []string{"first", "second"}}, func(context.Context, string, int) (search.Discovery, error) {
		n++
		cancel()
		return search.Discovery{}, nil
	})
	if n != 1 || !errors.Is(err, context.Canceled) {
		t.Fatalf("calls %d, error %v", n, err)
	}
}

func TestDimensionsAndLocalIdeaAffectRanking(t *testing.T) {
	abstract := strings.Repeat("调度研究。", 100) + "研究使用 AI 技术优化图书馆座位预约。"
	papers := []Match{
		{Paper: search.Paper{Title: "A train station"}},
		{Paper: search.Paper{Title: "AI in education"}},
		{Paper: search.Paper{Title: "AI 与图书馆"}},
		{Paper: search.Paper{Title: "资源管理", Abstract: abstract}},
	}
	r := rank(papers, []string{"AI", "图书馆"}, "我想研究 AI 在图书馆的座位预约")
	if len(r) != 3 || r[0].Paper.Title != "资源管理" || r[1].Paper.Title != "AI 与图书馆" {
		t.Fatalf("bad ranking: %+v", r)
	}
	if r[0].Field != "摘要" || !strings.Contains(abstract, r[0].Evidence) || !strings.Contains(r[0].Evidence, "座位预约") ||
		r[1].Field != "标题" || r[1].Evidence != r[1].Paper.Title {
		t.Fatal("expected an exact passage from the matching field")
	}
	if !slices.Contains(r[1].Unverified, "座位预约") || len(suggest(r)) < 2 {
		t.Fatalf("expected unverified terms and next steps, got %+v", r)
	}
}
