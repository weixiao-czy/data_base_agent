package mcpserver

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/weixiao-czy/data_base_agent/internal/idea"
	"github.com/weixiao-czy/data_base_agent/internal/planning"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

func TestProtocol(t *testing.T) {
	ctx := t.Context()
	find := func(_ context.Context, q string, n int) ([]search.Paper, error) {
		return []search.Paper{{Title: q, Authors: []string{}, Source: "test"}}, nil
	}
	a, b := mcp.NewInMemoryTransports()
	discover := func(ctx context.Context, q string, n int) (search.Discovery, error) {
		papers, err := find(ctx, q, n)
		return search.Discovery{Papers: papers, Sources: []search.SourceStatus{{Name: "Test", Count: len(papers)}}}, err
	}
	ss, err := server(&planning.Client{}, find, discover).Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	tools, err := cs.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 10 {
		t.Fatal(tools, err)
	}
	for _, tc := range []struct {
		name string
		args map[string]any
		fail bool
	}{
		{"clarify_topic", map[string]any{"topic": "retrieval"}, false},
		{"plan_search", map[string]any{"topic": "retrieval", "focus": "semantic search"}, false},
		{"search_papers", map[string]any{"query": "retrieval"}, false},
		{"search_papers", map[string]any{"query": "retrieval", "limit": 0}, true},
		{"preview_counter", map[string]any{"queries": []string{"retrieval augmented generation"}}, false},
		{"counter_search", map[string]any{"seed": idea.CounterSeed{Queries: []string{"retrieval augmented generation"}}, "idea": "private research topic", "queries": []string{"retrieval"}}, false},
		{"check_idea", map[string]any{"idea": "private research topic", "queries": []string{"retrieval"}}, false},
		{"check_idea", map[string]any{"idea": "private research topic", "queries": []string{}}, true},
		{"review_idea", map[string]any{"idea": "idea", "papers": []article{{Title: "test", Abstract: "local excerpt"}}}, true},
		{"review_idea", map[string]any{"idea": "idea", "papers": []article{{Title: "test", Abstract: "local excerpt"}}, "use_ai": true}, true},
		{"build_literature_map", map[string]any{"topic": "retrieval", "max_queries": 1}, false},
		{"build_literature_map", map[string]any{"topic": "retrieval", "max_queries": 21}, true},
		{"citation_network", map[string]any{"identifier": "invalid"}, true},
		{"compare_papers", map[string]any{"papers": []any{}}, true},
		{"compare_papers", map[string]any{"papers": []article{{Title: "Test", Abstract: "Local only"}}, "perspective": "reviewer"}, false},
		{"compare_papers", map[string]any{"papers": []article{{Title: "Test", Abstract: "Local only"}}, "perspective": "unknown"}, true},
		{"compare_papers", map[string]any{"papers": []article{{Title: "A", Abstract: "Testing local excerpts"}}}, false},
		{"plan_search", map[string]any{"topic": " "}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
			if err != nil || r.IsError != tc.fail || (!tc.fail && r.StructuredContent == nil) {
				t.Fatalf("%+v, %v", r, err)
			}
		})
	}
}
