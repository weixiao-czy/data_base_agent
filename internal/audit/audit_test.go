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
