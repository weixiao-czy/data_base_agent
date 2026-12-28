package idea

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/weixiao-czy/data_base_agent/internal/audit"
	"github.com/weixiao-czy/data_base_agent/internal/planning"
	"github.com/weixiao-czy/data_base_agent/internal/prompts"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

type ReviewInput struct {
	Idea   string         `json:"idea"`
	Papers []search.Paper `json:"papers"`
}

type ReviewReport struct {
	Depth    string      `json:"depth,omitempty"`
	Panel    []PanelItem `json:"panel,omitempty"`
	Findings []Finding   `json:"findings"`
	Warning  string      `json:"warning"`
}

type Finding struct {
	audit.Verdict
	Proposal   audit.Verdict `json:"proposal"`
	Index      int           `json:"index"`
	Overlap    string        `json:"overlap"`
	Difference string        `json:"difference"`
	Hypothesis string        `json:"hypothesis"`
	Test       string        `json:"test"`
	Quote      string        `json:"quote"`
}

// Only these fields may cross the model boundary, even as search.Paper grows.
type abstract struct {
	Index    int    `json:"index"`
	Title    string `json:"title"`
	Abstract string `json:"abstract"`
}

// Suppress common absolute claims even when a real quote accompanies them.
// Verbatim matching cannot establish that an interpretation is correct.
var noveltyClaim = regexp.MustCompile(`(?i)首创|填补.{0,8}空白|首次提出|无人研究|从未有人|尚无研究|创新(性|度).{0,6}\d+\s*[%％分]|first (ever |in the world )?to|no prior (work|research)`)

// Review is an explicit model operation. Analyze never calls it, even when the
// desktop has a configured model. The caller must obtain consent before use.
func Review(ctx context.Context, input ReviewInput, llm *planning.Client) (ReviewReport, error) {
	return ReviewAtDepth(ctx, input, llm, "")
}

func ReviewAtDepth(ctx context.Context, input ReviewInput, llm *planning.Client, depth string) (ReviewReport, error) {
	if depth == "" {
		depth = "quick"
	}
	if depth != "quick" && depth != "deep" {
		return ReviewReport{}, errors.New("未知的评审模式")
	}
	if err := ctx.Err(); err != nil {
		return ReviewReport{}, err
	}
	if llm == nil || strings.TrimSpace(llm.APIKey) == "" {
		return ReviewReport{}, errors.New("请先在设置中配置模型 API Key")
	}
	idea := strings.TrimSpace(input.Idea)
	if idea == "" || utf8.RuneCountInString(idea) > 2000 || len(input.Papers) < 1 || len(input.Papers) > 5 {
		return ReviewReport{}, errors.New("请填写 1 到 2000 字的研究想法，并选择 1 到 5 篇有摘要的论文")
	}
	var docs []abstract
	for i, paper := range input.Papers {
		d := abstract{i + 1, strings.TrimSpace(paper.Title), strings.TrimSpace(paper.Abstract)}
		n := utf8.RuneCountInString(d.Abstract)
		if d.Title == "" || utf8.RuneCountInString(d.Title) > 1000 || n < 8 || n > 12000 {
			return ReviewReport{}, errors.New("每篇论文需有 1 到 1000 字的标题及 8 到 12000 字的摘要")
		}
		docs = append(docs, d)
	}
	payload, err := json.Marshal(struct {
		Idea   string     `json:"idea"`
		Papers []abstract `json:"papers"`
	}{idea, docs})
	if err != nil {
		return ReviewReport{}, err
	}
	raw, err := llm.JSON(ctx, prompts.Novelty, string(payload))
	if ctx.Err() != nil {
		return ReviewReport{}, ctx.Err()
	}
	if err != nil {
		return ReviewReport{}, err
	}
	result := verifiedReview(raw, docs)
	result.Depth = depth
	claims := make([]audit.Claim, 0, 2*len(result.Findings))
	for _, f := range result.Findings {
		quotes := []audit.Quote{{Index: f.Index, Quote: f.Quote}}
		claims = append(claims,
			audit.Claim{Text: "已有工作与可能差异：" + f.Overlap + "\n" + f.Difference, Quotes: quotes},
			audit.Claim{Kind: audit.Proposal, Text: "待验证假设：" + f.Hypothesis + "\n验证方案：" + f.Test, Quotes: quotes})
	}
	if depth == "deep" && len(result.Findings) > 0 {
		if llm.Progress != nil {
			llm.Progress("正在模拟同行评审与设计对照实验")
		}
		var extra []audit.Claim
		result.Panel, extra = simulateReview(ctx, llm, idea, result.Findings)
		if ctx.Err() != nil {
			return ReviewReport{}, ctx.Err()
		}
		if len(extra) == 0 {
			result.Warning += "深度评审未取得可核对的建议，仍保留逐篇分析。"
		}
		claims = append(claims, extra...)
	}
	verdicts, warning := audit.Check(ctx, llm, payload, claims)
	if ctx.Err() != nil {
		return ReviewReport{}, ctx.Err()
	}
	result.Warning += warning
	// A plausible percentage can look like a sourced acceptance criterion.
	// Keep the evidence, but withhold proposed cutoffs absent from the inputs.
	for i, item := range result.Panel {
		if unsupportedCutoff(item.Text, idea, claims[2*len(result.Findings)+i].Quotes) {
			verdicts[2*len(result.Findings)+i] = unsupportedVerdict
			result.Warning += "已隐藏含无出处数值门槛的评审建议。"
		}
	}
	filtered := result.Findings[:0]
	for i, f := range result.Findings {
		f.Verdict = verdicts[2*i]
		f.Proposal = verdicts[2*i+1]
		if unsupportedCutoff(f.Hypothesis+" "+f.Test, idea, claims[2*i+1].Quotes) {
			f.Proposal = unsupportedVerdict
		}
		if f.Proposal.Status == audit.Direct {
			f.Proposal.Status = audit.Inference
		}
		if f.Status == audit.Direct && (strings.Contains(f.Difference, "可能") || strings.Contains(f.Difference, "需核对")) {
			f.Status = audit.Inference
		}
		if f.Status == audit.Conflict {
			continue
		}
		if f.Status == audit.Insufficient {
			f.Overlap = "证据不足，请核对原文。"
			f.Difference = ""
		}
		if f.Proposal.Status == audit.Conflict || f.Proposal.Status == audit.Insufficient {
			f.Hypothesis, f.Test = "", ""
		}
		filtered = append(filtered, f)
	}
	result.Panel = filterPanel(result.Panel, verdicts[2*len(result.Findings):], filtered)
	result.Findings = filtered
	if depth == "deep" && len(result.Panel) == 0 && len(filtered) > 0 && !strings.Contains(result.Warning, "深度评审") {
		result.Warning += "深度评审建议未通过复核。"
	}
	return result, nil
}

