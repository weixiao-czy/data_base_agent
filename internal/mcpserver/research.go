package mcpserver

import (
	"context"
	"errors"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/weixiao-czy/data_base_agent/internal/citations"
	"github.com/weixiao-czy/data_base_agent/internal/planning"
	"github.com/weixiao-czy/data_base_agent/internal/reading"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

type citationRequest struct {
	Identifier string `json:"identifier" jsonschema:"One DOI, arXiv ID, OpenAlex ID, or supported paper URL"`
}
type article struct {
	Title    string `json:"title"`
	Abstract string `json:"abstract,omitempty"`
}
type readingRequest struct {
	Perspective string    `json:"perspective,omitempty" jsonschema:"beginner for examples, researcher for replication (default), reviewer for peer review"`
	Papers      []article `json:"papers" jsonschema:"One to six title and abstract pairs"`
	Question    string    `json:"question,omitempty" jsonschema:"Optional comparison question, up to 1000 characters"`
	UseAI       bool      `json:"use_ai,omitempty" jsonschema:"Explicit permission to send the titles, abstracts and question to the configured model. Default false."`
}

func toPapers(articles []article) []search.Paper {
	papers := make([]search.Paper, len(articles))
	for i, p := range articles {
		papers[i] = search.Paper{Title: p.Title, Abstract: p.Abstract}
	}
	return papers
}

func registerResearch(s *mcp.Server, llm *planning.Client, slots chan struct{}) {
	mcp.AddTool(s, tool("citation_network", "Fetch up to 10 citing and 10 referenced works for one paper via public indexes. Inspect warnings for partial coverage.", true),
		func(ctx context.Context, _ *mcp.CallToolRequest, in citationRequest) (*mcp.CallToolResult, citations.Graph, error) {
			id := strings.TrimSpace(in.Identifier)
			if id == "" || len(id) > 512 {
				return nil, citations.Graph{}, errors.New("supply one identifier up to 512 bytes")
			}
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			case <-ctx.Done():
				return nil, citations.Graph{}, ctx.Err()
			}
			paper := search.Paper{Title: id, URL: id, Authors: []string{}}
			if !strings.Contains(id, "://") {
				paper.DOI = id
			}
			g, err := citations.Lookup(ctx, paper)
			return nil, g, err
		})
	mcp.AddTool(s, tool("compare_papers", "Compare abstracts supplied by the caller. Returns local excerpts unless both --model and use_ai are enabled. Check mode, warning and supporting quotes. No full texts or desktop files are read.", llm.APIKey != ""),
		func(ctx context.Context, _ *mcp.CallToolRequest, in readingRequest) (*mcp.CallToolResult, reading.Report, error) {
			if len(in.Papers) > 6 {
				return nil, reading.Report{}, errors.New("at most six papers")
			}
			report, err := reading.AnalyzeAs(ctx, toPapers(in.Papers), in.Question, in.UseAI, llm, in.Perspective)
			return nil, report, err
		})
}
