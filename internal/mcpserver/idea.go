package mcpserver

import (
	"context"
	"errors"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/weixiao-czy/data_base_agent/internal/idea"
	"github.com/weixiao-czy/data_base_agent/internal/planning"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

type reviewRequest struct {
	Depth  string    `json:"depth,omitempty" jsonschema:"quick (default) or deep for an extra simulated peer review model call"`
	Idea   string    `json:"idea" jsonschema:"Research idea to share with the model (1–2000 characters)"`
	Papers []article `json:"papers" jsonschema:"1–5 selected title and abstract pairs from check_idea or supplied by the user"`
	UseAI  bool      `json:"use_ai,omitempty" jsonschema:"Set only with explicit consent to send this idea and these abstracts to the configured model"`
}

type counterPreview struct {
	Queries []string `json:"queries"`
}

func registerIdea(s *mcp.Server, llm *planning.Client, discover discovery) {
	mcp.AddTool(s, tool("preview_counter", "Suggest alternative queries offline from initial queries and up to ten public papers. Ask the user to approve phrases before running counter_search.", false),
		func(_ context.Context, _ *mcp.CallToolRequest, seed idea.CounterSeed) (*mcp.CallToolResult, counterPreview, error) {
			queries, err := idea.PreviewCounter(seed)
			return nil, counterPreview{Queries: queries}, err
		})
	mcp.AddTool(s, tool("counter_search", "Look for counterexamples to a research idea. Supply the first-round seed and 1-3 approved new queries. Only the new queries go to public indexes. Excludes papers provided in seed.", true),
		func(ctx context.Context, _ *mcp.CallToolRequest, in idea.CounterInput) (*mcp.CallToolResult, idea.Report, error) {
			ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
			defer cancel()
			result, err := idea.CounterSearch(ctx, in, discover)
			return nil, result, err
		})
	mcp.AddTool(s, tool("check_idea", "Check possible research overlap. Provide idea (1–2000 characters) for local matching and queries (1–3 explicitly approved public search phrases, up to 200 characters each). Only queries go to indexes. Missing terms do not establish novelty.", true),
		func(ctx context.Context, _ *mcp.CallToolRequest, in idea.Input) (*mcp.CallToolResult, idea.Report, error) {
			ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
			defer cancel()
			result, err := idea.Analyze(ctx, in, discover)
			return nil, result, err
		})
	mcp.AddTool(s, tool("review_idea", "Optional model review of an idea against selected abstracts. Requires --model AND use_ai=true after user approval. Check quotes and verify hypotheses against the full papers.", llm.APIKey != ""),
		func(ctx context.Context, _ *mcp.CallToolRequest, in reviewRequest) (*mcp.CallToolResult, idea.ReviewReport, error) {
			if !in.UseAI || llm.APIKey == "" {
				return nil, idea.ReviewReport{}, errors.New("review_idea requires --model and explicit use_ai=true")
			}
			if len(in.Papers) > 5 {
				return nil, idea.ReviewReport{}, errors.New("at most five papers")
			}
			input := idea.ReviewInput{Idea: in.Idea}
			for _, p := range in.Papers {
				input.Papers = append(input.Papers, search.Paper{Title: p.Title, Abstract: p.Abstract})
			}
			result, err := idea.ReviewAtDepth(ctx, input, llm, in.Depth)
			return nil, result, err
		})
}
