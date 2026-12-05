"""Offline consistency checks for maintained discovery and distribution copy."""
import json
from pathlib import Path
import re
import unittest

ROOT = Path(__file__).resolve().parents[1]
ACTIVE_COPY = [
    ".cursor-plugin/plugin.json", ".antigravity-plugin/plugin.json", ".claude-plugin/marketplace.json", ".agents/plugins/marketplace.json",
    "gemini-extension.json", "plugins/openany/plugin.json", "plugins/pi/package.json", "docs/cursor-marketplace/store-listing.md",
    "README.md", "GEMINI.md", "AGENTS-snippet.md", "server.json", "docs/listing/server.json",
    "docs/mcp.md", "docs/mcp.en.md", "docs/listing/connect.en.md", "docs/listing/submissions.md",
    "docs/listing/tool-annotations.md", "docs/hermes-catalog-draft.yaml", ".antigravity-plugin/README.md",
    "plugins/openany/README.md", "plugins/openany/skills/openany/SKILL.md",
    "plugins/openclaw/openany/README.md", "plugins/pi/README.md", "plugins/pi/skills/openany/SKILL.md",
    "plugins/deepseek-harness/README.md", "plugins/deepseek-harness/DETAIL.md", "package.json", "locale/en.json", "locale/zh.json",
    "providers/README.md", "providers/js/openany-ai-sdk-provider/README.md", "providers/python/langchain-openany/README.md",
    "plugins/claude-code/.codex-plugin/plugin.json", "plugins/claude-code/.claude-plugin/plugin.json",
    "skills/openany/SKILL.md", "plugins/claude-code/skills/openany/SKILL.md", "plugins/openclaw/openany/SKILL.md",
]
BRAND = "OpenAny — The B2A Gateway"
VALUE = "More capabilities. One key. Pay per use. No subscriptions."
SHORT_INTRO = "Give your agent access to models, data APIs, and tools to get real work done."
FULL_INTRO = "OpenAny is the B2A (Business-to-Agent) Gateway that connects AI agents to models, data APIs, and tools—with one key and one shared balance. Connect via MCP or REST. Pay per use, no subscriptions."
CHINESE_INTRO = "OpenAny 是 B2A（Business-to-Agent）网关，连接 AI Agent 与模型、数据 API 和工具。一个 API Key、一个共享余额，通过 MCP 或 REST 即可接入。按使用付费，无需月费订阅。"
CATALOG_COUNT = re.compile(r"\b\d[\d,]*(?:\.\d+)?\s*\+?\s+(?:(?:AI|live|data|published|active)\s+)*(?:models?\b|APIs\b|API endpoints?\b|provider identities\b|suppliers?\b)|\d[\d,]*\s*\+?\s*(?:个|种|条|家)?(?:模型|数据\s*API|API\s*接口|供应商)", re.I)


