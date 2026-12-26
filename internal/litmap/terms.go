package litmap

import (
	"regexp"
	"slices"
	"strings"
)

var englishWord = regexp.MustCompile(`[a-zA-Z][a-zA-Z-]{2,}`)
var acronym = regexp.MustCompile(`^([A-Z]{3,6}|[A-Z][A-Za-z]{0,6}-[A-Z][A-Za-z]{0,6})$`)

// Rank by distinct papers, not token counts. An author's repeated use of a
// phrase in a single abstract must not define a research direction.
func concepts(topic string, seeds []Brief) []string {
	excluded := map[string]bool{}
	for _, word := range strings.Fields(stopwords) {
		excluded[word] = true
	}
	for _, word := range englishWord.FindAllString(strings.ToLower(topic), -1) {
		excluded[word] = true
	}
	var out []string
	for stage, limit := range []int{5, 8, 10} {
		freq := map[string]int{}
		for _, p := range seeds {
			text := p.Title
			if stage == 2 {
				text += " " + p.Abstract
			}
			seen := map[string]bool{}
			prev := ""
			for _, raw := range englishWord.FindAllString(text, -1) {
				w := strings.ToLower(raw)
				if excluded[w] || strings.HasSuffix(w, "ly") {
					prev = ""
					continue
				}
				if stage == 0 {
					if acronym.MatchString(raw) {
						seen[raw] = true
					}
				} else if len(w) >= 4 {
					seen[w] = true
					if len(prev) >= 5 {
						seen[prev+" "+w] = true
					}
				}
				prev = w
			}
			for term := range seen {
				freq[term]++
			}
		}
		var ranked []string
		score := map[string]int{}
		for word, n := range freq {
			if n < 2 {
				continue
			}
			if a, b, pair := strings.Cut(word, " "); pair {
				if stage == 2 && (freq[a] < 3 || freq[b] < 3) {
					continue
				}
				score[word] = n * 25
			} else {
				if stage == 1 && len(word) < 7 || stage == 2 && n < 4 {
					continue
				}
				score[word] = n * 10
			}
			ranked = append(ranked, word)
		}
		slices.SortFunc(ranked, func(a, b string) int {
			if score[a] != score[b] {
				return score[b] - score[a]
			}
			return strings.Compare(a, b)
		})
		for _, w := range ranked[:min(limit, len(ranked))] {
			excluded[strings.ToLower(w)] = true
			out = append(out, w)
		}
	}
	return out
}

// Generic terms from the Python mapper (src/litmap/terms.py).
const stopwords = `a about abstract academic accuracy accurate achieve achieved achieving across additional
addresses advancements advantage advantages again al all allow allows also although
among amount an analyses analysis and any approach approaches are art article as aspect
at author authors base based be because been being benchmark benchmarks benefit better
between beyond both broad but by can case cases certain cf challenge challenges complex
component comprehensive comprises condition conditions consider considerable considering
consist content context contexts could current data dataset datasets decrease deeper
detailed did different do does domain domains down driven during dynamic e.g each
effective efficient empirical enable enables end enhance enhancing ensure ensuring
environment environments et evaluation existing experimental extensive few first
following for framework from further furthermore future general generated generating
goal goals had has have he her here high higher his how however human i i.e if impact
impacts important improve improved improving in include includes increase increasing
integrating into is issue issues it its just key kind large larger level limitation
limitations long low lower main many may measure measurement method methods metric
metrics might model models more moreover most much multiple must new no non nor not
notable novel number objective of off on once one only open optimization or other our
out outcome outcomes over overall overview own paper papers part parts people per
performance potential practical pre preliminary previous problem problems process
processes promising propose proposed provide provides quality range real recent reduce
reducing related relevance require requires research researcher researchers result
results review robust same scale scenario scenarios score scores second setting settings
several shall she short should show shown shows significant similar simple small smaller
so solution solutions some specific stage stages state step steps structure student
students studies study substantial such summary support supports survey system systems
task tasks technique techniques term terms text texts than that the their then
theoretical there therefore these they this those three through thus time to too toward
towards two type types under up use used user users using various very via vs was we
well were what when where which while who whom why wide will with within without work
works world would you your`
