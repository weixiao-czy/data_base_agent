// Package audit independently checks whether verified quotations support a claim.
// It never accepts new claims, replacement quotes or new paper identifiers.
package audit

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/weixiao-czy/data_base_agent/internal/planning"
	"github.com/weixiao-czy/data_base_agent/internal/prompts"
)

const (
	Proposal = "proposal"
	Guidance = "guidance"
)

type Claim struct {
	Kind   string  `json:"kind,omitempty"`
	ID     int     `json:"id"`
	Text   string  `json:"text"`
	Quotes []Quote `json:"quotes"`
}

type Quote struct {
	Index int    `json:"index"`
	Quote string `json:"quote"`
}

type Verdict struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

const (
	Direct       = "direct"
	Inference    = "inference"
	Insufficient = "insufficient"
	Conflict     = "conflict"
)

// Check starts a separate model conversation using the original, already
// allowlisted model input. A failed audit never upgrades unreviewed content.
func Check(ctx context.Context, client *planning.Client, input []byte, claims []Claim) ([]Verdict, string) {
	if len(claims) == 0 {
		return nil, ""
	}
	if client.Progress != nil {
		client.Progress("正在核查原句、方法时序与全文一致性")
	}
	for i := range claims {
		claims[i].ID = i + 1
	}
	var payload map[string]json.RawMessage
	if json.Unmarshal(input, &payload) != nil || payload == nil {
		return unavailable(len(claims))
	}
	payload["claims"], _ = json.Marshal(claims)
	request, _ := json.Marshal(payload)
	instructions := prompts.Verification
	if _, ok := payload["idea"]; ok {
		instructions += "\n" + prompts.ProposalReview
	}
	raw, err := client.JSON(ctx, instructions, string(request))
	if err != nil {
		return unavailable(len(claims))
	}
	return parse(raw, claims)
}

func unavailable(n int) ([]Verdict, string) {
	result := make([]Verdict, n)
	for i := range result {
		result[i] = Verdict{Insufficient, "二次审查未完成，请核对原文。"}
	}
	return result, "二次审查未完成，已隐藏未核实的解读，保留原文引句。"
}

var reversedEvaluation = regexp.MustCompile(`(首次检索前|(?:^|[^次轮再重补新])检索之前|(?:^|[^次轮再重补新])检索前)(就|的|进行|实现|先|对|整体|文档|质量|已检索|结果|相关性|先做|一次|\s){0,6}(评估|评价|打分|评分)`)
var retrievedEvidence = regexp.MustCompile(`(?i)(quality of (the )?retrieved (documents|passages)|evaluate[s]? (the )?retrieved (documents|passages)|已检索(到)?的文档)`)
var absence = regexp.MustCompile(`(?i)(未提及|未提到|未报告|没有提及|未描述|不提及|未涉及).{0,22}(假设成立|则成立|可判定|说明未|表明未|证明未|证明没有|支持假设|假设得到支持)`)
var costClaim = regexp.MustCompile(`(?i)(成本|开销|费用|耗时|延迟|cost|latency).{0,8}(高|低|少|小|便宜|下降|增加|降低|节省|lower|higher)|(降低|节省|减少|提高|lower|higher).{0,6}(成本|开销|耗时|延迟|cost|latency)`)
var costData = regexp.MustCompile(`(?i)成本|开销|耗时|延迟|费用|cost|latency|runtime|run time|inference time|throughput|flops`)

// A generic performance gain cannot establish a shared gain in a
// particular endpoint. Check each source, not the concatenated quotes.
var sharedGain = regexp.MustCompile(`(?:两者|两篇|双方|二者|均|都).{0,16}(?:提高|提升|改善|增强|优于)`)
var endpoints = []struct{ name, evidence *regexp.Regexp }{
	{regexp.MustCompile(`事实性|事实准确`), regexp.MustCompile(`(?i)factual|fact[- ]checking|事实性|事实准确`)},
	{regexp.MustCompile(`引用准确|引用正确`), regexp.MustCompile(`(?i)citation (accuracy|correctness|precision)|引用准确|引用正确`)},
}

func guard(c Claim, v Verdict) Verdict {
	if v.Status == Conflict || v.Status == Insufficient {
		return v
	}
	if absence.MatchString(c.Text) {
		return Verdict{Insufficient, "摘要未提及不能证明论文未做，需查全文。"}
	}
	// An evaluation of already retrieved material cannot precede that same retrieval.
	if reversedEvaluation.MatchString(c.Text) {
		for _, q := range c.Quotes {
			if retrievedEvidence.MatchString(q.Quote) {
				return Verdict{Conflict, "评估使用已检索的材料，请核对检索轮次。"}
			}
		}
	}
	if c.Kind == Proposal || c.Kind == Guidance {
		v.Status = Inference
		return v
	}
	if len(c.Quotes) > 1 && sharedGain.MatchString(c.Text) {
		for _, ep := range endpoints {
			if !ep.name.MatchString(c.Text) {
				continue
			}
			for _, q := range c.Quotes {
				if !ep.evidence.MatchString(q.Quote) {
					return Verdict{Insufficient, "并非每条引句都报告了这一具体指标。"}
				}
			}
		}
	}
	// Apply quantitative guards to reported results, not proposed experiments.
	if costClaim.MatchString(c.Text) {
		for _, q := range c.Quotes {
			if !costData.MatchString(q.Quote) {
				return Verdict{Insufficient, "引句缺少可比较的成本或耗时数据。"}
			}
		}
	}
	return v
}

func parse(raw string, claims []Claim) ([]Verdict, string) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") && strings.HasSuffix(raw, "```") {
		_, body, _ := strings.Cut(raw, "\n")
		raw = strings.TrimSuffix(body, "```")
	}
	var response struct {
		Conflicts []int `json:"conflicts"`
		Verdicts  []struct {
			ID int `json:"id"`
			Verdict
		} `json:"verdicts"`
	}
	if len(raw) > 128<<10 || json.Unmarshal([]byte(raw), &response) != nil || len(response.Verdicts) > len(claims) {
		return unavailable(len(claims))
	}
	result, warning := unavailable(len(claims))
	seen := map[int]bool{}
	for _, r := range response.Verdicts {
		if r.ID < 1 || r.ID > len(claims) || seen[r.ID] {
			return unavailable(len(claims))
		}
		r.Reason = strings.TrimSpace(r.Reason)
		if r.Reason == "" || utf8.RuneCountInString(r.Reason) > 120 {
			return unavailable(len(claims))
		}
		switch r.Status {
		case Direct, Inference, Insufficient, Conflict:
		default:
			return unavailable(len(claims))
		}
		seen[r.ID] = true
		result[r.ID-1] = guard(claims[r.ID-1], r.Verdict)
	}
	if len(seen) == len(claims) {
		warning = ""
	}
	// Conflicts may only suppress material, never promote an unsupported claim.
	for _, id := range response.Conflicts {
		if id < 1 || id > len(result) || !seen[id] {
			return unavailable(len(claims))
		}
		result[id-1] = Verdict{Conflict, "报告中存在相互排斥的陈述。"}
	}
	for _, v := range result {
		if v.Status == Conflict {
			warning += "与原文或其他段落矛盾的结论已移除。"
			break
		}
	}
	return result, warning
}
