"""Offline contracts for the original Python entry points."""
import sys
import unittest
from pathlib import Path
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "src"))

from agent.plan_card import PlanCardGenerator
from agent.state_machine import AgentState, StateMachine
from main import LiteratureSearchAgent
from search.fallback_provider import FallbackSearchProvider
from search.real_search import RealSearchProvider


class CompatibilityTests(unittest.TestCase):
    def test_rule_card_queries_and_intent(self):
        plan = PlanCardGenerator().generate(
            [{"role": "user", "content": "不知道"}], "topic", "LLM search ranking 评估 应用"
        )
        self.assertEqual(plan.search_plan, {
            "mode": "宽泛探索",
            "suggested_queries": ["LLM search ranking", "LLM ranking", "LLM search ranking 评 research"],
        })
        self.assertEqual(plan.key_dimensions, ["效果评估"])
        self.assertEqual(plan.research_intent_type, "项目驱动")
        self.assertEqual(plan.suggested_keywords["variants"], ["评估", "应用"])
        self.assertIn("不够确定", plan.uncertainties[0])
        english = PlanCardGenerator().generate([], "a", "graph networks")
        self.assertEqual(english.search_plan["suggested_queries"], ["graph networks", "graph networks research"])

    def test_fallback_stops_at_first_hit(self):
        providers = [Mock() for _ in range(4)]
        providers[0].search.side_effect = TimeoutError()
        providers[1].search.return_value = []
        providers[2].search.return_value = [{"title": "paper"}]
        results = FallbackSearchProvider(providers).search("topic", 3)
        self.assertEqual(results, [{"title": "paper"}])
        providers[3].search.assert_not_called()

    def test_crossref_then_arxiv_normalization_and_dedup(self):
        provider = RealSearchProvider()
        provider._http_get_json = Mock(return_value={"message": {"items": [
            {"title": ["Paper One"], "DOI": "10.1/A", "abstract": "&lt;i&gt;A&lt;/i&gt;"},
            {"title": ["Duplicate"], "DOI": "10.1/a"},
        ]}})
        provider._http_get_text = Mock(return_value="""
            <feed xmlns="http://www.w3.org/2005/Atom">
            <entry><title>Paper-one</title><id>1</id></entry>
            <entry><title>Two</title><id>2</id></entry></feed>""")
        papers = provider.search("topic", 2)
        self.assertEqual([p["title"] for p in papers], ["Paper One", "Two"])
        self.assertEqual(papers[0]["abstract"], "A")
        self.assertEqual(papers[1]["source"], "arXiv")

    def test_cli_round_limit_and_reset(self):
        with patch.object(LiteratureSearchAgent, "_init_search_provider"):
            agent = LiteratureSearchAgent(1, use_mock_llm=True)
        with patch("builtins.input", side_effect=["topic", "1", "A"]):
            agent._handle_idle()
            agent._handle_restate()
            agent._handle_confirm()
            agent._handle_probe()
        sm = agent.state_machine
        self.assertEqual(sm.current_state, AgentState.GENERATE_PLAN_CARD)
        self.assertFalse(sm.can_clarify())
        sm.reset()
        self.assertEqual(vars(sm), vars(StateMachine(1)))
