package search

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/weixiao-czy/data_base_agent/internal/subject"
)

var supplemental = regexp.MustCompile(`(?i)^\s*(?:(?:supplementary )?(?:fig(?:ure)?\.?|table|video|dataset)\s*\d+\s*[:.]|review of:)`)
var theory = regexp.MustCompile(`(?i)expressiv|representation power|theoretical|capacity|approximation|low.rank|bottleneck|geometric analysis|表达能力|理论分析|低秩`)
var filler = regexp.MustCompile(`理论分析|理论研究|应用实践|实践应用|机制原理|数学推导|参数作用|研究方法|方法研究|对比分析|相关领域|影响因素|的影响|的关系|相关性|如何|以及|研究|分析|对比|比较|机制|[与的]`)
var stop = wordSet("research analysis analyses study studies theory theoretical comparison applications application methods method effects effect impact review a an and or the of in on by to as for at into with from between via using how what is are versus vs based approach", false)
var headQualifier = regexp.MustCompile(`(?i)单头(?:自)?注意力|单头|\bsingle[\s‐‑–-]*head(?:ed)?(?: attention)?\b`)
var tokens = regexp.MustCompile(`\p{Han}+|[\p{Latin}\p{Greek}\p{Cyrillic}\pN]+|[\pL\pM]+`)

type facet struct {
	term    string
	concept subject.Concept
}
type relevance struct {
	query, doi, arxivURL string
	facets               []facet
	attention            subject.Concept
	compare, theoretical bool
}

func stem(w string) string {
	if len(w) > 4 && strings.HasSuffix(w, "ies") {
		return strings.TrimSuffix(w, "ies") + "y"
	}
	if len(w) > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") && !strings.HasSuffix(w, "is") && !strings.HasSuffix(w, "us") {
		return strings.TrimSuffix(w, "s")
	}
	return w
}

func newRelevance(query string) relevance {
	r := relevance{
		query: query, doi: bareDOI(query),
		arxivURL: "https://arxiv.org/abs/" + strings.TrimPrefix(strings.ToLower(query), "arxiv:"),
	}
	seen := map[string]bool{}
	add := func(f facet) {
		if !seen[f.term] {
			r.facets = append(r.facets, f)
			seen[f.term] = true
		}
	}
	for _, part := range subject.Split(query) {
		if part.English != "" {
			add(facet{part.English, part.Concept})
			if part.English == "multi-head attention" {
				r.attention = part.Concept
				r.compare = part.CompareHeads(query)
				r.theoretical = theory.MatchString(query)
			}
			continue
		}
		raw := filler.ReplaceAllString(strings.ToLower(part.Text), " ")
		if r.compare {
			raw = headQualifier.ReplaceAllString(raw, " ")
		}
		for _, w := range tokens.FindAllString(raw, -1) {
			if utf8.RuneCountInString(w) < 2 || stop[w] {
				continue
			}
			add(facet{term: stem(w)})
		}
	}
	return r
}

// A Han phrase can be embedded in a longer title. For an inexact match,
// require most adjacent pairs, never just a shared two-character fragment.
func (f facet) matches(text string, words map[string]bool) bool {
	if f.concept.English != "" {
		return f.concept.Matches(text)
	}
	first, _ := utf8.DecodeRuneInString(f.term)
	if !unicode.Is(unicode.Han, first) {
		return words[f.term]
	}
	if strings.Contains(text, f.term) {
		return true
	}
	rs := []rune(f.term)
	hits := 0
	for i := 1; i < len(rs); i++ {
		if words[string(rs[i-1:i+1])] {
			hits++
		}
	}
	return hits >= 2 && hits*3 >= 2*(len(rs)-1)
}

// Queries use literal words for tie-breaking. Titles and abstracts also
// include stems, but only the original words produce adjacent Han pairs.
func wordSet(text string, withStems bool) map[string]bool {
	terms := make(map[string]bool)
	for _, word := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}) {
		terms[word] = true
		if withStems {
			terms[stem(word)] = true
		}
		// Adjacent Han pairs also match a phrase embedded in a longer title.
		var prev rune
		for _, r := range word {
			if unicode.Is(unicode.Han, prev) && unicode.Is(unicode.Han, r) {
				terms[string(prev)+string(r)] = true
			}
			prev = r
		}
	}
	return terms
}

func (r relevance) score(p Paper, title map[string]bool) (int, bool) {
	if (p.DOI != "" && strings.EqualFold(bareDOI(p.DOI), r.doi)) || strings.EqualFold(p.URL, r.query) || strings.EqualFold(p.URL, r.arxivURL) {
		return 10000, true
	}
	if supplemental.MatchString(p.Title) {
		return 0, false
	}
	if len(r.facets) == 0 {
		return 0, true
	}
	if r.compare && !r.attention.CompareHeads(p.Title) && !r.attention.CompareHeads(p.Abstract) {
		return 0, false
	}
	if r.theoretical && !theory.MatchString(p.Title) && !theory.MatchString(p.Abstract) {
		return 0, false
	}

	var abstract map[string]bool
	hits, inTitle := 0, 0
	for _, f := range r.facets {
		if f.matches(p.Title, title) {
			hits++
			inTitle++
			continue
		}
		if abstract == nil {
			abstract = wordSet(p.Abstract, true)
		}
		if f.matches(p.Abstract, abstract) {
			hits++
			continue
		}
		if f.concept.English != "" {
			return 0, false
		}
	}
	// Prioritize coverage across fields over repeated mentions in a title.
	// Short queries need both terms. Longer queries can miss one in three.
	n := len(r.facets)
	if hits*3 < 2*n {
		return 0, false
	}
	score := hits*(n+1) + inTitle
	if r.compare && r.attention.CompareHeads(p.Title) || r.theoretical && theory.MatchString(p.Title) {
		score += 4
	}
	return score, true
}
