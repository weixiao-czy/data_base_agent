package planning

import (
	"slices"
	"strings"
	"testing"
)

func TestCrossDisciplinaryPlans(t *testing.T) {
	for _, tt := range []struct{ topic, query string }{
		{"请帮我查找气候变化对生物多样性的影响", "climate change biodiversity"},
		{"水稻耐盐性", "rice salt tolerance"},
		{"非物质文化遗产数字化", "intangible cultural heritage digitization"},
		{"我想研究二型糖尿病与生活质量", "type 2 diabetes quality of life"},
		{"最低工资与就业", "minimum wage employment"},
		{"大学生的学习动机", "college students learning motivation"},
		{"我想了解宋代石窟造像的相关文献", "宋代石窟造像"},
		{"我想研究气候变化下的滇西北冰湖", "气候变化下的滇西北冰湖"},
		{"我想研究minimum wage regional labor market dynamics", "minimum wage regional labor market dynamics"},
		{"不同浓度盐胁迫下水稻幼苗生长的时空变化及其与叶绿素荧光参数之间的关系和影响因素的多年观测与定量分析", ""},
	} {
		if tt.query == "" {
			tt.query = tt.topic
		}
		card, _ := (&Client{}).Plan(t.Context(), tt.topic, "围绕「"+tt.topic+"」的理论研究", nil)
		if got := card.SearchPlan.SuggestedQueries[0]; got != tt.query {
			t.Errorf("%s: got %s, want %s", tt.topic, got, tt.query)
		}
	}
}
func TestModelPlanMultipleSubjects(t *testing.T) {
	topic := "偏头痛与睡眠质量"
	q := SearchPlan{SuggestedQueries: []string{"migraine treatment", "sleep quality migraine"}}
	prioritizeSubject(&q, topic, topic)
	if q.SuggestedQueries[0] != "sleep quality migraine" {
		t.Fatal(q)
	}
	q.SuggestedQueries = []string{"sleep quality"}
	prioritizeSubject(&q, topic+"未公开实验", topic)
	if !slices.Contains(q.SuggestedQueries, "migraine sleep quality") || strings.Contains(q.SuggestedQueries[0], "未公开") {
		t.Fatal(q)
	}
}
