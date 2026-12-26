"""Plain text downloads. Keep the CLI and desktop punctuation and headers."""
from datetime import datetime
from pathlib import Path


def _header(title):
    return ["=" * 60, title, "=" * 60, ""]


def _now():
    return datetime.now().strftime("%Y-%m-%d %H:%M:%S")


def plan_text(card, *, cli=False):
    sep = ": " if cli else "："
    lines = _header("需求翻译卡") + [f"生成时间{sep}{_now()}", ""]
    for label, field in (("研究兴趣", "research_interest"), ("解读问题", "interpreted_question"),
                         ("研究类型", "research_intent_type")):
        lines.append(label + sep + card.get(field, ""))
    lines.extend(["", "关键维度:"])
    lines.extend(f"  - {d}" for d in card.get("key_dimensions", []))
    lines.extend(["", "建议关键词:"])
    keywords = card.get("suggested_keywords", {})
    for label, field in (("主要", "primary"), ("变体", "variants"), ("相邻领域", "adjacent_fields")):
        lines.append(f"  {label}{sep}" + ", ".join(keywords.get(field, [])))
    lines.extend(["", "不确定性:"])
    lines.extend(f"  - {u}" for u in card.get("uncertainties", []))
    plan = card.get("search_plan", {})
    lines.extend(["", "检索计划:", f"  模式{sep}{plan.get('mode', '')}", "  建议查询:"])
    lines.extend(f"    - {q}" for q in plan.get("suggested_queries", []))
    lines.extend(["", "下一步行动:"])
    lines.extend(f"  - {action}" for action in card.get("next_actions", []))
    if cli:
        lines.extend(["", "=" * 60])
    return "\n".join(lines) + "\n"


def results_text(results, *, cli=False, queries=None):
    sep = ": " if cli else "："
    lines = _header("检索结果")
    if cli:
        lines.extend([f"生成时间: {_now()}", f"检索结果数量: {len(results)} 篇", ""])
        if queries is not None:
            lines.extend(["检索查询:", *(f"  - {q}" for q in queries), ""])
        lines.extend(["-" * 60, ""])
    else:
        lines.extend([f"导出时间：{_now()}", f"结果数量：{len(results)} 篇", ""])
    for i, paper in enumerate(results, 1):
        lines.extend([f"[{i}] {paper.get('title', '无标题')}", ""])
        if paper.get("authors"):
            lines.append("作者" + sep + ", ".join(paper["authors"]))
        for label, key in (("年份", "year"), ("发表", "venue"), ("DOI", "doi"), ("链接", "url")):
            if paper.get(key):
                lines.append(f"{label}{': ' if key == 'doi' else sep}{paper[key]}")
        lines.extend(["", f"摘要{sep}{paper.get('abstract', '无摘要')}"])
        if paper.get("bibtex"):
            lines.extend(["", "BibTeX:", paper["bibtex"]])
        lines.extend(["", "-" * 60, ""])
    if cli:
        lines.append("=" * 60)
    return "\n".join(lines) + "\n"


def save_cli(prefix, text):
    output = Path(__file__).resolve().parents[2] / "output"
    output.mkdir(parents=True, exist_ok=True)
    path = output / f"{prefix}_{datetime.now():%Y%m%d_%H%M%S}.txt"
    path.write_text(text, encoding="utf-8")
    return str(path)
