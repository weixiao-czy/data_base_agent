// Package reading builds single-paper and comparative reports from abstracts.
// It never retrieves full texts or follows links found in the supplied records.
package reading

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/weixiao-czy/data_base_agent/internal/audit"
	"github.com/weixiao-czy/data_base_agent/internal/planning"
	"github.com/weixiao-czy/data_base_agent/internal/prompts"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

type Report struct {
	Perspective string       `json:"perspective,omitempty"`
	Mode        string       `json:"mode"`
	Warning     string       `json:"warning"`
	Rows        []Row        `json:"rows"`
	Comparisons []Comparison `json:"comparisons"`
}

// Index is one-based and always refers to the original input order.
type Row struct {
	Index   int    `json:"index"`
	Title   string `json:"title"`
	Excerpt string `json:"excerpt"`
	Fields
}

// A missing or rejected claim is represented by null, not a negative finding.
type Fields struct {
	Insight     *Evidence `json:"insight,omitempty"`
	Next        *Evidence `json:"next,omitempty"`
	Objective   *Evidence `json:"objective"`
	Method      *Evidence `json:"method"`
	Data        *Evidence `json:"data"`
	Findings    *Evidence `json:"findings"`
	Limitations *Evidence `json:"limitations"`
	Answer      *Evidence `json:"answer"`
}

type Evidence struct {
	audit.Verdict
	Text  string `json:"text"`
	Quote string `json:"quote"`
}

type Comparison struct {
	audit.Verdict
	Text    string   `json:"text"`
	Sources []Source `json:"sources"`
}

type Source struct {
	Index int    `json:"index"`
	Quote string `json:"quote"`
}

// Explicit allowlist for model inputs. In particular, don't marshal search.Paper.
type document struct {
	Index    int    `json:"index"`
	Title    string `json:"title"`
	Abstract string `json:"abstract"`
}

func prepare(papers []search.Paper, question string) ([]document, Report, error) {
	if len(papers) < 1 || len(papers) > 6 {
		return nil, Report{}, errors.New("请选择 1 到 6 篇论文")
	}
	if utf8.RuneCountInString(question) > 1000 {
		return nil, Report{}, errors.New("解读问题不能超过 1000 个字符")
	}
	report := Report{Mode: "local", Comparisons: []Comparison{}}
	var docs []document
	for i, p := range papers {
		title := strings.TrimSpace(p.Title)
		abstract := strings.TrimSpace(p.Abstract)
		if title == "" || utf8.RuneCountInString(title) > 1000 || utf8.RuneCountInString(abstract) > 12000 {
			return nil, Report{}, errors.New("每篇论文需提供 1 到 1000 字的标题，摘要最多 12000 字")
		}
		// An abstract-free paper remains visible locally but cannot support claims.
		report.Rows = append(report.Rows, Row{Index: i + 1, Title: title, Excerpt: abstract})
		if abstract != "" {
			docs = append(docs, document{i + 1, title, abstract})
		}
	}
	return docs, report, nil
}

// Analyze defaults to local excerpts on model failure. Explicit cancellations
// propagate so a late result cannot replace the current desktop view.
func Analyze(ctx context.Context, papers []search.Paper, question string, useAI bool, client *planning.Client) (Report, error) {
	return AnalyzeAs(ctx, papers, question, useAI, client, "")
}

// AnalyzeAs keeps the model's role out of caller-controlled message content.
func AnalyzeAs(ctx context.Context, papers []search.Paper, question string, useAI bool, client *planning.Client, perspective string) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	if perspective == "" {
		perspective = "researcher"
	}
	role, ok := map[string]string{"beginner": prompts.Beginner, "researcher": prompts.Researcher, "reviewer": prompts.Reviewer}[perspective]
	if !ok {
		return Report{}, errors.New("未知的阅读视角")
	}
	question = strings.TrimSpace(question)
	docs, report, err := prepare(papers, question)
	if err != nil {
		return Report{}, err
	}
	switch {
	case len(docs) == 0:
		report.Warning = "所选论文没有摘要，未调用模型。"
	case !useAI:
		// No network activity, even with a configured key.
	case client == nil || strings.TrimSpace(client.APIKey) == "":
		report.Warning = "未配置模型 API Key，已显示本地摘要。"
	default:
		payload, err := json.Marshal(struct {
			Question string     `json:"question"`
			Papers   []document `json:"papers"`
		}{question, docs})
		if err != nil {
			return Report{}, err
		}
		reply, err := client.JSON(ctx, prompts.Matrix+"\n"+role, string(payload))
		if ctx.Err() != nil {
			return Report{}, ctx.Err()
		}
		if err != nil {
			report.Warning = "模型调用失败，已显示本地摘要。" + err.Error()
		} else {
			report.apply(reply, question != "")
			if report.Mode == "ai" {
				report.Perspective = perspective
			}
			report.audit(ctx, client, payload)
			if ctx.Err() != nil {
				return Report{}, ctx.Err()
			}
		}
	}
	return report, nil
}