class ExposureCopyTests(unittest.TestCase):
    def test_maintained_entry_copy_has_no_fixed_catalog_promises(self):
        for name in ACTIVE_COPY:
            with self.subTest(path=name):
                text = (ROOT / name).read_text()
                self.assertNotRegex(text, CATALOG_COUNT)
                self.assertNotRegex(text, r"(?i)OpenAny is (?:a |the )?(?:B2A(?:\s*\([^)]*\))? )?marketplace")
                self.assertNotRegex(text, r"(?i)exposes four tools|confirm the four tools|确认四个工具可见")
                self.assertNotIn("`openany_overview`, `search_apis`, `get_api`, and `run_api`.", text)

    def test_all_buyer_skills_use_the_approved_positioning_and_keep_execution_boundaries(self):
        for name in ["skills/openany/SKILL.md", "plugins/claude-code/skills/openany/SKILL.md", "plugins/openany/skills/openany/SKILL.md", "plugins/pi/skills/openany/SKILL.md", "plugins/openclaw/openany/SKILL.md"]:
            with self.subTest(path=name):
                text = (ROOT / name).read_text()
                for phrase in [BRAND, VALUE, SHORT_INTRO, FULL_INTRO, "Alephant AI LLC", "OpenAny handles delivery, support, refund requests and disputes.", "get_api", "run_api", "unknown"]:
                    self.assertIn(phrase, text)
                self.assertNotRegex(text, r"(?i)\bsellers?\b|seller[- ]reviews?|supplier procurement")
                self.assertRegex(text, r"(?i)do not (?:ask.*paste|paste|put).*key|keep.*key")
        self.assertEqual(json.loads((ROOT / "locale/zh.json").read_text())["meta"]["description"], CHINESE_INTRO)
        for path in ["README.md", "docs/mcp.en.md", "GEMINI.md", "plugins/openany/README.md", "plugins/pi/README.md", "plugins/openclaw/openany/README.md"]:
            self.assertIn(FULL_INTRO, (ROOT / path).read_text(), path)
        chinese = (ROOT / "docs/mcp.md").read_text()
        self.assertIn(CHINESE_INTRO, chinese)
        self.assertNotIn("可移植 Skills 在你的 Agent 内运行", chinese)

    def test_catalog_count_guard_preserves_technical_numbers(self):
        for text in ["168+ models", "4,200+ data APIs", "74 provider identities", "168 个模型"]:
            self.assertRegex(text, CATALOG_COUNT)
        for text in ["HTTP 200", "GPT-4.1", "$0.10 signup credit", "Node.js >=22", "five tools"]:
            self.assertNotRegex(text, CATALOG_COUNT)

    def test_default_five_tool_copy_and_image_defaults_agree(self):
        for name in [
            "README.md", "GEMINI.md", "AGENTS-snippet.md", "plugins/pi/README.md",
            "plugins/openany/README.md", "plugins/openclaw/openany/README.md",
            "plugins/deepseek-harness/README.md", "plugins/deepseek-harness/DETAIL.md",
            "skills/openany/SKILL.md", "plugins/claude-code/skills/openany/SKILL.md",
            "plugins/openany/skills/openany/SKILL.md", "plugins/pi/skills/openany/SKILL.md",
            "plugins/openclaw/openany/SKILL.md",
        ]:
            with self.subTest(path=name):
                text = (ROOT / name).read_text()
                self.assertIn("five tools", text)
                for tool in ["openany_overview", "search_apis", "get_api", "run_api", "get_account"]:
                    self.assertIn(tool, text)
        image = (ROOT / "Dockerfile").read_text()
        self.assertIn("MCP_ACCOUNT_ENABLED=true", image)
        self.assertIn("MCP_BENEFITS_ENABLED=true", image)

    def test_registry_and_card_descriptions_are_bounded_and_equal(self):
        registry = json.loads((ROOT / "server.json").read_text())
        self.assertEqual(registry, json.loads((ROOT / "docs/listing/server.json").read_text()))
        source = (ROOT / "internal/mcpserver/servercard.go").read_text()
        base = json.loads(re.search(r'const serverCardDescription = ("[^"\n]*")', source)[1])
        benefits = json.loads(re.search(r'const serverCardBenefits = ("[^"\n]*")', source)[1])
        self.assertEqual(base, registry["description"])
        self.assertEqual(registry["version"], "0.1.5")
        for text in [base, benefits]:
            self.assertLessEqual(len(text), 100)
            for keyword in ["SEO", "social", "crypto", "lead", "AI models"]:
                self.assertIn(keyword, text)
        self.assertIn("Trial and referral", benefits)

    def test_main_routing_keywords_remain_in_shared_client_description(self):
        description = json.loads((ROOT / ".cursor-plugin/plugin.json").read_text())["description"]
        for keyword in ["DataForSEO", "Xiaohongshu", "小红书", "Douyin", "抖音", "Weibo", "微博", "Hunter", "CoinGecko"]:
            self.assertIn(keyword, description)
        self.assertIn("openany_overview", (ROOT / "internal/mcpserver/lite.go").read_text())


if __name__ == "__main__":
    unittest.main()