func verifiedReview(raw string, docs []abstract) ReviewReport {
	result := ReviewReport{Findings: []Finding{}}
	var response struct {
		Findings []Finding `json:"findings"`
	}
	if strings.HasPrefix(raw, "```") && strings.HasSuffix(raw, "```") {
		_, block, _ := strings.Cut(raw, "\n")
		raw = strings.TrimSuffix(block, "```")
	}
	if len(raw) > 128<<10 || json.Unmarshal([]byte(raw), &response) != nil || len(response.Findings) > len(docs) {
		result.Warning = "模型回复格式异常，未展示分析。"
		return result
	}
	seen := map[int]bool{}
	for _, f := range response.Findings {
		if f.Index < 1 || f.Index > len(docs) || seen[f.Index] {
			continue
		}
		f.Quote = strings.TrimSpace(f.Quote)
		if n := utf8.RuneCountInString(f.Quote); n < 8 || n > 400 || !strings.Contains(docs[f.Index-1].Abstract, f.Quote) {
			continue
		}
		fields := []*string{&f.Overlap, &f.Difference, &f.Hypothesis, &f.Test}
		if slices.ContainsFunc(fields, func(s *string) bool {
			*s = strings.TrimSpace(*s)
			return *s == "" || utf8.RuneCountInString(*s) > 400 || noveltyClaim.MatchString(*s)
		}) {
			continue
		}
		result.Findings = append(result.Findings, f)
		seen[f.Index] = true
	}
	switch {
	case len(result.Findings) == 0:
		result.Warning = "没有可核对的摘要引句和完整分析，请补充资料后再试。"
	case len(result.Findings) < len(docs):
		result.Warning = "部分论文缺少可核对的完整分析。已核对引句出处，推论仍需复核。"
	}
	return result
}

// Only compare like units. For example, 5 percentage points is not 5%.
var cutoff = regexp.MustCompile(`(?:低于|高于|大于|小于|超过|至少|至多|达到|不足|少于|多于|小于等于|不及|增加|下降|提升|提高|降低|门槛|阈值|[<>≤≥]).{0,10}?(\d+(?:\.\d+)?\s*(?:个?百分点|[%％]|毫秒|秒|分钟|次|倍|元|美元)|0\.\d+)`)
var quantities = regexp.MustCompile(`\d+(?:\.\d+)?(?:个?百分点|%|毫秒|秒|分钟|次|倍|元|美元)?`)
var unsupportedVerdict = audit.Verdict{Status: audit.Insufficient, Reason: "数值门槛未见于想法或引句，请通过预实验另行确定。"}

func unsupportedCutoff(text, idea string, quotes []audit.Quote) bool {
	matches := cutoff.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return false
	}
	clean := strings.NewReplacer("％", "%", "个百分点", "百分点", " ", "", "\t", "", "\n", "")
	known := map[string]bool{}
	add := func(s string) {
		for _, q := range quantities.FindAllString(clean.Replace(s), -1) {
			known[q] = true
		}
	}
	add(idea)
	for _, q := range quotes {
		add(q.Quote)
	}
	for _, match := range matches {
		if !known[clean.Replace(match[1])] {
			return true
		}
	}
	return false
}
