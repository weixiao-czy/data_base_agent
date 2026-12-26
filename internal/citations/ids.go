package citations

import (
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

var (
	doiPattern     = regexp.MustCompile(`^10\.[0-9]{4,9}/[-._;()/:a-zA-Z0-9+]+$`)
	arxivPattern   = regexp.MustCompile(`(?i)^(?:arxiv:|10\.48550/arxiv\.)?([0-9]{4}\.[0-9]{4,5}|[a-z-]+(?:\.[a-z]+)?/[0-9]{7})(?:v[0-9]+)?(?:\.pdf)?$`)
	scholarPattern = regexp.MustCompile(`(?i)^[a-f0-9]{40}$`)
	alexPattern    = regexp.MustCompile(`^W[0-9]{1,15}$`)
)

type ids struct{ doi, arxiv, scholar, alex string }

func normalizeDOI(raw string) string {
	v := strings.TrimSpace(raw)
	if len(v) > 512 {
		return ""
	}
	for _, prefix := range []string{"https://doi.org/", "http://doi.org/", "http://dx.doi.org/", "https://dx.doi.org/", "doi:"} {
		if strings.HasPrefix(strings.ToLower(v), prefix) {
			v = strings.TrimSpace(v[len(prefix):])
			break
		}
	}
	if doiPattern.MatchString(v) && !strings.Contains(v, "/../") && !strings.HasSuffix(v, "/..") {
		return v
	}
	return ""
}

// Only extract identifiers. No user- or provider-supplied URLs are fetched.
func identify(p search.Paper) ids {
	id := ids{doi: normalizeDOI(p.DOI)}
	raw := strings.TrimSpace(p.URL)
	if len(raw) > 1024 {
		return id
	}
	if u, err := url.Parse(raw); err == nil && u.User == nil && (u.Scheme == "https" || u.Scheme == "http") {
		segment := strings.Trim(u.Path, "/")
		switch strings.ToLower(u.Hostname()) {
		case "doi.org", "dx.doi.org":
			if id.doi == "" {
				id.doi = normalizeDOI(segment)
			}
		case "arxiv.org", "www.arxiv.org", "export.arxiv.org":
			raw = strings.TrimPrefix(strings.TrimPrefix(segment, "abs/"), "pdf/")
		case "semanticscholar.org", "www.semanticscholar.org":
			if strings.HasPrefix(segment, "paper/") {
				raw = path.Base(segment)
			}
		case "openalex.org":
			raw = segment
		}
	}
	if alexPattern.MatchString(raw) {
		id.alex = raw
	}
	if scholarPattern.MatchString(raw) {
		id.scholar = raw
	}
	for _, candidate := range []string{id.doi, raw, strings.TrimSpace(p.DOI)} {
		if m := arxivPattern.FindStringSubmatch(candidate); m != nil {
			id.arxiv = m[1]
			if id.doi == "" {
				id.doi = "10.48550/arXiv." + id.arxiv
			}
			break
		}
	}
	return id
}

func (id ids) semanticID() string {
	switch {
	case id.scholar != "":
		return id.scholar
	case id.arxiv != "":
		return "ARXIV:" + id.arxiv
	case id.doi != "":
		return "DOI:" + id.doi
	default:
		return ""
	}
}
