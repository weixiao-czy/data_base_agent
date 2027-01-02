package planning

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/weixiao-czy/data_base_agent/internal/prompts"
	"github.com/weixiao-czy/data_base_agent/internal/subject"
	"gopkg.in/yaml.v3"
)

type Card struct {
	ResearchInterest    string     `json:"research_interest" yaml:"research_interest"`
	InterpretedQuestion string     `json:"interpreted_question" yaml:"interpreted_question"`
	ResearchIntentType  string     `json:"research_intent_type" yaml:"research_intent_type"`
	KeyDimensions       []string   `json:"key_dimensions" yaml:"key_dimensions"`
	SuggestedKeywords   Keywords   `json:"suggested_keywords" yaml:"suggested_keywords"`
	Uncertainties       []string   `json:"uncertainties" yaml:"uncertainties"`
	SearchPlan          SearchPlan `json:"search_plan" yaml:"search_plan"`
	NextActions         []string   `json:"next_actions" yaml:"next_actions"`
}

type Keywords struct {
	Primary        []string `json:"primary" yaml:"primary"`
	Variants       []string `json:"variants" yaml:"variants"`
	AdjacentFields []string `json:"adjacent_fields" yaml:"adjacent_fields"`
}

type SearchPlan struct {
	Mode             string   `json:"mode" yaml:"mode"`
	SuggestedQueries []string `json:"suggested_queries" yaml:"suggested_queries"`
}

func (c *Client) Plan(ctx context.Context, topic, interpretation string, history []Entry) (Card, string) {
	if strings.TrimSpace(interpretation) == "" {
		interpretation = topic
	}
	rounds := 0
	for _, entry := range history {
		if entry.Role == "user" {
			rounds++
		}
	}
	prompt := fmt.Sprintf("\n\n---\n\n用户原始输入：%s\n确认的研究方向：%s\n对话轮次：%d 轮\n对话历史：\n%s\n\n请输出 YAML 格式的需求翻译卡：", topic, interpretation, rounds, historyText(history))
	answer, err := c.chat(ctx, prompts.PlanCard, prompt, 0.5)
	if err == nil {
		if card, ok := parseCard(answer); ok {
			prioritizeSubject(&card.SearchPlan, topic, interpretation)
			return card, ""
		}
	}
	return ruleCard(topic, interpretation, history), fallback(err)
}

var fencedYAML = regexp.MustCompile("(?is)\x60\x60\x60(?:ya?ml|json)?\\s*\\n(.*?)\x60\x60\x60")

func parseCard(text string) (Card, bool) {
	if match := fencedYAML.FindStringSubmatch(text); match != nil {
		text = match[1]
	}
	var card Card
	if err := yaml.Unmarshal([]byte(text), &card); err != nil {
		return Card{}, false
	}
	kw := card.SuggestedKeywords
	plan := card.SearchPlan
	if strings.TrimSpace(card.ResearchInterest) == "" || strings.TrimSpace(card.InterpretedQuestion) == "" ||
		card.ResearchIntentType == "" || card.KeyDimensions == nil || card.Uncertainties == nil ||
		card.NextActions == nil || kw.Primary == nil || kw.Variants == nil || kw.AdjacentFields == nil ||
		plan.Mode == "" || len(plan.SuggestedQueries) == 0 || strings.TrimSpace(plan.SuggestedQueries[0]) == "" {
		return Card{}, false
	}
	return card, true
}

var words = regexp.MustCompile("[\u4e00-\u9fa5]+|[a-zA-Z]+")

func keywords(text string) Keywords {
	all := []string{}
	for _, w := range words.FindAllString(text, -1) {
		if utf8.RuneCountInString(w) > 1 && w != "研究" && w != "问题" {
			all = append(all, w)
		}
	}
	adjacent := []string{"相关领域研究"}
	switch {
	case slices.Contains(all, "大模型") || slices.Contains(all, "LLM") || slices.Contains(all, "AI"):
		adjacent = []string{"自然语言处理", "信息检索", "人机交互"}
	case slices.Contains(all, "检索") || slices.Contains(all, "搜索"):
		adjacent = []string{"数据挖掘", "知识图谱", "推荐系统"}
	}
	n := min(3, len(all))
	return Keywords{Primary: all[:n:n], Variants: all[n:min(6, len(all))], AdjacentFields: adjacent}
}

