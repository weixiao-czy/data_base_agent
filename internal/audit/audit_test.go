package audit

import "testing"

func TestIncompleteVerdicts(t *testing.T) {
	claims := []Claim{{Text: "first"}, {Text: "second"}}
	first := `{"id":1,"status":"direct","reason":"verified"}`
	for _, input := range []string{"broken", `{"verdicts":[` + first + "," + first + `]}`, `{"verdicts":[` + first + `]}`} {
		got, warn := parse(input, claims)
		if warn == "" || len(got) != 2 || got[1].Status != Insufficient {
			t.Fatal(input, got, warn)
		}
		if input == `{"verdicts":[`+first+","+first+`]}` && got[0].Status != Insufficient {
			t.Fatal("accepted duplicate")
		}
	}
}
func TestConservativeReview(t *testing.T) {
	for _, text := range []string{"成本可能较低", "若其摘要未提及生成后核验则假设成立"} {
		v := guard(Claim{Text: text, Quotes: []Quote{{Quote: "adaptive retrieval"}}}, Verdict{Status: Direct})
		if v.Status != Insufficient {
			t.Fatal(v)
		}
	}
}

func TestWholeReportAndChronology(t *testing.T) {
	claims := []Claim{{Text: "先取得文档"}, {Kind: Guidance, Text: "这一点值得验证"}}
	raw := `{"verdicts":[{"id":2,"status":"direct","reason":"原句"},{"id":1,"status":"direct","reason":"原句"}],"conflicts":[1]}`
	got, warn := parse(raw, claims)
	if warn == "" || got[0].Status != Conflict || got[1].Status != Inference {
		t.Fatal(got, warn)
	}
	claim := Claim{Kind: Proposal, Text: "原方法的检索前整体质量评估不够细", Quotes: []Quote{{Quote: "assess the overall quality of retrieved documents"}}}
	if guard(claim, Verdict{Status: Direct}).Status != Conflict {
		t.Fatal("accepted inverted order")
	}
	claim.Text = "在补检前对已检索文档打分"
	if guard(claim, Verdict{Status: Direct}).Status != Inference {
		t.Fatal("confused separate rounds")
	}
}

func TestMatchingEndpoints(t *testing.T) {
	c := Claim{Text: "两者都声称提升事实性", Quotes: []Quote{{Index: 1, Quote: "improved factuality"}, {Index: 2, Quote: "improved performance"}}}
	if guard(c, Verdict{Status: Direct}).Status != Insufficient {
		t.Fatal("generic performance treated as factuality")
	}
	c.Quotes[1].Quote = "higher factual accuracy"
	if guard(c, Verdict{Status: Direct}).Status != Direct {
		t.Fatal("rejected two explicit endpoints")
	}
}
