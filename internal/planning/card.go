package planning

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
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
			// A translated query may differ from the original spelling. Prefer
			// the first on-topic suggestion when a known alias is available.
			concept := subject.Recognize(topic)
			if concept.English != "" {
				q := card.SearchPlan.SuggestedQueries
				i := slices.IndexFunc(q, concept.Matches)
				if i > 0 {
					q[0], q[i] = q[i], q[0]
				}
				if i < 0 && concept.Matches(interpretation) && utf8.RuneCountInString(q[0])+len(concept.English)+1 <= 2000 {
					card.SearchPlan.SuggestedQueries = append([]string{concept.English + " " + q[0]}, q...)
				}
			}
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

var leadIn = regexp.MustCompile(`^(?:我想|我希望|我打算|我准备|请帮我|帮我|关于)(?:研究一下|研究|了解一下|了解|查找|检索|学习|探索)\s*`)

// Use the original noun phrase even if the chosen option is just a lens.
// Only use a dictionary translation when it covers the whole topic.
func localPlan(topic, focus, terms string) (Keywords, SearchPlan) {
	core := strings.TrimSpace(leadIn.ReplaceAllString(strings.TrimSpace(topic), ""))
	core = strings.Trim(core, "「」“”《》？。? ")
	c := subject.Recognize(core)
	if c.English != "" && (core == c.Chinese || core == c.Chinese+"机制" || strings.EqualFold(core, c.English)) {
		kw := Keywords{Primary: []string{c.English}, Variants: []string{c.Chinese}, AdjacentFields: []string{}}
		plan := SearchPlan{Mode: "精准检索"}
		add := func(s string) {
			if !slices.Contains(plan.SuggestedQueries, s) {
				plan.SuggestedQueries = append(plan.SuggestedQueries, s)
			}
		}
		if c.English == "multi-head attention" {
			kw.AdjacentFields = []string{"Transformer", "scaled dot-product attention"}
		}
		if c.CompareHeads(focus) {
			add(c.English + " single-head")
			kw.Variants = append(kw.Variants, "single-head attention")
		}
		if containsAny(focus, "原理", "理论分析", "推导", "参数", "表达能力") {
			if c.English == "multi-head attention" {
				add(c.English + " expressivity")
			}
			add(c.English + " theoretical analysis")
		}
		add(c.English)
		if _, extra, ok := strings.Cut(focus, "；"); ok && strings.TrimSpace(extra) != "" {
			plan.SuggestedQueries = append([]string{c.English + " " + strings.TrimSpace(extra)}, plan.SuggestedQueries...)
		}
		return kw, plan
	}
	// A direction like “机制原理与理论分析（…）” must not displace a
	// concise research subject that is absent from the first three keywords.
	if core != "" && utf8.RuneCountInString(core) <= 48 && (core != topic || strings.ContainsAny(terms, "（(") || containsAny(terms, "理论分析", "理论研究", "应用实践", "系统实现", "作用机理", "数学推导", "机制原理", "参数作用")) {
		terms = core
		if _, extra, ok := strings.Cut(focus, "；"); ok {
			terms += " " + extra
		}
	}
	kw := keywords(terms)
	plan := queries(terms, kw.Primary)
	if core != "" && terms == core {
		plan.SuggestedQueries = []string{core}
	}
	return kw, plan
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
	if containsAny(interpretation, "设计", "交互") {
		dims = append(dims, "交互设计")
	}
	if strings.Contains(interpretation, "算法") {
		dims = append(dims, "算法优化")
	}
	if containsAny(interpretation, "评估", "效果") {
		dims = append(dims, "效果评估")
	}
	if containsAny(interpretation, "用户", "体验") {
		dims = append(dims, "用户体验")
	}
	if containsAny(interpretation, "原理", "理论", "推导") {
		dims = append(dims, "机制与理论")
	}
	if containsAny(interpretation, "对比", "比较") {
		dims = append(dims, "方法对比")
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
	// Generic direction labels wrap the topic in UI copy. Keep that text out
	// of the bibliographic query (e.g. 围绕「graph neural networks」的理论研究).
	terms := interpretation
	if strings.HasPrefix(terms, "围绕「"+topic+"」的") {
		terms = topic
		if _, adjustment, ok := strings.Cut(interpretation, "；"); ok {
			terms += " " + adjustment
		}
	}
	kw, plan := localPlan(topic, interpretation, terms)
	return Card{
		ResearchInterest: topic, InterpretedQuestion: interpretation, ResearchIntentType: intent,
		KeyDimensions: dims, SuggestedKeywords: kw, Uncertainties: []string{uncertainty},
		SearchPlan:  plan,
		NextActions: []string{"确认实际检索词", "对照标题和摘要核对研究对象", "按需更换检索词"},
	}
}
