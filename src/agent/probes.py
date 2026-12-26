"""选项识别和单分支预生成，不依赖 Qt。"""
import re
import threading

# ---------------------------------------------------------------- 选项拆分
# 命令行版让用户敲 "1" / "A"，GUI 版要把同样的选项渲染成按钮。
# 这里只做「识别 + 拆分」，不改下发给 Agent 的取值语义：返回的 key 仍是
# "1" / "A"，点按钮回传后与手敲完全等价，状态机无需感知输入方式。

_OPT_LINE_RE = re.compile(r"^\s*([A-Za-z]|\d{1,2})\s*[.、．)）]\s*(\S.*)$")
_MARKER_RE = re.compile(r"^\s*[\[【]\s*(说明|问题|选项|要求|注意)\s*[\]】]\s*[：:]?\s*")
_HINT_KEYS = ("输入", "可选", "也可以", "直接")


def _is_hint_line(line: str) -> bool:
    """括号包裹的提示句（如「（输入数字选择，或补充说明）」）不进正文"""
    s = line.strip()
    if not (s.startswith("（") or s.startswith("(")):
        return False
    return any(k in s for k in _HINT_KEYS)


def split_options(text: str):
    """
    把带编号/字母的选项行从正文里拆出来

    Args:
        text: 形如 "你更接近哪个方向？\\n1. 理论研究\\n2. 应用实践" 或
              "[说明]\\n……\\n[选项]\\nA. 交互设计\\nB. 用户体验" 的文本

    Returns:
        (body, options)
            body:    去掉选项行与提示行后的正文
            options: [{"key": "1", "label": "理论研究"}, ...]
    """
    body_lines = []
    options = []

    for raw in text.splitlines():
        line = _MARKER_RE.sub("", raw).strip()
        if not line or _is_hint_line(line):
            continue
        m = _OPT_LINE_RE.match(line)
        if m:
            options.append({"key": m.group(1), "label": m.group(2).strip()})
        else:
            body_lines.append(line)

    body = re.sub(r"\n{3,}", "\n\n", "\n".join(body_lines)).strip()
    return body, options


# 同一 API Key 下最多允许的真实追问请求并发数。选项可能多于 3 个，
# 多出的分支排队；已作废且尚未开始的任务拿到槽位后会直接退出，不再请求。
PROBE_PARALLELISM = 3


class ProbeBranch:
    """当前问题某个选项对应的下一题预生成任务

    每次请求仍然只生成一道题。当前题展示后，为每个选项建立一个分支，
    上下文里加入「假设用户选了这个选项」；用户实际选择后只采信匹配分支，
    其余分支标记作废。任务不直接操作 Agent 或发界面信号，避免串话。
    """

    def __init__(self, clarifier, context: dict, option_key: str,
                 generation: int, slots):
        self._clarifier = clarifier
        self._context = context
        self._slots = slots
        self.option_key = option_key
        self.generation = generation
        self.event = threading.Event()
        self.question = ""
        self.error = ""
        self.cancelled = False
        self.started = False
        self.thread = None

    def start(self):
        self.thread = threading.Thread(target=self._run, daemon=True)
        self.thread.start()
        return self

    def _run(self):
        with self._slots:
            if self.cancelled:
                self.event.set()
                return
            self.started = True
            try:
                self.question = self._clarifier.probe_key_fork(self._context)
            except Exception as e:  # 预生成永不抛出，失败由主流程现场兜底
                self.error = str(e)
            finally:
                self.event.set()
