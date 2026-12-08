package docs

import (
	"strings"
	"testing"
)

func TestPublicGuideMatchesSyncedAgentAccessAndUseCases(t *testing.T) {
	for _, guide := range []struct {
		lang, body string
		phrases    []string
	}{
		{"en", MCPEnglish, []string{"calls whose price is zero", "Reuse an existing key", "not installable Skills", "refunds and disputes", "Default setup verification stops"}},
		{"zh", MCP, []string{"价格为零的调用", "优先复用", "可调用 Skills 在服务环境远程执行", "退款和争议", "默认接入验证停在"}},
	} {
		t.Run(guide.lang, func(t *testing.T) {
			for _, phrase := range append(guide.phrases,
				"https://github.com/siopenany/openany-mcp/blob/main/AGENT.md",
				"https://api.openany.si/v1", "run_api", "GitHub", "OSV", "Kaggle", "Tripadvisor", "Hacker News",
				"initialize", "tools/list", "nextCursor") {
				if !strings.Contains(guide.body, phrase) {
					t.Errorf("guide lost %q", phrase)
				}
			}
			for _, stale := range []string{"Portable skills run in your agent", "可移植 Skills 在你的 Agent 内运行", "seller services", "卖方服务"} {
				if strings.Contains(guide.body, stale) {
					t.Errorf("stale positioning: %q", stale)
				}
			}
			html := HTML(guide.body, guide.lang)
			if !strings.Contains(html, `href="https://mcp.openany.si/"`) || !strings.Contains(html, "Streamable HTTP") {
				t.Fatal("prominent MCP link or generic transport missing")
			}
		})
	}
}
