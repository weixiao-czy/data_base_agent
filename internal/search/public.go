package search

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const maxResponse = 8 << 20

// Avoid including full request URLs (which contain research queries) in errors.
func (c *Client) get(ctx context.Context, source, endpoint string, params url.Values) ([]byte, error) {
	client := c.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+params.Encode(), nil)
		if err != nil {
			return nil, fmt.Errorf("%s 请求无效", source)
		}
		req.Header.Set("User-Agent", "LiteratureSearchAgent/2.0 (+https://github.com/weixiao-czy/data_base_agent)")
		resp, err := client.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("%s 网络请求失败", source)
		}
		status := resp.StatusCode
		if status == http.StatusOK {
			defer resp.Body.Close()
			data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
			if err != nil || len(data) > maxResponse {
				return nil, fmt.Errorf("%s 响应过大或不完整", source)
			}
			return data, nil
		}
		resp.Body.Close()
		if attempt >= 3 || (status != 429 && status != 502 && status != 503 && status != 504) {
			return nil, fmt.Errorf("%s HTTP %d", source, status)
		}
		delay := 2 * time.Second << attempt
		if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && seconds > int(delay.Seconds()) {
			if seconds > 60 {
				return nil, fmt.Errorf("%s 请求过于频繁，请稍后重试", source)
			}
			delay = time.Duration(seconds) * time.Second
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(delay):
		}
	}
}

var markup = regexp.MustCompile(`<[^>]+>`)

func clean(s string) string {
	return strings.Join(strings.Fields(markup.ReplaceAllString(html.UnescapeString(s), " ")), " ")
}

type crossrefItem struct {
	DOI, URL, Abstract, Type string
	Title                    []string
	Author                   []struct{ Given, Family, Name string }
	Container                []string `json:"container-title"`
	Issued                   struct {
		Parts [][]int `json:"date-parts"`
	}
}

func (c *Client) crossref(ctx context.Context, query string, limit int) ([]Paper, error) {
	data, err := c.get(ctx, "Crossref", "https://api.crossref.org/works", url.Values{
		"query.bibliographic": {query},
		"rows":                {strconv.Itoa(min(limit, 20))},
		"select":              {"DOI,title,author,issued,container-title,abstract,URL,type"},
	})
	if err != nil {
		return nil, err
	}
	var response struct {
		Message struct{ Items []crossrefItem }
	}
	if json.Unmarshal(data, &response) != nil || response.Message.Items == nil {
		return nil, errors.New("Crossref 响应格式无效")
	}
	var papers []Paper
	for _, item := range response.Message.Items {
		if len(item.Title) == 0 {
			continue
		}
		p := Paper{Title: clean(item.Title[0]), Abstract: clean(item.Abstract), DOI: item.DOI, URL: item.URL, Venue: item.Type, Source: "Crossref"}
		if len(item.Container) > 0 {
			p.Venue = clean(item.Container[0])
		}
		if dates := item.Issued.Parts; len(dates) > 0 && len(dates[0]) > 0 && dates[0][0] > 0 {
			p.Year = strconv.Itoa(dates[0][0])
		}
		for _, author := range item.Author {
			name := strings.TrimSpace(author.Given + " " + author.Family)
			if name == "" {
				name = strings.TrimSpace(author.Name)
			}
			if name != "" {
				p.Authors = append(p.Authors, name)
			}
		}
		papers = append(papers, p)
	}
	return papers, nil
}

type atomFeed struct {
	XMLName xml.Name `xml:"feed"`
	Entries []struct {
		Title     string   `xml:"title"`
		ID        string   `xml:"id"`
		Summary   string   `xml:"summary"`
		Authors   []string `xml:"author>name"`
		Published string   `xml:"published"`
	} `xml:"entry"`
}

func (c *Client) arxiv(ctx context.Context, query string, limit int) ([]Paper, error) {
	data, err := c.get(ctx, "arXiv", "https://export.arxiv.org/api/query", url.Values{
		"search_query": {"all:" + query},
		"start":        {"0"},
		"max_results":  {strconv.Itoa(min(limit, 20))},
	})
	if err != nil {
		return nil, err
	}
	var feed atomFeed
	if xml.Unmarshal(data, &feed) != nil {
		return nil, errors.New("arXiv 响应格式无效")
	}
	var papers []Paper
	for _, entry := range feed.Entries {
		if strings.Contains(entry.ID, "arxiv.org/api/errors") {
			return nil, errors.New("arXiv 未能执行检索，请检查检索词")
		}
		p := Paper{Title: clean(entry.Title), Abstract: clean(entry.Summary), Authors: entry.Authors, URL: entry.ID, Venue: "arXiv preprint", Source: "arXiv"}
		if len(entry.Published) >= 4 {
			p.Year = entry.Published[:4]
		}
		papers = append(papers, p)
	}
	return papers, nil
}
