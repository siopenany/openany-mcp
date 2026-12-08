package mcpserver

import (
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestSyncedAgentGuideRetainsTasksAndKeyBoundaries(t *testing.T) {
	raw, err := os.ReadFile("../../AGENT.md")
	if err != nil {
		t.Fatal(err)
	}
	guide := string(raw)
	for _, phrase := range []string{
		"# OpenAny — The B2A Gateway", "**MCP server:**\n\n[https://mcp.openany.si/](https://mcp.openany.si/)",
		"MCP connection and public catalog tools can be used without a key",
		"requires your OpenAny API key, including calls made with `run_api`",
		"even when the selected call is free", "Reuse an existing key",
		"Catalog presence does not guarantee successful execution",
		"Not every listed resource or media protocol is executable through MCP",
	} {
		if !strings.Contains(guide, phrase) {
			t.Errorf("synced AGENT.md lost %q", phrase)
		}
	}
	parts := strings.SplitN(guide, "## Use OpenAny when the user wants\n", 2)
	if len(parts) != 2 {
		t.Fatal("missing use-case section")
	}
	tasks := regexp.MustCompile(`(?m)^- \*\*([^*]+):\*\*`).FindAllStringSubmatch(parts[1], -1)
	if len(tasks) != 26 {
		t.Fatalf("approved task coverage changed: %d", len(tasks))
	}
	for _, name := range []string{"SKILL", "setup", "calls", "topups", "AUTH"} {
		if strings.Contains(guide, "(./"+name+".md)") || !strings.Contains(guide, "https://openany.si/"+name+".md") {
			t.Errorf("website guide must use an absolute URL: %s", name)
		}
	}
}

func TestSyncedRuntimeInstructionsAndSearchCoverage(t *testing.T) {
	h := New(mergedGuideManager(t), nil, Options{LiteEnabled: true})
	for _, path := range []string{"/", "/mcp-lite"} {
		t.Run(path, func(t *testing.T) {
			status, response, _ := onboardingRPC(t, h, path, "initialize", map[string]any{
				"protocolVersion": "2025-11-25", "capabilities": map[string]any{},
				"clientInfo": map[string]any{"name": "agent-sync-test", "version": "1"},
			}, nil)
			if status != http.StatusOK || response["error"] != nil {
				t.Fatal(status, response)
			}
			instructions := response["result"].(map[string]any)["instructions"].(string)
			for _, phrase := range []string{
				"https://github.com/siopenany/openany-mcp/blob/main/AGENT.md",
				"MCP connection and public catalog tools do not require a key",
				"including run_api and free executions", "Use an existing key",
				"No OAuth flow", "not be retried automatically",
				"Only start a welcome introduction when", "Connecting this MCP server alone does not establish that context",
			} {
				if !strings.Contains(instructions, phrase) {
					t.Errorf("initialize lost %q", phrase)
				}
			}
			for _, stale := range []string{"whatever the user's first message is", "even a greeting", "On a first or vague message"} {
				if strings.Contains(instructions, stale) {
					t.Errorf("unconditional welcome remains: %q", stale)
				}
			}
			status, listed, _ := onboardingRPC(t, h, path, "tools/list", map[string]any{}, nil)
			if status != http.StatusOK || listed["error"] != nil {
				t.Fatal(status, listed)
			}
			var search string
			for _, raw := range listed["result"].(map[string]any)["tools"].([]any) {
				tool := raw.(map[string]any)
				if tool["name"] == "search_apis" {
					search = tool["description"].(string)
				}
			}
			for _, keyword := range []string{
				"DataForSEO", "TinyFish", "Xiaohongshu", "小红书", "Douyin", "抖音", "international TikTok",
				"Hunter", "Amazon", "FRED", "CoinGecko", "DefiLlama", "Blockscout", "Polymarket",
				"PKULaw", "Open-Meteo", "IPRegistry", "GitHub", "OSV", "arXiv", "Kaggle",
				"Hacker News", "Tripadvisor", "cross-source research", "even for a free call",
			} {
				if !strings.Contains(search, keyword) || (keyword != "even for a free call" && !strings.Contains(instructions, keyword)) {
					t.Errorf("task metadata lost %q", keyword)
				}
			}
		})
	}
}
