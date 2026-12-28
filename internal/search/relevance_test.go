package search

import "testing"

func TestCoverageAcrossDisciplines(t *testing.T) {
	for _, tt := range []struct{ query, good, abstract, bad string }{
		{"宋代石窟造像", "北宋晚期宋代石窟造像专题", "", "宋代纺织史"},
		{"河口沉积物输运", "长江河口沉积物输运的变化", "", "沉积岩的地质年代"},
		{"coastal erosion", "Priorities in coastal planning", "Methods to prevent erosion.", "Coastal tourism"},
		{"glacier retreat sediment flux", "Sediment fluxes during glacier retreat", "", "Glacier retreat projections"},
		{"rice salt tolerance", "盐耐性研究", "水稻", "Rice yield distribution"},
		{"偏头痛与睡眠质量", "睡眠质量的变化", "migraine patients", "Postoperative sleep quality"},
		{"employment minimum wage", "Minimum wages and employment", "", "Income and employment"},
		{"graph neural networks wetlands", "Wetlands and GNNs", "", "Graph neural networks for traffic"},
		{"儿童 工作记忆", "Working memory in children", "", "Children and reading"},
		{"plate tectonics", "Plate tectonics", "", "Plates for orthopedics"},
		{"城市热岛与绿地", "Green spaces and the urban heat island effect", "", "绿地景观规划"},
	} {
		got := rank(tt.query, []batch{{papers: []Paper{{Title: tt.bad}, {Title: tt.good, Abstract: tt.abstract}}}}, 5)
		if len(got) != 1 || got[0].Title != tt.good {
			t.Errorf("%s: %+v", tt.query, got)
		}
	}
}
func TestIdentifierLookup(t *testing.T) {
	p := Paper{Title: "An unrelated title", DOI: "10.1234/abc", URL: "https://arxiv.org/abs/1234.5678"}
	for _, q := range []string{"doi:10.1234/abc", "arXiv:1234.5678", p.URL} {
		if len(rank(q, []batch{{papers: []Paper{p}}}, 5)) != 1 {
			t.Error(q)
		}
	}
}
