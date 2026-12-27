package planning

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/weixiao-czy/data_base_agent/internal/planning/prompts"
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
	prompt := prompts.PlanCard + fmt.Sprintf("\n\n---\n\n用户原始输入：%s\n确认的研究方向：%s\n对话轮次：%d 轮\n对话历史：\n%s\n\n请输出 YAML 格式的需求翻译卡：", topic, interpretation, rounds, historyText(history))
	answer, err := c.chat(ctx, "你是一个文献检索辅助助手，生成结构化的需求翻译卡。", prompt, 0.5)
	if err == nil {
		if card, ok := parseCard(answer); ok {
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
	runes := []rune(text)
	plan.SuggestedQueries = append(plan.SuggestedQueries, string(runes[:min(20, len(runes))])+" research")
	return plan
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
	if len(dims) == 0 {
		dims = []string{"理论研究", "实践应用"}
	}
	uncertainty := "研究方向已初步明确，可在检索过程中进一步细化"
	for _, e := range history {
		if containsAny(e.Content, "不知道", "跳过") || strings.EqualFold(e.Content, "skip") {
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
	kw := keywords(terms)
	return Card{
		ResearchInterest: topic, InterpretedQuestion: interpretation, ResearchIntentType: intent,
		KeyDimensions: dims, SuggestedKeywords: kw, Uncertainties: []string{uncertainty},
		SearchPlan:  queries(terms, kw.Primary),
		NextActions: []string{"调用 SciMaster 检索", "导出到 Zotero/EndNote", "继续细化关键词"},
	}
}
