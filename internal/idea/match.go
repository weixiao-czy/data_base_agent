package idea

import (
	"cmp"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/weixiao-czy/data_base_agent/internal/search"
)

// Never splice an abstract from one record into another. The visible paper
// must still be the source of the verbatim excerpt.
func merge(candidates []Match, p search.Paper, query string) []Match {
	if strings.TrimSpace(p.Title) == "" {
		return candidates
	}
	for i := range candidates {
		m := &candidates[i]
		if !search.SamePaper(m.Paper, p) {
			continue
		}
		if !slices.Contains(m.Queries, query) {
			m.Queries = append(m.Queries, query)
		}
		if len(strings.TrimSpace(p.Abstract)) > len(strings.TrimSpace(m.Paper.Abstract)) {
			m.Paper = p
		}
		return candidates
	}
	return append(candidates, Match{Paper: p, Queries: []string{query}})
}

var (
	word      = regexp.MustCompile(`[\p{Han}]+|[a-zA-Z0-9]+`)
	separator = regexp.MustCompile(`我想|我们|希望|尝试|计划|研究|利用|使用|基于|通过|提出|结合|应用于|用于|实现|是否|可以|能否|如何|改善|提高|降低|解决|分析|比较|探索|进行|对比|提升|减少|加入|以及|中的|的|与|和|在|将|把`)
)

const common = " a an the and or of to for that from by as is it on in at with this these are be not " +
	" we my our i want propose research study using use based how can does new via improve improving " +
	" 我想 一个 问题 影响 方案 效果 "

// No automatic translation or fuzzy semantic claims. Keep short exact phrases
// in Chinese and require complete English words (e.g. AI must not match train).
func terms(text string) []string {
	var result []string
	for _, token := range word.FindAllString(separator.ReplaceAllString(text, " "), -1) {
		n := utf8.RuneCountInString(token)
		key := strings.ToLower(token)
		if n < 2 || n > 40 || strings.Contains(common, " "+key+" ") ||
			slices.Contains(result, key) || strings.Trim(key, "0123456789") == "" {
			continue
		}
		result = append(result, key)
		if len(result) == 8 {
			break
		}
	}
	return result
}

type document struct {
	text  string
	words map[string]bool
}

func index(text string) document {
	d := document{text: strings.ToLower(text), words: make(map[string]bool)}
	for _, token := range word.FindAllString(d.text, -1) {
		d.words[token] = true
	}
	return d
}

func (d document) has(term string) bool {
	r, _ := utf8.DecodeRuneInString(term)
	if unicode.Is(unicode.Han, r) {
		return strings.Contains(d.text, term)
	}
	return d.words[term]
}

// Keep each query as a separate dimension. Covering two short, specific
// queries should rank above repeating words from a single broad query.
func rank(candidates []Match, queries []string, idea string) []Match {
	var groups [][]string
	var keywords []string
	for _, query := range queries {
		groups = append(groups, terms(query))
	}
	for _, group := range append(groups, terms(idea)) {
		for _, term := range group {
			if !slices.Contains(keywords, term) {
				keywords = append(keywords, term)
			}
		}
	}
	type candidate struct {
		Match
		dimensions, titleHits int
	}
	var ranked []candidate
	for _, m := range candidates {
		title := index(m.Paper.Title)
		abstract := index(m.Paper.Abstract)
		m.Overlap, m.Unverified = []string{}, []string{}
		titleHits := 0
		for _, term := range keywords {
			if title.has(term) {
				titleHits++
			} else if !abstract.has(term) {
				m.Unverified = append(m.Unverified, term)
				continue
			}
			m.Overlap = append(m.Overlap, term)
		}
		if len(m.Overlap) == 0 {
			continue
		}
		covered := 0
		for _, group := range groups {
			if !slices.ContainsFunc(group, func(s string) bool { return !slices.Contains(m.Overlap, s) }) {
				covered++
			}
		}
		ranked = append(ranked, candidate{m, covered, titleHits})
	}
	slices.SortStableFunc(ranked, func(a, b candidate) int {
		return cmp.Or(
			cmp.Compare(b.dimensions, a.dimensions),
			cmp.Compare(len(b.Overlap), len(a.Overlap)),
			cmp.Compare(b.titleHits, a.titleHits),
			cmp.Compare(len(b.Queries), len(a.Queries)),
		)
	})
	limit := min(len(ranked), 10)
	out := make([]Match, 0, limit)
	for _, item := range ranked[:limit] {
		m := item.Match
		m.Evidence, m.Field = excerpt(m)
		out = append(out, m)
	}
	return out
}

// Choose a continuous passage, never a generated summary. Overlapping
// windows keep phrases near a boundary intact even in unpunctuated abstracts.
func excerpt(m Match) (string, string) {
	const size = 240
	text := []rune(m.Paper.Abstract)
	best, hits := "", 0
	for start := 0; start < len(text); start += size / 2 {
		end := min(start+size, len(text))
		// A window boundary must not turn "train" into a hit for "AI".
		left, right := start, end
		for left > 0 && left < right && isLatinWord(text[left-1]) && isLatinWord(text[left]) {
			left++
		}
		for right < len(text) && right > left && isLatinWord(text[right-1]) && isLatinWord(text[right]) {
			right--
		}
		passage := string(text[left:right])
		d := index(passage)
		n := 0
		for _, term := range m.Overlap {
			if d.has(term) {
				n++
			}
		}
		if n > hits {
			best, hits = passage, n
		}
		if hits == len(m.Overlap) || end == len(text) {
			break
		}
	}
	if best == "" {
		return m.Paper.Title, "标题"
	}
	return strings.TrimSpace(best), "摘要"
}

func isLatinWord(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}
