package idea

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/weixiao-czy/data_base_agent/internal/audit"
	"github.com/weixiao-czy/data_base_agent/internal/planning"
	"github.com/weixiao-czy/data_base_agent/internal/prompts"
)

// Panel items reference the same locally verified quotes as the findings.
// The panel sees no generated assertions, metadata or unselected papers.
type PanelItem struct {
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	Indices []int  `json:"indices"`
	audit.Verdict
}

func simulateReview(ctx context.Context, llm *planning.Client, idea string, findings []Finding) ([]PanelItem, []audit.Claim) {
	var quotes []audit.Quote
	for _, f := range findings {
		quotes = append(quotes, audit.Quote{Index: f.Index, Quote: f.Quote})
	}
	data, _ := json.Marshal(map[string]any{"idea": idea, "quotes": quotes})
	raw, err := llm.JSON(ctx, prompts.Criticism+"\n"+prompts.Experiment, string(data))
	if err != nil {
		return nil, nil
	}
	return parsePanel(raw, quotes)
}

func parsePanel(raw string, quotes []audit.Quote) ([]PanelItem, []audit.Claim) {
	var in struct{ Items []PanelItem }
	raw = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(raw), "```json"), "```"))
	if len(raw) > 64<<10 || json.Unmarshal([]byte(raw), &in) != nil || len(in.Items) > 6 {
		return nil, nil
	}
	allowed := map[string]bool{"contribution": true, "gap": true, "objection": true, "feasibility": true, "experiment": true, "search": true}
	anchors := map[int]audit.Quote{}
	for _, q := range quotes {
		anchors[q.Index] = q
	}
	var items []PanelItem
	var claims []audit.Claim
	for _, item := range in.Items {
		item.Text = strings.TrimSpace(item.Text)
		if !allowed[item.Kind] || len(item.Indices) == 0 || len(item.Indices) > len(quotes) || item.Text == "" || utf8.RuneCountInString(item.Text) > 400 || noveltyClaim.MatchString(item.Text) {
			continue
		}
		claim := audit.Claim{Kind: audit.Guidance, Text: item.Kind + "：" + item.Text}
		if item.Kind == "experiment" {
			claim.Kind = audit.Proposal
		}
		seen := map[int]bool{}
		for _, id := range item.Indices {
			q, ok := anchors[id]
			if !ok || seen[id] {
				break
			}
			seen[id] = true
			claim.Quotes = append(claim.Quotes, q)
		}
		if len(claim.Quotes) != len(item.Indices) {
			continue
		}
		allowed[item.Kind] = false
		item.Verdict = audit.Verdict{}
		items = append(items, item)
		claims = append(claims, claim)
	}
	return items, claims
}

func filterPanel(items []PanelItem, verdicts []audit.Verdict, findings []Finding) []PanelItem {
	keep := map[int]bool{}
	for _, f := range findings {
		keep[f.Index] = true
	}
	out := items[:0]
next:
	for i, item := range items {
		for _, id := range item.Indices {
			if !keep[id] {
				continue next
			}
		}
		if verdicts[i].Status != audit.Inference {
			continue
		}
		item.Verdict = verdicts[i]
		out = append(out, item)
	}
	return out
}
