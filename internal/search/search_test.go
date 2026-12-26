package search

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// No tests consult real services, host configuration or API credentials.
type transport func(*http.Request) (*http.Response, error)

func (fn transport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func reply(status int, data string) (*http.Response, error) {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(data))}, nil
}

const crossrefFixture = `{"message":{"items":[
  {"DOI":"10.123/A","title":["A &amp; B"],"author":[{"given":"A","family":"Yu"},{"name":"Lab"}],"issued":{"date-parts":[[2023,1]]},"container-title":["Demo"],"abstract":"&lt;i&gt;Example&lt;/i&gt;"},
  {"DOI":"10.123/a","title":["Repeated DOI"]},
  {"title":[]}
]}}`
const atomFixture = `<feed xmlns="http://www.w3.org/2005/Atom">
  <entry><title>a b</title></entry>
  <entry><title>Second</title><id>https://arxiv.org/abs/2301.12345</id><author><name>Test Name</name></author><published>2024-01-01</published><summary>Summary</summary></entry>
  <entry><title>Third</title></entry>
</feed>`

func TestSources(t *testing.T) {
	const term = "a + b & c 中文"
	calls := 0
	c := Client{HTTPClient: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			if r.URL.Host != "api.crossref.org" || r.URL.Query().Get("query.bibliographic") != term {
				t.Errorf("unexpected request %s", r.URL)
			}
			return reply(200, crossrefFixture)
		}
		if r.URL.Host != "export.arxiv.org" || r.URL.Query().Get("search_query") != "all:"+term {
			t.Errorf("unexpected request %s", r.URL)
		}
		return reply(200, atomFixture)
	})}}
	papers, err := c.Search(t.Context(), term, 2)
	if err != nil || len(papers) != 2 {
		t.Fatalf("papers = %+v err = %v", papers, err)
	}
	a, b := papers[0], papers[1]
	if a.Title != "A & B" || a.Venue != "Demo" || a.Abstract != "Example" || a.Year != "2023" || a.URL != "https://doi.org/10.123/A" || strings.Join(a.Authors, ",") != "A Yu,Lab" || !strings.Contains(a.BibTeX, `title = {A \& B}`) {
		t.Errorf("Crossref: %+v", a)
	}
	if b.Title != "Second" || b.Source != "arXiv" || b.Year != "2024" || strings.Join(b.Authors, ",") != "Test Name" || !strings.Contains(b.BibTeX, "eprint = {2301.12345}") {
		t.Errorf("arXiv: %+v", b)
	}
	calls = 0
	if _, err := c.Search(t.Context(), term, 1); err != nil || calls != 1 {
		t.Errorf("unexpected fallback: %d %v", calls, err)
	}
}

func TestFailureVsNoResults(t *testing.T) {
	const empty = `{"message":{"items":[]}}`
	for _, tc := range []struct {
		cross, atom string
		count       int
		wantErr     bool
	}{
		{empty, "<feed/>", 0, false},
		{"{}", "<feed/>", 0, true},
		{"{}", atomFixture, 2, false},
		{crossrefFixture, "bad XML", 1, false},
		{empty, "<html/>", 0, true},
		{empty, `<feed><entry><id>https://arxiv.org/api/errors#bad</id><title>Error</title></entry></feed>`, 0, true},
	} {
		c := Client{HTTPClient: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host == "api.crossref.org" {
				return reply(200, tc.cross)
			}
			return reply(200, tc.atom)
		})}}
		p, err := c.Search(t.Context(), "term", 2)
		if len(p) != tc.count || (err != nil) != tc.wantErr {
			t.Errorf("%+v: %v %v", tc, p, err)
		}
	}
}

func TestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	calls := 0
	c := Client{HTTPClient: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		cancel()
		return reply(429, "")
	})}}
	if _, err := c.Search(ctx, "term", 2); !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatalf("unexpected fallback: %d %v", calls, err)
	}
}

func TestSourceTimeout(t *testing.T) {
	c := Client{Timeout: 20 * time.Millisecond, HTTPClient: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		return reply(503, "")
	})}}
	if _, err := c.Search(t.Context(), "test", 1); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected source timeout, got %v", err)
	}
}

func TestSciMasterEnv(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "dummy")
	c := Client{SciMasterKey: "example", SciMasterURL: "https://example.org"}
	env := strings.Join(c.sciEnv(), "\n")
	if strings.Contains(env, "OPENAI_API_KEY=") || !strings.Contains(env, "SCIMASTER_API_KEY=example") ||
		!strings.Contains(env, "SCIMASTER_BASE_URL=https://example.org") {
		t.Error("unexpected credentials passed to subprocess")
	}
}

func TestValidationAndPrivacy(t *testing.T) {
	calls := 0
	c := Client{HTTPClient: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		return nil, errors.New(r.URL.String())
	})}}
	for _, q := range []string{" \n", "a\x00", strings.Repeat("字", 2001)} {
		if _, err := c.Search(t.Context(), q, 1); err == nil {
			t.Errorf("accepted invalid query")
		}
	}
	for _, n := range []int{-1, 0, 51} {
		if _, err := c.Search(t.Context(), "x", n); err == nil {
			t.Errorf("accepted limit %d", n)
		}
	}
	if calls > 0 {
		t.Fatal("invalid request reached transport")
	}
	if _, err := c.Search(t.Context(), "private", 5); err == nil || strings.Contains(err.Error(), "private") {
		t.Errorf("unexpected error %v", err)
	}
	for _, link := range []string{"javascript:foo", "file:///C:/", "https://user:secret@localhost", "http:///bad"} {
		if SafeLink(link) != "" {
			t.Errorf("accepted invalid link %s", link)
		}
	}
}

func TestSciMasterMCP(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	server := mcp.NewServer(&mcp.Implementation{Name: "fixture", Version: "1"}, nil)
	type input struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	mcp.AddTool(server, &mcp.Tool{Name: "search_papers"}, func(ctx context.Context, r *mcp.CallToolRequest, in input) (*mcp.CallToolResult, any, error) {
		if in.Query != "Example" || in.Limit != 2 {
			t.Errorf("unexpected input %+v", in)
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: `{"results":[{"paper_title":"Article","author":"One, Two","published_year":2025,"journal":"Journal"}]}`}}}, nil, nil
	})
	a, b := mcp.NewInMemoryTransports()
	session, err := server.Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	papers, err := requestPapers(ctx, b, "Example", 2)
	if err != nil || len(papers) != 1 {
		t.Fatalf("%+v %v", papers, err)
	}
	if got := papers[0]; got.Title != "Article" || strings.Join(got.Authors, "+") != "One+Two" || got.Year != "2025" || got.Venue != "Journal" {
		t.Errorf("unexpected %+v", got)
	}
}
