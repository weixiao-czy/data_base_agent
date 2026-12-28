package planning

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func TestOfflineWorkflow(t *testing.T) {
	c := Client{}
	topic := "大模型辅助文献检索"
	first := c.Restate(t.Context(), topic)
	if first.Warning == "" || len(first.Options) != 3 || first.Options[0].Key != "1" || !strings.Contains(first.Options[0].Label, "交互") {
		t.Fatalf("offline restatement: %+v", first)
	}
	seen := map[string]bool{}
	history := []Entry{{"user", topic}}
	for round := 1; round <= 10; round++ {
		q := c.Probe(t.Context(), first.Options[0].Label, history, round, 10)
		if seen[q.Body] || q.Body == "" || len(q.Options) != 3 || q.Options[0].Key != "A" {
			t.Fatalf("round %d: %+v", round, q)
		}
		seen[q.Body] = true
		history = append(history, Entry{"agent", q.Body}, Entry{"user", "A"})
	}
	if q := c.Probe(t.Context(), topic, history, 11, 10); len(q.Options) != 0 || q.Body != "" {
		t.Fatal("round limit ignored")
	}
	history = append(history, Entry{"user", "跳过"})
	card, warning := c.Plan(t.Context(), topic, "LLM 检索 算法 评估", history)
	if warning == "" || !slices.Equal(card.KeyDimensions, []string{"算法优化", "效果评估"}) ||
		!slices.Equal(card.SearchPlan.SuggestedQueries, []string{"LLM 检索 算法", "LLM 算法"}) ||
		!strings.Contains(card.Uncertainties[0], "不够确定") || card.SuggestedKeywords.Variants[0] != "评估" {
		t.Fatalf("unexpected rule card: %+v", card)
	}
	card, _ = c.Plan(t.Context(), "retrieval augmented generation", "", nil)
	if card.SearchPlan.SuggestedQueries[0] != "retrieval augmented generation" {
		t.Fatal("missing topic fallback")
	}
}

func TestQuestionFormats(t *testing.T) {
	q := parseQuestion("【说明】目的\n[问题]选择哪个？\n[选项]\nA、算法\nB）系统\n（输入选项或直接补充）")
	if q.Body != "目的\n选择哪个？" || !slices.Equal(q.Options, []Option{{"A", "算法"}, {"B", "系统"}}) {
		t.Fatal(q)
	}
	for _, text := range []string{"问题\nA. x\na. y", "问题\n1. x\n2. y\n3. z\n4. a\n5. b"} {
		if len(parseQuestion(text).Options) > 0 {
			t.Fatal("ambiguous or oversized answer accepted")
		}
	}
}

func TestDirectionLabelIsNotAKeyword(t *testing.T) {
	c := Client{}
	topic := "graph neural networks"
	first := c.Restate(t.Context(), topic)
	card, _ := c.Plan(t.Context(), topic, first.Options[0].Label, nil)
	if got := card.SearchPlan.SuggestedQueries[0]; got != topic {
		t.Fatalf("wanted topic, got %q", got)
	}
}

const yamlCard = `
research_interest: 检索
interpreted_question: 如何检索
research_intent_type: 问题驱动
key_dimensions: [算法]
suggested_keywords:
  primary: [retrieval]
  variants: []
  adjacent_fields: []
uncertainties: []
search_plan:
  mode: 精准检索
  suggested_queries: [document retrieval]
next_actions: [确认]
`

