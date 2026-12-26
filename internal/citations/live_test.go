package citations

import (
	"os"
	"testing"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

// Set CITATIONS_LIVE=1 to exercise public unauthenticated endpoints only.
func TestLiveGraph(t *testing.T) {
	if os.Getenv("CITATIONS_LIVE") != "1" {
		t.Skip("opt-in public API test")
	}
	cases := []search.Paper{
		{Title: "Deep learning", DOI: "10.1038/nature14539"},
		{Title: "Attention Is All You Need", URL: "https://arxiv.org/abs/1706.03762"},
	}
	for _, p := range cases {
		t.Run(p.Title, func(t *testing.T) {
			g, err := Lookup(t.Context(), p)
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("%s: %d references, %d citations, warnings %v", g.Center.Title, len(g.References), len(g.Citations), g.Warnings)
			for side, nodes := range map[string][]search.Paper{"references": g.References, "citations": g.Citations} {
				if len(nodes) == 0 || len(nodes) > maxPapers {
					t.Errorf("%s: unexpected count %d", side, len(nodes))
					continue
				}
				t.Logf("%s: %s, %s, %s", side, nodes[0].Title, nodes[0].Source, nodes[0].URL)
			}
		})
	}
}
