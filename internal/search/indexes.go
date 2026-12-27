package search

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// The core result type includes abstracts as well as citation metadata.
func (c *Client) europePMC(ctx context.Context, query string, limit int) ([]Paper, error) {
	const endpoint = "https://www.ebi.ac.uk/europepmc/webservices/rest/search"
	data, err := c.get(ctx, "Europe PMC", endpoint, url.Values{
		"query": {query}, "format": {"json"}, "resultType": {"core"}, "pageSize": {strconv.Itoa(limit)},
	})
	if err != nil {
		return nil, err
	}
	var response struct {
		ResultList struct {
			Result []struct {
				Title, AbstractText, DOI, Source, ID, PubYear, AuthorString string
				AuthorList                                                  struct{ Author []struct{ FullName string } }
				JournalInfo                                                 struct{ Journal struct{ Title string } }
			}
		}
	}
	if json.Unmarshal(data, &response) != nil || response.ResultList.Result == nil {
		return nil, errors.New("Europe PMC 响应格式无效")
	}
	var papers []Paper
	for _, r := range response.ResultList.Result {
		p := Paper{
			Title: clean(r.Title), Abstract: clean(r.AbstractText), DOI: r.DOI,
			Year: r.PubYear, Venue: clean(r.JournalInfo.Journal.Title), Source: "Europe PMC",
		}
		if r.Source != "" && r.ID != "" {
			p.URL = "https://europepmc.org/article/" + url.PathEscape(r.Source) + "/" + url.PathEscape(r.ID)
		}
		for _, author := range r.AuthorList.Author {
			if name := clean(author.FullName); name != "" {
				p.Authors = append(p.Authors, name)
			}
		}
		if len(p.Authors) == 0 && r.AuthorString != "" {
			p.Authors = strings.Split(clean(r.AuthorString), ", ")
		}
		papers = append(papers, p)
	}
	return papers, nil
}

func (c *Client) openAlex(ctx context.Context, query string, limit int) ([]Paper, error) {
	data, err := c.get(ctx, "OpenAlex", "https://api.openalex.org/works", url.Values{
		"search": {query}, "per_page": {strconv.Itoa(limit)},
		"select": {"id,doi,title,publication_year,authorships,primary_location,abstract_inverted_index"},
	})
	if err != nil {
		return nil, err
	}
	var response struct {
		Results []struct {
			ID, Title, DOI string
			Year           int              `json:"publication_year"`
			Abstract       map[string][]int `json:"abstract_inverted_index"`
			Authorships    []struct {
				Author struct {
					Name string `json:"display_name"`
				}
			}
			Location struct {
				Source struct {
					Name string `json:"display_name"`
				}
			} `json:"primary_location"`
		}
	}
	if json.Unmarshal(data, &response) != nil || response.Results == nil {
		return nil, errors.New("OpenAlex 响应格式无效")
	}
	var papers []Paper
	for _, r := range response.Results {
		p := Paper{
			Title: clean(r.Title), DOI: bareDOI(r.DOI), URL: r.ID, Source: "OpenAlex",
			Abstract: alexAbstract(r.Abstract), Venue: clean(r.Location.Source.Name),
		}
		if r.Year > 0 {
			p.Year = strconv.Itoa(r.Year)
		}
		for _, by := range r.Authorships {
			if name := clean(by.Author.Name); name != "" {
				p.Authors = append(p.Authors, name)
			}
		}
		papers = append(papers, p)
	}
	return papers, nil
}

// OpenAlex returns token positions. Reject incomplete or conflicting indices
// instead of constructing misleading evidence or allocating by untrusted offsets.
func alexAbstract(index map[string][]int) string {
	n := 0
	for _, positions := range index {
		n += len(positions)
	}
	if n == 0 || n > 16000 {
		return ""
	}
	words := make([]string, n)
	size := 0
	for token, positions := range index {
		for _, i := range positions {
			size += len(token)
			if i < 0 || i >= n || token == "" || words[i] != "" || size > 128<<10 {
				return ""
			}
			words[i] = token
		}
	}
	return clean(strings.Join(words, " "))
}