func TestGateway(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Method != "POST" || r.Header.Get("Authorization") != "Bearer test-only" {
			t.Error("bad request")
		}
		var body struct {
			Model       string
			Messages    []Entry
			Temperature *float64
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Messages) != 2 || body.Model != "test-model" {
			t.Error("bad request payload")
			w.WriteHeader(400)
			return
		}
		prompt := body.Messages[1].Content
		var answer string
		switch calls.Add(1) {
		case 1:
			if body.Temperature == nil || !strings.Contains(prompt, "检索实验") {
				t.Error("missing topic or temperature")
			}
			http.Error(w, "unsupported temperature", 400)
			return
		case 2:
			if body.Temperature != nil {
				t.Error("temperature retained during retry")
			}
			answer = "[复述]\n你更接近哪个方向？\nA. **算法**\nB. 系统"
		case 3:
			if strings.Contains(prompt, "oldest-entry") || !strings.Contains(prompt, "last-entry") || !strings.Contains(prompt, "剩余机会：1 轮") {
				t.Error("incorrect probe context")
			}
			answer = "关键问题？\nA. 算法\nB. 系统"
		case 4:
			if !strings.Contains(prompt, "oldest-entry") || body.Temperature == nil || *body.Temperature != 0.5 {
				t.Error("incorrect card context")
			}
			answer = "以下为结果\n\x60\x60\x60yaml" + yamlCard + "\x60\x60\x60"
		case 5:
			answer = strings.Replace(yamlCard, "[document retrieval]", "[]", 1)
		default:
			t.Error("unexpected extra request")
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": Entry{"assistant", answer}}}})
	}))
	defer server.Close()
	c := Client{APIKey: "test-only", Model: "test-model", BaseURL: server.URL + "/v1/"}
	first := c.Restate(t.Context(), "检索实验")
	if first.Warning != "" || first.Options[0] != (Option{"1", "算法"}) {
		t.Fatal(first)
	}
	history := []Entry{{"user", "oldest-entry"}, {}, {}, {}, {}, {}, {"user", "last-entry"}}
	q := c.Probe(t.Context(), "检索", history, 2, 3)
	if q.Warning != "" || q.Options[0].Key != "A" {
		t.Fatal(q)
	}
	card, warn := c.Plan(t.Context(), "检索", "检索", history)
	if warn != "" || card.SearchPlan.SuggestedQueries[0] != "document retrieval" {
		t.Fatal(card, warn)
	}
	card, warn = c.Plan(t.Context(), "检索", "检索", history)
	if warn == "" || card.SearchPlan.SuggestedQueries[0] != "检索" {
		t.Fatal("empty query was not rejected")
	}
}

func TestGatewayErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "sensitive "+r.Header.Get("Authorization"), 401)
	}))
	defer server.Close()
	c := Client{APIKey: "test-only", BaseURL: server.URL}
	q := c.Restate(t.Context(), "test")
	if !strings.Contains(q.Warning, "鉴权") || strings.Contains(q.Warning, c.APIKey) || strings.Contains(q.Warning, "sensitive") {
		t.Error("unsafe error")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.Chat(ctx, "", ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	c.BaseURL = "http://remote.example/v1"
	if _, err := c.endpoint(); err == nil {
		t.Error("insecure endpoint allowed")
	}
}

func TestOfflineTopicIsNotReplacedByALens(t *testing.T) {
	c := Client{}
	focus := "机制原理与理论分析（多头注意力的数学推导、参数作用、与单头注意力的对比）"
	for _, x := range []struct{ topic, focus, want string }{
		{"我想研究多头注意力机制", focus, "multi-head attention single-head"},
		{"我想研究多头注意力机制", c.Restate(t.Context(), "我想研究多头注意力机制").Options[0].Label, "multi-head attention single-head"},
		{"检索增强生成", "应用实践", "retrieval augmented generation"},
		{"我想研究图神经网络", "理论分析", "graph neural networks theoretical analysis"},
		{"我想研究催化剂失活", "机制原理与理论分析（影响参数）", "催化剂失活"},
	} {
		card, warn := c.Plan(t.Context(), x.topic, x.focus, nil)
		if warn == "" || card.SearchPlan.SuggestedQueries[0] != x.want {
			t.Fatal(card, warn)
		}
	}
}

func TestModelPlanKeepsRecognizedTopic(t *testing.T) {
	for _, candidate := range []string{"[theoretical analysis, multi-head attention expressivity]", "[theoretical analysis]"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			answer := strings.Replace(yamlCard, "[document retrieval]", candidate, 1)
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": Entry{"assistant", answer}}}})
		}))
		client := Client{APIKey: "test-only", BaseURL: server.URL}
		card, warn := client.Plan(t.Context(), "多头注意力机制", "多头注意力的数学推导", nil)
		server.Close()
		if warn != "" || !strings.HasPrefix(card.SearchPlan.SuggestedQueries[0], "multi-head attention") {
			t.Fatal(card, warn)
		}
	}
}
