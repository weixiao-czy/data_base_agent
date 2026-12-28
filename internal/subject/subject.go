// Package subject shares an offline phrase lexicon between planning and
// ranking. An alias denotes a concept, not a bag of interchangeable words.
package subject

import (
	_ "embed"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

type Concept struct {
	English string
	Chinese string
	pattern *regexp.Regexp
}

func concept(english, chinese, terms string) Concept {
	return Concept{english, chinese, regexp.MustCompile("(?i)" + terms)}
}

// Prefer longer phrases so that self-attention does not shadow multi-head
// self-attention. Do not match bare acronyms with unrelated meanings.
var lexicon = []Concept{
	concept("multi-head attention", "多头注意力", `多头(?:自)?注意力|\bmulti[\s‐‑–-]*head(?:ed)?[\s‐‑–-]+(?:self[\s‐‑–-]+)?attention\b`),
	concept("self-attention", "自注意力", `自注意力|\bself[\s‐‑–-]+attention\b`),
	concept("graph neural networks", "图神经网络", `图神经网络|\bgraph neural networks?\b|\bGNNs?\b`),
	concept("retrieval augmented generation", "检索增强生成", `检索增强生成|\bretrieval[\s‐‑–-]+augmented generation\b`),
	concept("convolutional neural networks", "卷积神经网络", `卷积神经网络|\bconvolutional neural networks?\b|\bCNNs?\b`),
	concept("reinforcement learning", "强化学习", `强化学习|\breinforcement learning\b`),
	concept("federated learning", "联邦学习", `联邦学习|\bfederated learning\b`),
	concept("machine translation", "机器翻译", `机器翻译|\bmachine translation\b`),
}

func (c Concept) Matches(text string) bool { return c.pattern != nil && c.pattern.MatchString(text) }

//go:embed terms.tsv
var terms string

func init() {
	for line := range strings.Lines(terms) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		var aliases []string
		for _, field := range fields {
			alias := regexp.QuoteMeta(field)
			if !strings.ContainsFunc(field, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
				alias = strings.NewReplacer(" ", `[\s‐‑–-]+`, "-", `[\s‐‑–-]+`, "'", "['’]").Replace(alias)
				alias = `\b` + alias + `\b`
			}
			aliases = append(aliases, alias)
		}
		lexicon = append(lexicon, concept(fields[1], fields[0], strings.Join(aliases, "|")))
	}
}

// Part preserves unmatched qualifiers instead of silently dropping them
// when only a portion of a research question can be translated.
type Part struct {
	Text string
	Concept
}

// Split resolves nested aliases leftmost-longest, independent of table order.
func Split(text string) []Part {
	type span struct {
		start, end int
		c          Concept
	}
	var hits []span
	for _, c := range lexicon {
		for _, pos := range c.pattern.FindAllStringIndex(text, -1) {
			hits = append(hits, span{pos[0], pos[1], c})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].start != hits[j].start {
			return hits[i].start < hits[j].start
		}
		return hits[i].end > hits[j].end
	})
	var parts []Part
	pos := 0
	for _, h := range hits {
		if h.start < pos {
			continue
		}
		if h.start > pos {
			parts = append(parts, Part{Text: text[pos:h.start]})
		}
		parts = append(parts, Part{text[h.start:h.end], h.c})
		pos = h.end
	}
	if pos < len(text) {
		parts = append(parts, Part{Text: text[pos:]})
	}
	return parts
}

func Recognize(text string) Concept {
	for _, part := range Split(text) {
		if part.English != "" {
			return part.Concept
		}
	}
	return Concept{}
}

var singleHead = regexp.MustCompile(`(?i)单头(?:自)?注意力|单头(?:与|和|对比)|\bsingle[\s‐‑–-]*head(?:ed)?\b|\bone (?:attention )?head\b`)

func (c Concept) CompareHeads(text string) bool {
	return c.English == "multi-head attention" && (singleHead.MatchString(text) || strings.Contains(text, "单头"))
}
