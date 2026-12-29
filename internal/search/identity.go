package search

import (
	"strings"
	"unicode"
)

// TitleKey ignores punctuation, spaces and case for search and library matching.
func TitleKey(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}

func bareDOI(s string) string {
	doi, _ := CutDOIPrefix(strings.TrimSpace(s))
	return doi
}

// CutDOIPrefix recognizes DOI resolver URLs and doi: prefixes without validating the identifier.
func CutDOIPrefix(s string) (string, bool) {
	for _, prefix := range []string{"https://doi.org/", "http://doi.org/", "https://dx.doi.org/", "http://dx.doi.org/", "doi:"} {
		if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
			return strings.TrimSpace(s[len(prefix):]), true
		}
	}
	return s, false
}

type paperID struct{ doi, link, title string }

func identity(p Paper) paperID {
	return paperID{strings.ToLower(bareDOI(p.DOI)), SafeLink(p.URL), TitleKey(p.Title)}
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
