package idea

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/weixiao-czy/data_base_agent/internal/audit"
	"github.com/weixiao-czy/data_base_agent/internal/planning"
	"github.com/weixiao-czy/data_base_agent/internal/search"
)

func TestPanelAnchors(t *testing.T) {
	items, claims := parsePanel(`{"items":[
 {"kind":"gap","text":"check design","indices":[2]},
 {"kind":"experiment","text":"control","indices":[2,2]},
 {"kind":"search","text":"bad","indices":[1]},
 {"kind":"objection","text":"无人研究","indices":[2]},
 {"kind":"unknown","text":"bad","indices":[2]},
 {"kind":"gap","text":"duplicate","indices":[2]}]}`, []audit.Quote{{Index: 2, Quote: "study design"}})
	if len(items) != 1 || len(claims) != 1 || claims[0].Quotes[0].Index != 2 {
		t.Fatal(items)
	}
	if got := filterPanel(items, []audit.Verdict{{Status: audit.Inference}}, nil); len(got) != 0 {
		t.Fatal("orphan anchor")
	}
}
func TestDeepReview(t *testing.T) {
	input := ReviewInput{Idea: "compare designs", Papers: []search.Paper{{Title: "A", Abstract: "Students received two lessons. Private remainder.", DOI: "private-doi"}}}
	for _, broken := range []bool{false, true} {
		requests := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests++
			var b struct{ Messages []planning.Entry }
			json.NewDecoder(r.Body).Decode(&b)
			user := b.Messages[1].Content
			if strings.Contains(user, "private-doi") {
				t.Error("unexpected metadata")
			}
			var raw string
			switch requests {
			case 1:
				raw = `{"findings":[{"index":1,"overlap":"课程","difference":"课时","hypothesis":"分组提高得分","test":"随机分组比较得分","quote":"Students received two lessons."}]}`
			case 2:
				if strings.Contains(user, "Private remainder") || strings.Contains(user, "分组提高得分") {
					t.Error("unexpected panel input")
				}
				raw = `{"items":[{"kind":"objection","text":"需控制时长","indices":[1]}]}`
				if broken {
					raw = "invalid"
				}
			case 3:
				raw = `{"verdicts":[{"id":1,"status":"direct","reason":"课时"},{"id":2,"status":"inference","reason":"假设"}`
				if !broken {
					raw += `,{"id":3,"status":"inference","reason":"混杂因素"}`
				}
				raw += `]}`
			default:
				t.Error("unexpected request")
			}
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": planning.Entry{Content: raw}}}})
		}))
		client := &planning.Client{APIKey: "test-only", BaseURL: server.URL}
		if _, err := ReviewAtDepth(t.Context(), input, client, "bad"); err == nil {
			t.Error("invalid mode")
		}
		got, err := ReviewAtDepth(t.Context(), input, client, "deep")
		server.Close()
		if err != nil || requests != 3 || len(got.Findings) != 1 || got.Depth != "deep" || (!broken && len(got.Panel) != 1) || (broken && (len(got.Panel) != 0 || got.Warning == "")) {
			t.Fatal(got, err)
		}
	}
}

func TestUnsupportedCutoff(t *testing.T) {
	quotes := []audit.Quote{{Index: 1, Quote: "Latency decreased by 20%."}}
	for _, x := range []struct {
		text string
		bad  bool
	}{
		{"提升低于 5 个百分点或总检索次数增加超过 20%", true},
		{"若提高 5％", true},
		{"若成本超过20%", false},
		{"至少提升5个百分点", true},
		{"若低于 0.75", true},
		{"若低于预先约定的门槛", false},
	} {
		if unsupportedCutoff(x.text, "最小提升是15个百分点", quotes) != x.bad {
			t.Error(x.text)
		}
	}
}
