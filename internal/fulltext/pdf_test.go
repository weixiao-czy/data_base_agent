package fulltext

import (
	"context"
	"encoding/json"
	"github.com/weixiao-czy/data_base_agent/internal/planning"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestPreviewAndAsk(t *testing.T) {
	pages := []string{strings.Repeat("private ", 2500), "The intervention reached 120 students in two schools." + strings.Repeat(" survey", 500)}
	sel, err := Preview(pages, "students")
	if err != nil || len(sel.Pages) != 1 || sel.Pages[0] != 2 {
		t.Fatal(sel, err)
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b struct{ Messages []planning.Entry }
		json.NewDecoder(r.Body).Decode(&b)
		if strings.Contains(b.Messages[1].Content, "private") {
			t.Error("other page sent")
		}
		reply := `{"findings":[{"id":1,"answer":"120人"},{"id":999,"answer":"伪造"}]}`
		if strings.Contains(b.Messages[1].Content, "claims") {
			reply = `{"verdicts":[{"id":1,"status":"direct","reason":"样本量"}]}`
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": planning.Entry{Content: reply}}}})
	}))
	defer s.Close()
	c := &planning.Client{APIKey: "test-only", BaseURL: s.URL}
	if _, err := Ask(context.Background(), pages, "students", false, c); err == nil {
		t.Fatal("missing consent accepted")
	}
	r, err := Ask(t.Context(), pages, "students", true, c)
	if err != nil || len(r.Findings) != 1 || r.Findings[0].Page != 2 || r.Findings[0].Status != "direct" {
		t.Fatal(r, err)
	}
}
func TestPDFFile(t *testing.T) {
	path := os.Getenv("TEST_PDF")
	if path == "" {
		t.Skip("supply text PDF")
	}
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(len(d.Pages), d.Warning)
	t.Log(string([]rune(d.Pages[0])[:min(240, len([]rune(d.Pages[0])))]))
	s, err := Preview(d.Pages, "Self-RAG training data critic retrieval")
	t.Log(s, err)
}

func TestPassagesPreserveText(t *testing.T) {
	text := strings.Repeat("全文检索。", 102)
	var got string
	for _, span := range passages([]string{"skip", text}, []int{2}) {
		if span.Page != 2 || len([]rune(span.Text)) > 400 {
			t.Fatal(span)
		}
		got += span.Text
	}
	if got != text || normalize("conﬁgu-\nration  sample") != "configuration sample" {
		t.Fatal("text changed")
	}
}
