// Package search provides the same retrieval pipeline to the desktop and MCP hosts.
package search

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Paper struct {
	Title    string   `json:"title"`
	Abstract string   `json:"abstract"`
	Authors  []string `json:"authors"`
	URL      string   `json:"url"`
	DOI      string   `json:"doi"`
	Year     string   `json:"year"`
	Venue    string   `json:"venue"`
	Source   string   `json:"source"`
	BibTeX   string   `json:"bibtex"`
}

type Client struct {
	SciMasterKey string
	SciMasterURL string
	EnableCLI    bool          // Explicitly opt into invoking a local sci executable.
	Timeout      time.Duration // Per source, including retries. Defaults to 30 seconds.
	HTTPClient   *http.Client  // Optional, e.g. for offline tests.
}

type provider func(context.Context, string, int) ([]Paper, error)

func (c *Client) fetch(ctx context.Context, fn provider, query string, limit int) ([]Paper, error) {
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return fn(ctx, query, limit)
}

func validateQuery(query string, limit int) error {
	if query == "" || utf8.RuneCountInString(query) > 2000 || strings.ContainsRune(query, 0) {
		return errors.New("请输入 1 到 2000 个字符的检索词")
	}
	if limit < 1 || limit > 50 {
		return errors.New("检索数量应在 1 到 50 之间")
	}
	return nil
}

// Search prefers SciMaster. Otherwise use Crossref, fill remaining slots with
// arXiv, and only try the CLI if both public sources returned no papers.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Paper, error) {
	query = strings.TrimSpace(query)
	if err := validateQuery(query, limit); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c.sciKey() != "" {
		if papers, _ := c.fetch(ctx, c.sciMCP, query, limit); len(papers) > 0 {
			return unique(papers, limit), ctx.Err()
		}
	}

	cross, crossErr := c.fetch(ctx, c.crossref, query, limit)
	papers := unique(cross, limit)
	var arxivErr error
	if n := limit - len(papers); n > 0 && ctx.Err() == nil {
		var preprints []Paper
		preprints, arxivErr = c.fetch(ctx, c.arxiv, query, n+3)
		papers = unique(append(papers, preprints...), limit)
	}
	if len(papers) == 0 && c.EnableCLI && ctx.Err() == nil {
		if last, _ := c.fetch(ctx, c.sciCLI, query, limit); len(last) > 0 {
			papers = unique(last, limit)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Keep useful partial results. Never label a failed public lookup "0 hits".
	if len(papers) == 0 {
		return papers, errors.Join(crossErr, arxivErr)
	}
	return papers, nil
}

func normalizeTitle(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

func bareDOI(s string) string {
	s = strings.TrimSpace(s)
	for _, prefix := range []string{"https://doi.org/", "http://doi.org/", "https://dx.doi.org/", "http://dx.doi.org/", "doi:"} {
		if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
			return strings.TrimSpace(s[len(prefix):])
		}
	}
	return s
}

type paperID struct{ doi, link, title string }

func identity(p Paper) paperID {
	return paperID{strings.ToLower(bareDOI(p.DOI)), SafeLink(p.URL), normalizeTitle(p.Title)}
}

func (a paperID) matches(b paperID) bool {
	return a.doi != "" && a.doi == b.doi ||
		a.link != "" && a.link == b.link ||
		a.title != "" && a.title == b.title
}

// SamePaper compares nonempty normalized DOIs, URLs and titles across queries.
func SamePaper(a, b Paper) bool {
	return identity(a).matches(identity(b))
}

func unique(items []Paper, limit int) []Paper {
	out := make([]Paper, 0, limit)
	seen := make(map[string]bool)
	for _, p := range items {
		p.Title = strings.TrimSpace(p.Title)
		if p.Title == "" {
			continue
		}
		id := identity(p)
		p.DOI = bareDOI(p.DOI)
		p.URL = id.link
		if p.URL == "" && strings.HasPrefix(id.doi, "10.") {
			p.URL = SafeLink("https://doi.org/" + p.DOI)
		}
		if seen["doi:"+id.doi] || seen["title:"+id.title] || seen["url:"+p.URL] {
			continue
		}
		if id.title != "" {
			seen["title:"+id.title] = true
		}
		if id.doi != "" {
			seen["doi:"+id.doi] = true
		}
		if p.URL != "" {
			seen["url:"+p.URL] = true
		}
		if p.Authors == nil {
			p.Authors = []string{}
		}
		p.BibTeX = bibtex(p)
		out = append(out, p)
		if len(out) == limit {
			break
		}
	}
	return out
}

// SafeLink retains absolute HTTP(S) links without embedded credentials.
// Renderers still need to escape links for their output context.
func SafeLink(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.User != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	return u.String()
}

var nonLatinKey = regexp.MustCompile("[^A-Za-z0-9]")
var texEscape = strings.NewReplacer(
	"\\", "\\textbackslash{}", "{", "\\{", "}", "\\}",
	"%", "\\%", "&", "\\&", "#", "\\#", "$", "\\$", "_", "\\_",
	"~", "\\textasciitilde{}", "^", "\\textasciicircum{}",
)

func bibtex(p Paper) string {
	key := "ref"
	if len(p.Authors) > 0 {
		if words := strings.Fields(p.Authors[0]); len(words) > 0 {
			key = nonLatinKey.ReplaceAllString(words[len(words)-1], "")
		}
	}
	if key == "" {
		key = "ref"
	}
	var out strings.Builder
	fmt.Fprintf(&out, "@article{%s%s,\n", key, nonLatinKey.ReplaceAllString(p.Year, ""))
	field := func(name, text string) {
		if text != "" {
			fmt.Fprintf(&out, "  %s = {%s},\n", name, texEscape.Replace(text))
		}
	}
	field("title", p.Title)
	field("author", strings.Join(p.Authors, " and "))
	field("year", p.Year)
	field("journal", p.Venue)
	field("doi", p.DOI)
	if p.Source == "arXiv" {
		_, id, _ := strings.Cut(p.URL, "/abs/")
		field("eprint", id)
	}
	return out.String() + "}"
}
