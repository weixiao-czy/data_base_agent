"""CLI 和 GUI 共用的地图选题、构建和文件输出。"""
import sys
from datetime import datetime
from pathlib import Path

from llm.client import MockLLMClient

_VAGUE = {"理论研究", "实践应用", "不确定", "系统实现", "理论分析", "实验验证"}


def map_topic(state):
    # 多轮澄清后解读可能只剩「理论研究」，原始问题更有辨识度。
    for text in (state.user_input, state.interpretation):
        topic = (text or "").strip()
        if topic and topic not in _VAGUE:
            return topic
    if state.plan_card:
        keywords = state.plan_card.suggested_keywords.get("primary", [])
        topic = " ".join(keywords[:3]).strip()
        if topic not in _VAGUE:
            return topic
    return ""


def build_map(topic, provider, llm, **options):
    from litmap.builder import LiteratureMapBuilder

    return LiteratureMapBuilder(
        provider=provider,
        llm_client=None if isinstance(llm, MockLLMClient) else llm,
        **options,
    ).build(topic)


def map_output_dir():
    root = Path(sys.executable).parent if getattr(sys, "frozen", False) else Path(__file__).resolve().parents[2]
    return root / "output" / "maps"


def write_map(litmap, directory, stem):
    from litmap.render import to_html, to_json, to_markdown

    directory = Path(directory)
    directory.mkdir(parents=True, exist_ok=True)
    paths = {}
    for ext, render in (("html", to_html), ("md", to_markdown), ("json", to_json)):
        path = directory / f"{stem}.{ext}"
        path.write_text(render(litmap), encoding="utf-8")
        paths[ext] = str(path)
    return paths


def save_map(litmap, topic):
    stamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    slug = "".join(c if c.isalnum() or c in "-_" else "_" for c in topic)[:40]
    return write_map(litmap, map_output_dir(), f"{slug}_{stamp}")
