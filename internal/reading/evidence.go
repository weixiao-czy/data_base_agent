package reading

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// The model cannot set the mode, warning, paper title, or excerpt.
type response struct {
	Rows []struct {
		Index int `json:"index"`
		Fields
	} `json:"rows"`
	Comparisons []Comparison `json:"comparisons"`
}

// Verify textual provenance only. Whether the quote entails the interpretation
// remains a judgment for the reader, so each quote travels with its claim.
func matches(abstract, quote string) bool {
	n := utf8.RuneCountInString(quote)
	return n >= 8 && n <= 400 && strings.Contains(abstract, quote)
}

func validText(s string) bool {
	return s != "" && utf8.RuneCountInString(s) <= 300
}

func (r *Report) validComparison(c *Comparison) bool {
	c.Text = strings.TrimSpace(c.Text)
	if !validText(c.Text) || len(c.Sources) < 2 || len(c.Sources) > len(r.Rows) {
		return false
	}
	seen := map[string]bool{}
	for i, source := range c.Sources {
		if source.Index < 1 || source.Index > len(r.Rows) {
			return false
		}
		abstract := r.Rows[source.Index-1].Excerpt
		quote := strings.TrimSpace(source.Quote)
		if seen[abstract] || !matches(abstract, quote) {
			return false
		}
		c.Sources[i].Quote = quote
		seen[abstract] = true
	}
	return true
}

func (r *Report) apply(raw string, asked bool) {
	var result response
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "```") && strings.HasSuffix(raw, "```") {
		_, block, _ := strings.Cut(raw, "\n")
		raw = strings.TrimSuffix(block, "```")
	}
	if len(raw) > 256<<10 || json.Unmarshal([]byte(raw), &result) != nil ||
		len(result.Rows) > len(r.Rows) || len(result.Comparisons) > 4 {
		r.Warning = "模型返回格式异常，已显示本地摘要。"
		return
	}

	rejected := false
	seen := map[int]bool{}
	for _, row := range result.Rows {
		if row.Index < 1 || row.Index > len(r.Rows) || seen[row.Index] {
			rejected = true
			continue
		}
		seen[row.Index] = true
		dst := &r.Rows[row.Index-1]
		f := row.Fields
		if !asked {
			f.Answer = nil
		}
		for _, cell := range []**Evidence{&f.Objective, &f.Method, &f.Data, &f.Findings, &f.Limitations, &f.Answer, &f.Insight, &f.Next} {
			if *cell == nil {
				continue
			}
			e := *cell
			e.Text = strings.TrimSpace(e.Text)
			e.Quote = strings.TrimSpace(e.Quote)
			if !validText(e.Text) || !matches(dst.Excerpt, e.Quote) {
				*cell = nil
				rejected = true
				continue
			}
			r.Mode = "ai"
		}
		dst.Fields = f
	}

	for _, comparison := range result.Comparisons {
		if !r.validComparison(&comparison) {
			rejected = true
			continue
		}
		r.Comparisons = append(r.Comparisons, comparison)
		r.Mode = "ai"
	}
	switch {
	case r.Mode == "local":
		r.Warning = "模型未提供可核对的摘要引句，已显示本地摘要。"
	case rejected:
		r.Warning = "部分内容的论文编号或摘要引句未通过核对，已隐藏。"
	}
}
