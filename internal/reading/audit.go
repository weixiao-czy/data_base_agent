package reading

import (
	"context"

	"github.com/weixiao-czy/data_base_agent/internal/audit"
	"github.com/weixiao-czy/data_base_agent/internal/planning"
)

func (r *Report) audit(ctx context.Context, client *planning.Client, input []byte) {
	var claims []audit.Claim
	var cells []**Evidence
	for i := range r.Rows {
		row := &r.Rows[i]
		for _, ptr := range []**Evidence{&row.Objective, &row.Method, &row.Data, &row.Findings, &row.Limitations, &row.Answer, &row.Insight, &row.Next} {
			if *ptr == nil {
				continue
			}
			cells = append(cells, ptr)
			kind := ""
			if ptr == &row.Insight || ptr == &row.Next {
				kind = audit.Guidance
			}
			claims = append(claims, audit.Claim{Kind: kind, Text: (*ptr).Text, Quotes: []audit.Quote{{Index: row.Index, Quote: (*ptr).Quote}}})
		}
	}
	for _, c := range r.Comparisons {
		claim := audit.Claim{Text: c.Text}
		for _, s := range c.Sources {
			claim.Quotes = append(claim.Quotes, audit.Quote(s))
		}
		claims = append(claims, claim)
	}
	verdicts, warning := audit.Check(ctx, client, input, claims)
	r.Warning += warning
	const insufficient = "证据不足，无法据此得出结论。"
	for i, ptr := range cells {
		verdict := verdicts[i]
		if verdict.Status == audit.Conflict {
			*ptr = nil
			continue
		}
		(*ptr).Verdict = verdict
		if verdict.Status == audit.Insufficient {
			(*ptr).Text = insufficient
		}
	}
	filtered := r.Comparisons[:0]
	for i, c := range r.Comparisons {
		c.Verdict = verdicts[len(cells)+i]
		if c.Status == audit.Conflict {
			continue
		}
		if c.Status == audit.Insufficient {
			c.Text = insufficient
		}
		filtered = append(filtered, c)
	}
	r.Comparisons = filtered
}
