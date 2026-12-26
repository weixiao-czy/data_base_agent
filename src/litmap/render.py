"""
文献地图渲染：输出 Markdown 大纲 / 交互式 HTML 思维导图 / JSON

HTML 是自包含的（内联 CSS + JS，无外部依赖、无 CDN），
双击即可离线打开，支持折叠、缩放、拖拽、检索高亮与文献详情面板。
"""

import html
import json
from pathlib import Path
import re
from typing import Any, Dict, List

from .models import (
    KIND_ASPECT,
    KIND_ROOT,
    KIND_TOPIC,
    LiteratureMap,
)


# ---------------------------------------------------------------- Markdown

def to_markdown(litmap: LiteratureMap) -> str:
    """输出便于贴进笔记/文档的层级大纲"""
    data = litmap.to_dict()
    d = data["stats"]
    lines = [
        f"# 文献地图：{data['topic']}",
        "",
        f"> 生成时间 {data['generated_at']}｜共 {d['total_papers']} 篇文献、"
        f"{d['total_topics']} 个检索方向",
        "",
        "阅读顺序建议：先看「综述与奠基」建立全局，再按「核心方法 → 数据集与评测」"
        "定位自己的技术路线，最后用「挑战与开放问题」找选题切入点。",
        "",
        "---",
        "",
    ]

    def walk(node: Dict[str, Any], level: int) -> None:
        if node["kind"] == KIND_ROOT:
            for c in node["children"]:
                walk(c, level)
            return

        indent = "  " * level
        if node["kind"] == KIND_ASPECT:
            lines.append(f"{indent}- **{node['label']}** （{node['total_paper_count']} 篇）")
            lines.append(f"{indent}  _{node['note']}_")
            for c in node["children"]:
                walk(c, level + 1)
        elif node["kind"] == KIND_TOPIC:
            lines.append(f"{indent}- {node['label']}")
            if node.get("query"):
                lines.append(f"{indent}  `{node['query']}`")
            for p in node["papers"]:
                lines.append(f"{indent}  - [{p['title']}]({p['url']})"
                             f" — {(p['authors'] or ['佚名'])[0]}"
                             f"{' 等' if len(p['authors']) > 1 else ''}"
                             f" ({p['year'] or 'n.d.'})")
            for c in node["children"]:
                walk(c, level + 1)

    walk(data["root"], 0)

    # 文献总表
    lines += ["", "---", "", "## 文献清单", ""]
    rows = ["| # | 标题 | 年份 | 来源 | 所属分支 |", "|---|---|---|---|---|"]
    for i, p in enumerate(litmap.root.all_papers(), 1):
        title = p["title"].replace("|", "\\|")
        link = f"[{title}]({p['url']})" if p.get("url") else title
        rows.append(
            f"| {i} | {link} | {p['year'] or '-'} | {p['source'] or '-'} | {p['_node']} |"
        )
    lines += rows
    lines.append("")
    return "\n".join(lines)


# ---------------------------------------------------------------- HTML

_HTML_TEMPLATE = Path(__file__).with_name("template.html").read_text(encoding="utf-8")


def to_html(litmap: LiteratureMap) -> str:
    """生成自包含的交互式思维导图"""
    data = litmap.to_dict()
    fields = {
        "__TITLE__": html.escape(f"文献地图 · {litmap.topic}"),
        "__TOPIC__": html.escape(litmap.topic),
        "__GEN__": html.escape(data["generated_at"]),
        "__DATA__": json.dumps(data, ensure_ascii=False).replace("<", r"\u003c"),
    }
    # 一次替换，避免用户输入中恰好出现占位符时再次展开。
    return re.sub("|".join(fields), lambda match: fields[match[0]], _HTML_TEMPLATE)


def to_json(litmap: LiteratureMap) -> str:
    return json.dumps(litmap.to_dict(), ensure_ascii=False, indent=2)
