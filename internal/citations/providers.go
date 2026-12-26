package citations

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

const (
	alexAPI    = "https://api.openalex.org/works"
	scholarAPI = "https://api.semanticscholar.org/graph/v1/paper/"
)

func (c client) alexID(ctx context.Context, doi string, center *search.Paper) (string, error) {
	var work alexWork
	if err := c.get(ctx, alexAPI+"/https://doi.org/"+doi+"?select=id,title,publication_year", &work); err != nil {
		return "", err
	}
	id := strings.TrimPrefix(work.ID, "https://openalex.org/")
	if !alexPattern.MatchString(id) {
		return "", errors.New("无效的作品标识")
	}
	if work.Title != "" && (center.Title == center.URL || center.Title == center.DOI || center.Title == doi) {
		center.Title = work.Title
	}
	if center.Year == "" && work.Year > 0 {
		center.Year = strconv.Itoa(work.Year)
	}
	if center.DOI == "" {
		center.DOI = doi
	}
	return id, nil
}

type alexWork struct {
	ID, DOI, Title string
	Year           int `json:"publication_year"`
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

func (c client) openAlex(ctx context.Context, id string, incoming bool) ([]search.Paper, error) {
	// cited_by:X lists works in X's bibliography. cites:X finds works citing X.
	filter := "cited_by:"
	if incoming {
		filter = "cites:"
	}
	params := url.Values{
		"filter": {filter + id}, "per_page": {strconv.Itoa(maxPapers)},
		"select": {"id,doi,title,publication_year,authorships,primary_location"},
	}
	var data struct{ Results []alexWork }
	if err := c.get(ctx, alexAPI+"?"+params.Encode(), &data); err != nil {
		return nil, err
	}
	if data.Results == nil {
		return nil, errors.New("未返回关系列表")
	}
	var papers []search.Paper
	for _, w := range data.Results {
		id := strings.TrimPrefix(w.ID, "https://openalex.org/")
		if !alexPattern.MatchString(id) {
			continue
		}
		p := search.Paper{Source: "OpenAlex", Title: w.Title, URL: "https://openalex.org/" + id, DOI: normalizeDOI(w.DOI), Venue: w.Location.Source.Name, Authors: []string{}}
		if w.Year > 0 {
			p.Year = strconv.Itoa(w.Year)
		}
		for _, by := range w.Authorships {
			if by.Author.Name != "" {
				p.Authors = append(p.Authors, by.Author.Name)
			}
		}
		papers = append(papers, p)
	}
	return papers, nil
}

type scholarPaper struct {
	PaperID, Title, Venue string
	ExternalIDs           struct{ DOI string }
	Authors               []struct{ Name string }
	Year                  int
}

func (c client) semantic(ctx context.Context, id string, incoming bool) ([]search.Paper, error) {
	direction := "references"
	if incoming {
		direction = "citations"
	}
	endpoint := scholarAPI + url.PathEscape(id) + "/" + direction + "?limit=" + strconv.Itoa(maxPapers) + "&fields=title,year,externalIds,authors,venue"
	var data struct {
		Data []struct{ CitingPaper, CitedPaper scholarPaper }
	}
	if err := c.get(ctx, endpoint, &data); err != nil {
		return nil, err
	}
	if data.Data == nil {
		return nil, errors.New("未返回关系列表")
	}
	var papers []search.Paper
	for _, edge := range data.Data {
		work := edge.CitedPaper
		if incoming {
			work = edge.CitingPaper
		}
		if !scholarPattern.MatchString(work.PaperID) {
			continue
		}
		p := search.Paper{Source: "Semantic Scholar", Title: work.Title, URL: "https://www.semanticscholar.org/paper/" + work.PaperID, DOI: normalizeDOI(work.ExternalIDs.DOI), Venue: work.Venue, Authors: []string{}}
		if work.Year > 0 {
			p.Year = strconv.Itoa(work.Year)
		}
		for _, by := range work.Authors {
			if by.Name != "" {
				p.Authors = append(p.Authors, by.Name)
			}
		}
		papers = append(papers, p)
	}
	return papers, nil
}
