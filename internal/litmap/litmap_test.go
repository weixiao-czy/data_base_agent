package litmap

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

func TestBudgetAndCoverage(t *testing.T) {
	for _, budget := range []int{1, 3, 7, 11, 18, 20} {
		calls := 0
		b := Builder{MaxQueries: budget, interval: time.Nanosecond, Search: func(_ context.Context, query string, limit int) ([]search.Paper, error) {
			calls++
			if calls == 1 && (query != "深度学习 医学影像诊断" || limit != 12) {
				t.Fatalf("seed %q / %d", query, limit)
			}
			if calls > 1 && limit != 3 {
				t.Fatal(limit)
			}
			return []search.Paper{{Title: query, Abstract: strings.Repeat("文", 420), Authors: []string{"a", "b", "c", "d", "e", "f", "g"}}}, nil
		}}
		m, err := b.Build(t.Context(), "我想研究深度学习在医学影像诊断中的应用")
		if err != nil {
			t.Fatal(err)
		}
		want := min(budget, 19)
		if calls != want || m.Meta.QueriesUsed != want || m.Stats.TotalPapers != want || m.Stats.TotalTopics != want-1 || len(m.Root.Children) != min(7, want) {
			t.Fatalf("budget %d: %+v, %+v", budget, m.Stats, m.Meta)
		}
		p := m.Root.Children[0].Papers[0]
		if len([]rune(p.Abstract)) != 401 || len(p.Authors) != 6 {
			t.Fatal("invalid brief")
		}
	}
}

func TestGlobalDedupAndPartialFailure(t *testing.T) {
	calls := 0
	b := Builder{MaxQueries: 5, interval: time.Nanosecond, Search: func(context.Context, string, int) ([]search.Paper, error) {
		calls++
		switch calls {
		case 1:
			return []search.Paper{{DOI: "10.123/XYZ", Title: "one"}, {URL: "https://example.org/", Title: "two"}, {Title: "Three papers"}}, nil
		case 2:
			return []search.Paper{{DOI: "10.123/xyz"}, {URL: "https://example.org/"}, {Title: "three Papers"}}, nil
		case 3:
			return nil, errors.New("provider down")
		case 4:
			return nil, nil
		default:
			return []search.Paper{{Title: "four"}}, nil
		}
	}}
	m, err := b.Build(t.Context(), "artificial intelligence")
	if err != nil {
		t.Fatal(err)
	}
	if m.Meta.DuplicatesRemoved != 3 || len(m.Meta.Errors) != 1 || m.Stats.TotalPapers != 4 {
		t.Fatalf("%+v %+v", m.Meta, m.Stats)
	}
	for i, expected := range []string{"其他分支", "检索失败", "暂时没有"} {
		note := m.Root.Children[i+1].Children[0].Note
		if !strings.Contains(note, expected) {
			t.Fatalf("unexpected note: %s", note)
		}
	}
}

func TestLLMFallbackAndTerms(t *testing.T) {
	b := Builder{TopicsPerAspect: 2, Chat: func(_ context.Context, _, prompt string) (string, error) {
		if prompt == "文献检索" {
			return "literature retrieval", nil
		}
		return "prefix " + `{"survey":[{"query":"literature overview","label":"综述"}],"data":["retrieval benchmark"]}` + " suffix", nil
	}}
	topic := b.resolve(t.Context(), "文献检索")
	plans, llm := b.expand(t.Context(), topic, nil)
	if topic != "literature retrieval" || !llm || plans[0][0].Query != "literature overview" || plans[3][0].Label != "retrieval benchmark" || plans[1][0].Query != "literature retrieval method" {
		t.Fatal(plans)
	}
	b.Chat = func(context.Context, string, string) (string, error) { return "invalid", nil }
	plans, llm = b.expand(t.Context(), topic, []Brief{{Title: "RAG systems with BERT"}, {Title: "RAG queries"}, {Title: "transformer transformer"}})
	if llm || plans[0][0].Query != "RAG survey" || plans[0][1].Query != "literature retrieval systematic review" {
		t.Fatal(plans)
	}
}

func TestCancellationAndFailure(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	b := Builder{MaxQueries: 2, interval: time.Nanosecond, Search: func(context.Context, string, int) ([]search.Paper, error) {
		calls++
		cancel()
		return nil, errors.New("offline")
	}}
	if _, err := b.Build(ctx, "example"); !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatalf("%v, calls %d", err, calls)
	}
	if _, err := b.Build(t.Context(), "example"); err == nil {
		t.Fatal("all lookups failed")
	}
}

func TestSafeRoundTrip(t *testing.T) {
	raw := `{"topic":"__DATA__</script>","root":{"label":"topic","papers":[{"title":"<img>","url":"javascript:alert(0)"},{"title":"Journal | Review","year":2026,"url":"https://example.com/review"}]},"stats":{"total_papers":99}}`
	m, err := Parse([]byte("<script>alert(1)</script><script>\nconst DATA = " + raw + ";</script>"))
	if err != nil {
		t.Fatal(err)
	}
	if m.Stats.TotalPapers != 2 || m.Root.Papers[0].URL != "" || m.Root.Papers[1].Year != "2026" {
		t.Fatal("unsafe import")
	}
	page := m.HTML()
	if strings.Contains(page, "<img>") || strings.Contains(page, "alert(") || strings.Count(page, "</script>") != 1 {
		t.Fatal("unsafe HTML")
	}
	md := m.Markdown()
	if !strings.Contains(md, `[Journal \| Review](https://example.com/review)`) || strings.Contains(md, "<img>") {
		t.Fatal(md)
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, content := range [][]byte{[]byte(page), data} {
		got, err := Parse(content)
		if err != nil || got.Topic != m.Topic || got.Stats != m.Stats {
			t.Fatalf("round trip: %v %v", got, err)
		}
	}
	for _, bad := range []string{`<script>alert(1)</script>`, `{}`, `{"topic":"bad","root":{"label":"x","children":[{"label":"y","children":[{"label":"z","children":[{}]}]}]}}`} {
		if _, err := Parse([]byte(bad)); err == nil {
			t.Fatal("bad input accepted")
		}
	}
}
