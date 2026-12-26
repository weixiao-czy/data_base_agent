package litmap

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	maptemplate "github.com/weixiao-czy/data_base_agent/src/litmap"
)

func (m *Map) HTML() string {
	// json.Marshal escapes HTML delimiters, including </script>. Replacing all
	// placeholders in one pass keeps literal "__DATA__" in a title harmless.
	payload, _ := json.Marshal(m)
	return strings.NewReplacer(
		"__TITLE__", html.EscapeString("文献地图 · "+m.Topic),
		"__TOPIC__", html.EscapeString(m.Topic),
		"__GEN__", html.EscapeString(m.GeneratedAt),
		"__DATA__", string(payload),
	).Replace(maptemplate.HTML)
}

var markdownEscapes = strings.NewReplacer(
	"\\", "\\\\", "\n", " ", "\r", " ", "|", "\\|", "[", "\\[", "]", "\\]", "*", "\\*", "_", "\\_", "`", "\\`", "<", "&lt;", ">", "&gt;",
)
var addressEscapes = strings.NewReplacer("(", "%28", ")", "%29", "|", "%7C", " ", "%20", "<", "%3C", ">", "%3E")

func (m *Map) Markdown() string {
	var out, table strings.Builder
	escape := markdownEscapes.Replace
	fmt.Fprintf(&out, "# 文献地图：%s\n\n> 生成时间 %s｜共 %d 篇文献、%d 个检索方向\n\n", escape(m.Topic), escape(m.GeneratedAt), m.Stats.TotalPapers, m.Stats.TotalTopics)
	out.WriteString("阅读顺序建议：先看「综述与奠基」建立全局，再按「核心方法 → 数据集与评测」定位技术路线，最后用「挑战与开放问题」找选题切入点。\n\n---\n\n")
	table.WriteString("\n---\n\n## 文献清单\n\n| # | 标题 | 年份 | 来源 | 所属分支 |\n|---|---|---|---|---|\n")
	idx := 0
	var walk func(Node)
	walk = func(n Node) {
		switch n.Kind {
		case "aspect":
			fmt.Fprintf(&out, "- **%s** （%d 篇）\n  _%s_\n", escape(n.Label), n.TotalPaperCount, escape(n.Note))
		case "topic":
			fmt.Fprintf(&out, "  - %s\n    `%s`\n", escape(n.Label), strings.ReplaceAll(escape(n.Query), "`", "'"))
		}
		for _, p := range n.Papers {
			idx++
			title := escape(p.Title)
			if p.URL != "" {
				title = "[" + title + "](" + addressEscapes.Replace(p.URL) + ")"
			}
			author := "佚名"
			if len(p.Authors) > 0 {
				author = escape(p.Authors[0])
			}
			if len(p.Authors) > 1 {
				author += " 等"
			}
			fmt.Fprintf(&out, "%s- %s — %s (%s)\n", strings.Repeat("  ", n.Depth), title, author, escape(p.Year))
			fmt.Fprintf(&table, "| %d | %s | %s | %s | %s |\n", idx, title, escape(p.Year), escape(p.Source), escape(n.Label))
		}
		for _, child := range n.Children {
			walk(child)
		}
	}
	walk(m.Root)
	return out.String() + table.String()
}