func queries(text string, primary []string) SearchPlan {
	plan := SearchPlan{Mode: "精准检索"}
	if len(primary) > 0 {
		plan.SuggestedQueries = append(plan.SuggestedQueries, strings.Join(primary, " "))
	}
	if len(primary) > 2 {
		plan.Mode = "宽泛探索"
		plan.SuggestedQueries = append(plan.SuggestedQueries, primary[0]+" "+primary[2])
	}
	if len(primary) == 0 {
		plan.SuggestedQueries = []string{text}
	}
	return plan
}

// Prefer model queries covering the whole topic. Only add known public
// terms to a model query, never copy raw, potentially private input into it.
func prioritizeSubject(plan *SearchPlan, topic, focus string) {
	var concepts []subject.Concept
	for _, p := range subject.Split(topic) {
		if p.English != "" && !slices.Contains(concepts, p.Concept) {
			concepts = append(concepts, p.Concept)
		}
	}
	if len(concepts) == 0 {
		return
	}
	q := plan.SuggestedQueries
	best, maxHits := 0, 0
	for i, candidate := range q {
		hits := 0
		for _, c := range concepts {
			if c.Matches(candidate) {
				hits++
			}
		}
		if hits > maxHits {
			best, maxHits = i, hits
		}
	}
	q[0], q[best] = q[best], q[0]
	if maxHits == len(concepts) {
		return
	}
	var missing []string
	for _, c := range concepts {
		if c.Matches(focus) && !c.Matches(q[0]) {
			missing = append(missing, c.English)
		}
	}
	if len(missing) > 0 {
		combined := strings.Join(missing, " ") + " " + q[0]
		if utf8.RuneCountInString(combined) <= 2000 {
			plan.SuggestedQueries = append([]string{combined}, q...)
		}
	}
}

var leadIn = regexp.MustCompile(`^(?:我想|我希望|我打算|我准备|请帮我|帮我|请|想要|想)(?:研究一下|研究|了解一下|了解|查找|检索|学习|探索|查一下|找一下|找找|找|搜索|探讨|关于)\s*(?:关于)?\s*`)
var tail = regexp.MustCompile(`(?:的相关文献|相关文献|的文献|的相关论文|相关论文|的论文|的研究进展|的研究现状)$`)
var linking = regexp.MustCompile(`^(?:的|与|和|对|及|在|中|之间|以及|影响|关系|相关性|关联|作用|机制|研究|应用|比较|对比|如何|有何|有什么|探讨|[，、：:（）()\s])+$`)

// Translate only complete questions. English qualifiers can pass through,
// but an unrecognized Chinese qualifier makes the original query safer.
func translate(parts []subject.Part) ([]string, []string) {
	var en, zh []string
	for _, p := range parts {
		if p.English != "" {
			if !slices.Contains(en, p.English) {
				en = append(en, p.English)
				zh = append(zh, p.Chinese)
			}
			continue
		}
		text := strings.TrimSpace(p.Text)
		if text == "" || linking.MatchString(text) {
			continue
		}
		if strings.ContainsFunc(text, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
			return nil, nil
		}
		en = append(en, text)
	}
	if len(zh) == 0 || utf8.RuneCountInString(strings.Join(en, " ")) > 2000 {
		return nil, nil
	}
	return en, zh
}

