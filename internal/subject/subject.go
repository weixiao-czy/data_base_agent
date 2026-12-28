// Package subject shares a small offline phrase lexicon between planning and
// ranking. An alias denotes a concept, not a bag of interchangeable words.
package subject

import (
	"regexp"
	"strings"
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
func Recognize(text string) Concept {
	for _, c := range lexicon {
		if c.Matches(text) {
			return c
		}
	}
	return Concept{}
}

var singleHead = regexp.MustCompile(`(?i)单头(?:自)?注意力|单头(?:与|和|对比)|\bsingle[\s‐‑–-]*head(?:ed)?\b|\bone (?:attention )?head\b`)

func (c Concept) CompareHeads(text string) bool {
	return c.English == "multi-head attention" && (singleHead.MatchString(text) || strings.Contains(text, "单头"))
}
