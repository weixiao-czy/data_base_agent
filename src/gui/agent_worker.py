"""
Agent 后台工作线程
队列驱动：所有 LLM / 网络调用都在子线程执行，GUI 永不阻塞
"""

import sys
import os
import queue
import threading
from PyQt6.QtCore import QThread, pyqtSignal

# 确保 src 在 path 中
_src_dir = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
if _src_dir not in sys.path:
    sys.path.insert(0, _src_dir)

from agent.state_machine import StateMachine, AgentState
from agent.clarifier import Clarifier
from agent.plan_card import PlanCardGenerator
from agent.maps import build_map, map_topic, save_map
from search.factory import create_search_provider
from llm.client import OpenAIClient, MockLLMClient
from agent.probes import PROBE_PARALLELISM, ProbeBranch, split_options


class AgentWorker(QThread):
    """
    在后台线程中运行 Agent 对话逻辑。

    信号：
        agent_response(text)  — Agent 的文本回复
        plan_card_ready(dict) — 需求翻译卡生成完毕
        search_results(list)  — 检索结果
        status(str)           — 进行中的状态提示（如"正在检索…"）
        round_info(str)       — 剩余轮次提示
        finished()            — 当前轮处理完毕
        error(str)            — 错误信息
    """

    agent_response = pyqtSignal(str)
    plan_card_ready = pyqtSignal(dict)
    search_results = pyqtSignal(list)
    status = pyqtSignal(str)
    round_info = pyqtSignal(str)
    finished = pyqtSignal()
    error = pyqtSignal(str)
    # 可点击选项：([{"key": "1", "label": "确认，开始检索", "needs_input": False}, ...],
    #           allow_skip)
    # key 与命令行里手敲的内容一致，needs_input=True 表示该项需要用户补充说明；
    # allow_skip=True 表示处于澄清阶段，界面额外渲染一个浅红色的「跳过」按钮
    options_ready = pyqtSignal(list, bool)
    # 文献地图生成完毕：(html 路径, 主题)。由主窗口决定内嵌展示还是外部打开
    map_ready = pyqtSignal(str, str)

    def __init__(self, config: dict, parent=None):
        super().__init__(parent)
        self.config = dict(config or {})
        self.agent = None
        self._queue = queue.Queue()
        self._running = True
        self._llm_init_error = ""
        self._warned_keys = set()
        # 当前问题 -> 各选项的下一题预生成任务。任务只在 Worker 线程里登记/选取，
        # 后台线程仅写自己的结果字段，不碰 Agent 状态。
        self._probe_branches = {}
        self._probe_generation = 0
        self._probe_slots = threading.BoundedSemaphore(PROBE_PARALLELISM)

    def _warn_once(self, key: str, text: str):
        """同一类警告只播报一次，避免每轮追问都刷屏"""
        if key in self._warned_keys:
            return
        self._warned_keys.add(key)
        self.agent_response.emit(text)

    def _on_llm_error(self, msg: str):
        """Clarifier 降级回调：把 LLM 调用失败的原因显示到对话里"""
        self._warn_once("llm-call", f"⚠ {msg}")

    # ------------------------------------------------ 主线程调用（线程安全）

    def submit(self, text: str):
        """提交一条用户消息（入队，由工作线程处理）"""
        self._queue.put(("input", text))

    def submit_reset(self):
        """重置 Agent 状态（新对话 / 切换对话时调用）"""
        self._queue.put(("reset", None))

    def update_config(self, config: dict):
        """更新配置并重置 Agent"""
        self.config = dict(config or {})
        self.submit_reset()

    def stop(self):
        """停止工作线程"""
        self._running = False
        self._invalidate_probe_branches()
        self._queue.put(("stop", None))

    # ------------------------------------------------ 工作线程主循环

    def run(self):
        while self._running:
            try:
                kind, payload = self._queue.get(timeout=0.2)
            except queue.Empty:
                continue
            if kind == "stop":
                break
            if kind == "reset":
                self._invalidate_probe_branches()
                self.agent = None
                continue
            if kind == "input":
                self._process(payload)

    def _cfg(self, key: str):
        """读配置项：空字符串归一为 None。

        设置对话框保存时，没填的字段会以 "" 存进 config.json。
        OpenAIClient 用 `is None` 区分「没传」和「显式传空」——
        "" 会挡住 .env 里的真实密钥，表现为「.env 配好了却仍走模拟模式」。
        """
        v = self.config.get(key)
        if isinstance(v, str):
            v = v.strip()
        return v or None

    def init_agent(self):
        """初始化 Agent（在工作线程中调用）"""
        max_rounds = self.config.get("max_rounds", 10)
        use_mock_llm = self.config.get("use_mock_llm", False)

        state_machine = StateMachine(max_rounds=max_rounds)

        self._llm_init_error = ""
        if use_mock_llm:
            llm_client = MockLLMClient()
        else:
            try:
                llm_client = OpenAIClient(
                    api_key=self._cfg("openai_api_key"),
                    base_url=self._cfg("openai_base_url"),
                    model=self._cfg("openai_model"),
                )
            except Exception as e:
                # 不能再静默降级：打包成 exe 后是窗口程序，没有控制台，
                # 用户看到的只是模板式回复，完全不知道模型没连上。
                # 把原因记下来，稍后显示到对话里。
                llm_client = MockLLMClient()
                self._llm_init_error = str(e)

        clarifier = Clarifier(llm_client=llm_client, on_error=self._on_llm_error)
        plan_card_gen = PlanCardGenerator(llm_client=llm_client)

        search_provider = create_search_provider(
            self._cfg("scimaster_api_key"), self._cfg("scimaster_base_url")
        )

        self.agent = {
            "state_machine": state_machine,
            "clarifier": clarifier,
            "plan_card_gen": plan_card_gen,
            "search_provider": search_provider,
            "current_options": [],
            "search_results": [],
            # 当前澄清题的合法选项键，用于区分手工补充与分支命中
            "probe_keys": set(),
        }

    def _process(self, user_text: str):
        """处理一条用户消息（工作线程内执行）"""
        if self.agent is None:
            self.status.emit("正在初始化…")
            self.init_agent()
            if self._llm_init_error:
                self.agent_response.emit(
                    "⚠ 未能启用大模型，当前为「模拟模式」，回复是固定模板。\n\n"
                    f"原因：{self._llm_init_error}\n\n"
                    "解决方法：点击左下角「设置」→ LLM 配置，填入 API Key 后保存，"
                    "立即生效、无需重启。留空的项会自动读取 .env（源码运行时）。"
                )

        sm = self.agent["state_machine"]

        try:
            state = sm.current_state

            if state == AgentState.IDLE:
                self._handle_idle(user_text)
            elif state == AgentState.RESTATE:
                self._handle_restate()
            elif state == AgentState.CONFIRM_INTERPRETATION:
                self._handle_confirm(user_text)
            elif state == AgentState.PROBE_KEY_FORK:
                self._handle_probe(user_text)
            elif state == AgentState.GENERATE_PLAN_CARD:
                self._handle_generate_plan()
            elif state == AgentState.USER_CONFIRM:
                self._handle_user_confirm(user_text)
            elif state == AgentState.CALL_SEARCH:
                self._handle_search()
            elif state == AgentState.PRESENT_RESULTS:
                self._handle_present(user_text)
            else:
                self.agent_response.emit("未知状态，请重新开始。")

            self.finished.emit()

        except Exception as e:
            self.error.emit(str(e))
            self.finished.emit()

    # ------------------------------------------------ 各状态处理

    def _handle_idle(self, text: str):
        sm = self.agent["state_machine"]

        if text.lower() in ("跳过", "skip"):
            sm.interpretation = text
            sm.transition(AgentState.GENERATE_PLAN_CARD)
            self._handle_generate_plan()
            return

        sm.user_input = text
        sm.add_to_history("user", text)
        sm.transition(AgentState.RESTATE)
        self._handle_restate()

    def _handle_restate(self):
        sm = self.agent["state_machine"]
        clarifier = self.agent["clarifier"]

        self.status.emit("正在理解你的需求…")
        result = clarifier.restate(sm.user_input)
        restatement = result["restatement"]
        options = result["options"]
        self.agent["current_options"] = options

        sm.add_to_history("agent", restatement, {"options": options})

        # 复述文案有的来源已经自带问句（Mock 模板、大模型都可能带），别再补一遍
        body = restatement.strip()
        if not body.endswith(("？", "?")):
            body = f"{body}\n\n你更接近哪个方向？"
        self.agent_response.emit(body)
        self.options_ready.emit(
            [{"key": str(i), "label": opt} for i, opt in enumerate(options, 1)],
            True,
        )
        sm.transition(AgentState.CONFIRM_INTERPRETATION)

    def _handle_confirm(self, text: str):
        sm = self.agent["state_machine"]
        clarifier = self.agent["clarifier"]
        options = self.agent["current_options"]

        self.status.emit("正在分析…")
        skipped = text.lower() in ("跳过", "skip")
        if skipped:
            # 首轮就点「跳过」也要真正结束澄清，而不是默认选第一项后
            # 继续十轮追问——按钮文案承诺的是「直接生成计划」。
            interpretation = options[0] if options else sm.user_input
        else:
            interpretation = clarifier.confirm_interpretation(text, options)

        sm.interpretation = interpretation
        sm.add_to_history("user", text)
        sm.add_to_history("agent", f"确认方向: {interpretation}")

        if skipped:
            sm.transition(AgentState.GENERATE_PLAN_CARD)
            self._handle_generate_plan()
        elif sm.can_clarify():
            sm.transition(AgentState.PROBE_KEY_FORK)
            self._do_probe()
        else:
            sm.transition(AgentState.GENERATE_PLAN_CARD)
            self._handle_generate_plan()

    # ------------------------------------------------ 选项分支并行预生成

    def _probe_context(self, hypothetical_key: str = None) -> dict:
        """构造单题请求上下文；可选地追加一个假设的选项回答

        预生成下一题时，当前 agent 问题已经在历史中，这里再加入假设答案，
        与旧流程中用户真正作答后的上下文结构完全一致。
        """
        sm = self.agent["state_machine"]
        history = [dict(entry) for entry in sm.clarification_history]
        if hypothetical_key is not None:
            history.append({"role": "user", "content": hypothetical_key})
        return {
            "interpretation": sm.interpretation,
            "history": history,
            "current_round": sm.current_round,
            "max_rounds": sm.max_rounds,
        }

    def _invalidate_probe_branches(self, keep=None):
        """作废未选择的分支；keep 为用户实际选择、仍需等待的那个任务"""
        for branch in self._probe_branches.values():
            if branch is not keep:
                branch.cancelled = True
        self._probe_branches = {}
        if keep is None:
            self._probe_generation += 1

    def _start_probe_branches(self, options):
        """当前题展示后，按选项并行预生成下一题（每个请求仍只有一题）"""
        self._invalidate_probe_branches()
        sm = self.agent["state_machine"]
        if not options or sm.get_remaining_rounds() <= 0:
            return

        generation = self._probe_generation
        clarifier = self.agent["clarifier"]
        for option in options:
            key = str(option.get("key", "")).strip()
            if not key:
                continue
            branch = ProbeBranch(
                clarifier,
                self._probe_context(hypothetical_key=key),
                key,
                generation,
                self._probe_slots,
            )
            self._probe_branches[key] = branch.start()

    def _match_probe_key(self, text: str):
        """用户作答是否正好是某个选项键

        必须逐字相同。界面在 `OptionBlock.match()` 里已经把「1」「a」和
        完整选项文案都归一成规范键再下发，所以走到这里的只可能是真正的
        选项键。这样预生成分支里的「假设回答」与用户实际作答的文本完全
        一致，下一题的上下文与逐题现场生成没有差别；哪天别的调用方直接
        塞进变体文本，也只会退回现场生成，不会用到上下文错误的分支。
        """
        value = text.strip()
        for key in self.agent.get("probe_keys", set()):
            if value == key:
                return key
        return None

    def _generate_probe_now(self):
        self.status.emit("正在生成澄清问题…")
        return self.agent["clarifier"].probe_key_fork(self._probe_context())

    def _do_probe(self, selected=None):
        """展示下一题；selected 是与实际选项匹配的预生成分支

        分支未完成时只等待它，不另发相同请求。这样既保留旧版逐题上下文，
        又把模型耗时藏进用户阅读、选择当前题的时间里。
        """
        sm = self.agent["state_machine"]
        question = ""
        if selected is not None:
            if not selected.event.is_set():
                self.status.emit("正在按你的选择生成下一题…")
            while self._running and not selected.event.wait(0.2):
                pass
            if not self._running:
                return
            if not selected.cancelled and not selected.error:
                question = selected.question

        # 首题、自由输入或预生成失败时，走原来的现场单题路径
        if not question:
            question = self._generate_probe_now()

        remaining = sm.get_remaining_rounds()
        sm.add_to_history("agent", question)
        sm.increment_round()

        body, options = split_options(question)
        head = f"（还剩 {remaining} 轮澄清机会）"
        self.agent_response.emit(f"{head}\n\n{body}" if body else head)
        self.options_ready.emit(options, True)
        self.round_info.emit(f"剩余澄清轮次：{remaining}")
        self.agent["probe_keys"] = {str(o["key"]) for o in options if o.get("key")}
        sm.transition(AgentState.PROBE_KEY_FORK)

        # 还有下一轮才预生成；最后一题展示后不再浪费请求
        self._start_probe_branches(options)

    def _handle_probe(self, text: str):
        sm = self.agent["state_machine"]

        if text.lower() in ("跳过", "skip"):
            sm.add_to_history("user", text)
            self._invalidate_probe_branches()
            sm.transition(AgentState.GENERATE_PLAN_CARD)
            self._handle_generate_plan()
            return

        key = self._match_probe_key(text)
        selected = None
        if key is not None and sm.can_clarify():
            candidate = self._probe_branches.get(key)
            if candidate is not None and candidate.generation == self._probe_generation:
                selected = candidate

        # 选项回答只保留命中分支；自由输入则全部作废，下一题现场重算
        self._invalidate_probe_branches(keep=selected)
        sm.add_to_history("user", text)

        if sm.can_clarify():
            self._do_probe(selected=selected)
        else:
            self._invalidate_probe_branches()
            sm.transition(AgentState.GENERATE_PLAN_CARD)
            self._handle_generate_plan()

    def _handle_generate_plan(self):
        sm = self.agent["state_machine"]
        plan_card_gen = self.agent["plan_card_gen"]

        self.status.emit("正在生成需求翻译卡…")

        plan_card = plan_card_gen.generate(
            sm.clarification_history,
            sm.user_input,
            sm.interpretation,
        )
        sm.plan_card = plan_card

        card_dict = plan_card.to_dict()
        self.plan_card_ready.emit(card_dict)

        sm.transition(AgentState.USER_CONFIRM)
        self._emit_plan_actions()

    # 计划确认阶段的操作项。needs_input=True 的项点下去不直接下发，
    # 而是把焦点交回输入框，让用户先把「要调整什么」说完。
    PLAN_ACTIONS = [
        {"key": "1", "label": "确认，开始检索"},
        {"key": "2", "label": "需要调整（请说明）", "needs_input": True},
        {"key": "3", "label": "重新生成"},
        {"key": "4", "label": "跳过检索"},
        {"key": "5", "label": "以树形图查看文献结构（发散检索 + 思维导图）"},
    ]

    def _emit_plan_actions(self):
        """计划确认菜单：正文与选项分开下发，选项由界面渲染成按钮"""
        self.agent_response.emit("这个计划看起来如何？")
        self.options_ready.emit([dict(o) for o in self.PLAN_ACTIONS], False)

    # 导图生成后的菜单：与生成前刻意不同，避免用户以为「什么都没发生」。
    # display_key 让按钮从 1 重新编号，但下发的 key 仍复用既有语义
    # （5 = 树形图，2 = 调整，4 = 跳过检索）。
    MAP_ACTIONS = [
        {"key": "1", "label": "确认，开始检索"},
        {"key": "5", "label": "重新生成树形图", "display_key": "2"},
        {"key": "2", "label": "返回调整计划（请说明）", "needs_input": True,
         "display_key": "3"},
        {"key": "4", "label": "跳过检索", "display_key": "4"},
    ]

    def _emit_map_actions(self):
        """导图专属后续菜单：不再重复计划确认阶段的五选项"""
        self.agent_response.emit("导图看完了，接下来想怎么继续？")
        self.options_ready.emit([dict(o) for o in self.MAP_ACTIONS], False)

    def _view_literature_tree(self):
        """以树形图查看文献结构（与命令行版同一逻辑，接在澄清结论之后）"""
        sm = self.agent["state_machine"]

        topic = map_topic(sm)
        if not topic:
            self.agent_response.emit("没有得到有效的研究主题，请先描述研究兴趣。")
            return

        try:
            from litmap.builder import summarize
        except ImportError as e:
            self.agent_response.emit(f"⚠ 文献地图模块不可用：{e}")
            return

        self.status.emit(f"正在构建文献树形图：{topic}（约 1 分钟）…")
        try:
            litmap = build_map(
                topic, self.agent["search_provider"], self.agent["clarifier"].llm_client,
                seed_limit=12, per_topic=3, topics_per_aspect=3, max_queries=20,
                progress=self.status.emit,
            )
        except Exception as e:
            self.agent_response.emit(f"⚠ 构建文献地图失败：{e}")
            return

        try:
            paths = save_map(litmap, topic)
        except OSError as e:
            self.agent_response.emit(f"⚠ 树形图已生成但写文件失败：{e}")
            return

        # 导图交给主窗口内嵌展示；面板不可用时主窗口会退回外部浏览器
        self.map_ready.emit(paths["html"], topic)

        # 停留在 USER_CONFIRM，用户看完导图还能继续选「确认，开始检索」
        self.agent_response.emit(
            "文献树形图已生成，已在窗口内打开（点右上角「返回对话」可切回）。\n\n"
            + summarize(litmap)
            + f"\n\n[已保存] 导图：{paths['html']}\n"
              f"[已保存] 大纲：{paths['md']}\n"
              f"[已保存] 数据：{paths['json']}"
        )
        self._emit_map_actions()

    def _handle_user_confirm(self, text: str):
        sm = self.agent["state_machine"]

        if text in ("1", "确认"):
            sm.transition(AgentState.CALL_SEARCH)
            self._handle_search()
        elif text in ("2", "调整"):
            sm.add_to_history("user", f"调整: {text}")
            sm.transition(AgentState.GENERATE_PLAN_CARD)
            self._handle_generate_plan()
        elif text in ("3", "重新生成"):
            sm.transition(AgentState.GENERATE_PLAN_CARD)
            self._handle_generate_plan()
        elif text in ("4", "跳过"):
            self.agent_response.emit("好的，检索已跳过。你可以开始新的对话。")
            sm.reset()
        elif text in ("5", "树形图", "导图", "map"):
            self._view_literature_tree()
        else:
            # 走「其他（自己输入）」时，用户打的字就是调整说明：
            # 记进历史后重新生成翻译卡，而不是当成误操作直接去检索。
            sm.add_to_history("user", f"调整: {text}")
            sm.transition(AgentState.GENERATE_PLAN_CARD)
            self._handle_generate_plan()

    def _handle_search(self):
        sm = self.agent["state_machine"]
        search_provider = self.agent["search_provider"]

        if not search_provider:
            self.agent_response.emit("检索服务不可用，请手动使用需求翻译卡中的查询。")
            sm.transition(AgentState.PRESENT_RESULTS)
            return

        queries = sm.plan_card.search_plan["suggested_queries"]
        if not queries:
            self.agent_response.emit("没有可用的检索查询。")
            sm.transition(AgentState.PRESENT_RESULTS)
            return

        primary_query = queries[0]
        self.status.emit(f"正在检索：{primary_query[:40]}…")

        limit = int(self.config.get("search_default_limit", 10))
        results = search_provider.search(primary_query, limit=limit)

        if results:
            self.agent["search_results"] = results
            sm.add_to_history("agent", f"检索到 {len(results)} 篇论文")
            self.search_results.emit(results)
        else:
            self.agent["search_results"] = []
            self.agent_response.emit("未找到相关论文。")

        sm.transition(AgentState.PRESENT_RESULTS)
        self._handle_present_results()

    def _handle_present_results(self):
        self.agent_response.emit("接下来你想：")
        self.options_ready.emit([
            {"key": "1", "label": "细化检索（开始新对话）"},
            {"key": "2", "label": "结束"},
        ], False)

    def _handle_present(self, text: str):
        if text in ("1", "细化"):
            self.agent["state_machine"].reset()
            self.agent_response.emit("请描述新的研究兴趣：")
        else:
            self.agent_response.emit("再见！")