func localPlan(topic, focus string) (Keywords, SearchPlan) {
	core := strings.TrimSpace(topic)
	if clean := strings.Trim(tail.ReplaceAllString(leadIn.ReplaceAllString(core, ""), ""), "「」“”《》？。? "); clean != "" {
		core = clean
	}
	_, adjustment, adjusted := strings.Cut(focus, "；")
	extra := strings.TrimSpace(adjustment)
	parts := subject.Split(core)
	if en, zh := translate(parts); len(en) > 0 {
		kw := Keywords{Primary: en, Variants: zh, AdjacentFields: []string{}}
		plan := SearchPlan{Mode: "精准检索"}
		add := func(s string) {
			if !slices.Contains(plan.SuggestedQueries, s) && utf8.RuneCountInString(s) <= 2000 {
				plan.SuggestedQueries = append(plan.SuggestedQueries, s)
			}
		}
		phrase := strings.Join(en, " ")
		if extra != "" {
			add(phrase + " " + extra)
		}
		c := subject.FirstConcept(parts)
		if c.English == "multi-head attention" {
			kw.AdjacentFields = []string{"Transformer", "scaled dot-product attention"}
			if c.CompareHeads(focus) && !c.CompareHeads(core) {
				add(phrase + " single-head")
				kw.Variants = append(kw.Variants, "single-head attention")
			}
		}
		if containsAny(focus, "原理", "理论分析", "推导", "参数", "表达能力") {
			if c.English == "multi-head attention" {
				add(phrase + " expressivity")
			}
			add(phrase + " theoretical analysis")
		}
		add(phrase)
		add(core)
		return kw, plan
	}
	// Generic direction labels wrap the topic in UI copy. Keep that text out
	// of the bibliographic query (e.g. 围绕「graph neural networks」的理论研究).
	terms := focus
	if strings.HasPrefix(terms, "围绕「"+topic+"」的") {
		terms = topic
		if adjusted {
			terms += " " + adjustment
		}
	}
	// A generic lens must never displace a subject, even a long one.
	if core != "" && (core != topic || terms == topic || strings.ContainsAny(terms, "（(") || containsAny(terms, "理论分析", "理论研究", "应用实践", "系统实现", "作用机理", "数学推导", "机制原理", "参数作用")) {
		if extra != "" {
			core += " " + extra
		}
		return Keywords{Primary: []string{core}, Variants: []string{}, AdjacentFields: []string{}}, SearchPlan{Mode: "精准检索", SuggestedQueries: []string{core}}
	}
	kw := keywords(terms)
	return kw, queries(terms, kw.Primary)
}

var dimensionRules = []struct {
	label string
	terms []string
}{
	{"交互设计", []string{"设计", "交互"}},
	{"算法优化", []string{"算法"}},
	{"效果评估", []string{"评估", "效果"}},
	{"用户体验", []string{"用户", "体验"}},
	{"机制与理论", []string{"原理", "理论", "推导"}},
	{"方法对比", []string{"对比", "比较"}},
}

func ruleCard(topic, interpretation string, history []Entry) Card {
	intent := "不确定"
	switch {
	case containsAny(interpretation, "应用", "系统"):
		intent = "项目驱动"
	case containsAny(interpretation, "如何", "怎么"):
		intent = "问题驱动"
	case containsAny(interpretation, "兴趣", "探索"):
		intent = "兴趣驱动"
	}
	var dims []string
	for _, rule := range dimensionRules {
		if containsAny(interpretation, rule.terms...) {
			dims = append(dims, rule.label)
		}
	}
	if len(dims) == 0 {
		dims = []string{"理论研究", "实践应用"}
	}
	uncertainty := "研究方向已初步明确，可在检索过程中进一步细化"
	for _, e := range history {
		if e.Role == "user" && (containsAny(e.Content, "不知道", "跳过") || strings.EqualFold(e.Content, "skip")) {
			uncertainty = "用户对某些方面不够确定，建议进一步探索"
			break
		}
	}
	kw, plan := localPlan(topic, interpretation)
	return Card{
		ResearchInterest: topic, InterpretedQuestion: interpretation, ResearchIntentType: intent,
		KeyDimensions: dims, SuggestedKeywords: kw, Uncertainties: []string{uncertainty},
		SearchPlan:  plan,
		NextActions: []string{"确认实际检索词", "对照标题和摘要核对研究对象", "按需更换检索词"},
	}
}

// DirectQuery follows the same subject rules as a local plan, without a model call.
func DirectQuery(topic, focus string) string {
	if strings.TrimSpace(focus) == "" {
		focus = topic
	}
	_, plan := localPlan(topic, focus)
	return plan.SuggestedQueries[0]
}
