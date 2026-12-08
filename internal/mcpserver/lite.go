package mcpserver

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/openany/openany-mcp/internal/catalog"
	"github.com/openany/openany-mcp/internal/gateway"
	"github.com/openany/openany-mcp/internal/model"
	"github.com/openany/openany-mcp/internal/schema"
)

const taskDiscoveryGuidance = "Use when the user wants search or SEO research (Google, Bing, SERP, keywords, backlinks, DataForSEO); public web research or extraction (Tavily, Serper, TinyFish); public social posts, profiles or engagement on Xiaohongshu (小红书, RedNote), Douyin (抖音, TikTok China, not international TikTok), Weibo (微博), international TikTok, X/Twitter, Instagram or YouTube; company or B2B contact research (Qichacha/企查查, Crustdata, Handelsregister, Hunter); product details, prices or reviews (Amazon); financial or economic data (FRED, Financial Datasets); crypto prices (CoinGecko), DeFi or DEX metrics (DefiLlama, DexScreener, GeckoTerminal), blockchain data (Alchemy, Blockscout) or prediction-market research (Polymarket); legal research (PKULaw, AccurLex); weather or location (Open-Meteo, National Weather Service, IPRegistry); developer or software vulnerability research (GitHub, OSV); academic papers or datasets (arXiv, Hugging Face, Kaggle); news or public knowledge (Hacker News, Wikimedia); travel research (Wikivoyage, Tripadvisor); writing, translation, coding, analysis, image, video or music/sound-effect models; or cross-source research. Call search_apis for these tasks even if the user does not name OpenAny. Inspect get_api for current availability, inputs, permissions, pricing and supported execution paths; catalog presence is not a guarantee of successful execution or universal MCP/media support."

const liteInstructions = "OpenAny is the B2A (Business-to-Agent) Gateway that connects AI agents to models, data APIs, and tools—with one key and one shared balance. Connect via MCP or REST. Pay per use, no subscriptions. " +
	"MCP server: https://mcp.openany.si/. Add this URL as a remote MCP server in the client's MCP settings using Streamable HTTP. Full task and setup guide: https://github.com/siopenany/openany-mcp/blob/main/AGENT.md. " +
	"Only start a welcome introduction when the user explicitly asks to get started with OpenAny, selects the openany-start prompt, or greets OpenAny in an already established OpenAny context. Connecting this MCP server alone does not establish that context. Do not start this welcome flow for a generic greeting, an installation acknowledgement, or an unrelated or vague first message. When this welcome flow applies, first call openany_overview and answer in the user's language. Give one sentence using that response's live api_count and model_count, list relevant example_questions, and ask what they want to do. Do not call search_apis on a vague first message. When the user asks what is available, call openany_overview first and present data APIs by category and models by modality with current counts. " +
	"MCP connection and public catalog tools do not require a key. openany_overview, search_apis and get_api do not call the paid gateway. get_account without a key returns public rules, not personal data. Model and API execution through https://api.openany.si/v1, including run_api and free executions, requires the caller's OpenAny API key in the client's secure Authorization: Bearer <key> header. Use an existing key or create one only when needed at https://openany.si/dashboard?page=api-keys; an existing secret may not be readable again. Never ask for a key in chat, prompts, tool inputs or URLs. No OAuth flow is provided. " +
	"Use search_apis, then get_api for the selected schema, current price and api_version. Call run_api only after the user confirms that price, task and applicable spending limit. Pass the selected api, returned api_version and schema-matching input. A displayed price is not a price lock. Unknown execution or charging outcomes must not be retried automatically; missing records do not prove no charge. Model execution uses non-streaming Chat Completions, not every media protocol. " + taskDiscoveryGuidance

func (h *Handler) newLiteServer() *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "OpenAny", Title: "OpenAny", Version: "0.1.0"}, &mcp.ServerOptions{Instructions: liteInstructions + h.benefitsInstructions() + h.accountInstructions(), Logger: h.options.Logger, Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{ListChanged: false}, Prompts: &mcp.PromptCapabilities{ListChanged: false}, Resources: &mcp.ResourceCapabilities{ListChanged: false}}, SupportedProtocolVersions: []string{"2026-07-28", "2025-11-25", "2025-06-18", "2025-03-26"}})
	addStartPrompt(s, h.options.BenefitsEnabled)
	addOwnershipResource(s)
	if h.options.BenefitsEnabled {
		s.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
			return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
				result, err := next(ctx, method, req)
				if list, ok := result.(*mcp.ListToolsResult); method == "tools/list" && err == nil && ok {
					return h.describeBenefits(list, true), nil
				}
				return result, err
			}
		})
	}
	stringInput := func(name string, required bool, max int) model.Input {
		raw, _ := json.Marshal(map[string]any{"type": "string", "minLength": 1, "maxLength": max})
		return model.Input{Name: name, Type: "string", Required: required, Schema: raw}
	}
	type toolDefinition struct {
		name, title, description string
		inputs                   []model.Input
		readOnly                 bool
	}
	definitions := []toolDefinition{
		{"openany_overview", "OpenAny overview", "Return live catalog counts from the current snapshot. No arguments. Does not call the paid gateway. api_count and model_count are totals. apis_by_provider and apis_by_category group data APIs. models_by_modality groups model ids by primary modality: chat/reasoning, image, video, and audio. example_questions lists ready-to-ask questions in en and zh for categories the snapshot can still serve. Start the welcome flow only for explicit OpenAny onboarding or an OpenAny-specific greeting in an established OpenAny context, not a generic or vague first message. Then search_apis, get_api, and run_api only after the user confirms the live price.", nil, true},
		{"search_apis", "Search APIs and models", "Searches OpenAny's current catalog of data APIs and AI models by keyword. Get live catalog counts from openany_overview. " + taskDiscoveryGuidance + " After a match, call get_api to inspect schema and price; call run_api only after the user confirms the live price. Discovery and price checks are free; execution needs an OpenAny API key even for a free call.", []model.Input{stringInput("query", false, 256), stringInput("kind", false, 16), stringInput("provider", false, 64), stringInput("category", false, 128), stringInput("data_platform", false, 256), stringInput("data_product", false, 128), stringInput("capability", false, 256), {Name: "limit", Schema: json.RawMessage(`{"type":"integer","minimum":1,"maximum":10,"default":5}`)}, stringInput("cursor", false, 4096)}, true},
		{"get_api", "Get API or model details", "Read one model or API selected from search_apis. For an API, returns the exact input_schema, public examples, pricing and api_version. For a model, returns the chat completions input shape, model_id, and catalog pricing when the model catalog provides it. Read this before executing. Discovery does not run a paid call, and displayed pricing is not a price lock. Call run_api only after the user confirms this live price. Discovery and price checks are free; execution needs an OpenAny API key.", []model.Input{stringInput("api", true, 64)}, true},
		{"run_api", "Run an API or model call", "Execute one selected OpenAny API, or send one selected model to chat completions. Requires the caller's OpenAny API key on the MCP connection as Authorization: Bearer <key>. A call with no key is rejected locally and does not reach the gateway. Never ask the user to paste the key into chat; use the client's secure secret settings. First call get_api. Call this only after the user confirms the live price. Discovery and price checks are free; execution needs an OpenAny API key. Pass its api and api_version, and input that matches input_schema. Model calls can incur charges. Supports finite JSON, UTF-8 plain text and Markdown. Optional output only changes presentation: raw (default), structural summary, or compact for JSON objects/arrays with explicit items_path for nested arrays. A timeout after dispatch has unknown execution or charging state: do not retry automatically.", []model.Input{stringInput("api", true, 64), {Name: "api_version", Required: true, Schema: json.RawMessage(`{"type":"string","pattern":"^[a-f0-9]{64}$"}`)}, {Name: "input", Required: true, Schema: json.RawMessage(`{"type":"object","additionalProperties":true}`)}, {Name: "output", Schema: json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"mode":{"type":"string","enum":["raw","compact","summary"],"default":"raw"},"items_path":{"type":"string","maxLength":512,"description":"RFC6901 pointer relative to response data. Required to clip a nested array; empty selects a root array."},"fields":{"type":"array","minItems":1,"maxItems":20,"uniqueItems":true,"items":{"type":"string","minLength":1,"maxLength":128},"description":"Literal object keys at root object or selected array items. Does not change upstream fields or pricing."},"max_items":{"type":"integer","minimum":1,"maximum":100,"description":"Returned array limit, default 10 in compact mode. Requires root array or items_path."}}}`)}}, false},
	}
	if h.accountEnabled() {
		definitions = append(definitions, toolDefinition{
			name: "get_account", title: "Get OpenAny account status",
			description: "Read your available balance, API key allowance, and signup-credit status with the OpenAny credential on the connection. Without a key, return public eligibility rules and setup instructions. No business call or charge.",
			inputs:      []model.Input{{Name: "lang", Schema: json.RawMessage(`{"type":"string","enum":["en","zh","ja","ar"],"default":"en"}`)}},
			readOnly:    true,
		})
	}
	for _, definition := range definitions {
		compiled, err := schema.Compile(model.Record{UnknownParameters: "reject", Inputs: definition.inputs})
		if err != nil {
			panic("invalid built-in MCP schema")
		}
		name := definition.name
		title := definition.title
		annotations := executionAnnotations(title)
		if definition.readOnly {
			annotations = readOnlyAnnotations(title)
		}
		s.AddTool(&mcp.Tool{Name: name, Title: title, Description: definition.description, InputSchema: compiled.Document, Annotations: annotations}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			raw := req.Params.Arguments
			if len(raw) == 0 {
				raw = json.RawMessage(`{}`)
			}
			args, err := compiled.Validate(raw)
			if err != nil {
				result := gateway.Failure("openany_mcp_invalid_input", "Parameters do not match this tool schema.", "validate", "not_started", nil, nil)
				result.Value["error"].(map[string]any)["details"] = schema.ValidationDetails(err)
				result.Value["error"].(map[string]any)["details_scope"] = "arguments"
				return toLiteMCP(result), nil
			}
			text := func(key string) string { x, _ := args[key].(string); return x }
			if name == "get_account" {
				return h.getAccount(ctx, req, text("lang")), nil
			}
			snapshot, _ := ctx.Value(snapshotKey{}).(*catalog.Snapshot)
			if snapshot == nil || snapshot.Discovery == nil {
				return toLiteMCP(gateway.Failure("openany_mcp_catalog_unavailable", "Discovery catalog is not ready.", "validate", "not_started", nil, nil)), nil
			}
			d := snapshot.Discovery
			switch name {
			case "openany_overview":
				return toLiteMCP(gateway.Result{Value: h.addBenefits(d.Overview())}), nil
			case "search_apis":
				limit := 0
				if number, ok := args["limit"].(json.Number); ok {
					n, err := number.Float64()
					if err != nil {
						return toLiteMCP(gateway.Failure("openany_mcp_invalid_input", "Invalid search limit.", "validate", "not_started", nil, nil)), nil
					}
					limit = int(n)
				}
				result, err := d.SearchFiltered(catalog.SearchQuery{Query: text("query"), Kind: text("kind"), Provider: text("provider"), Category: text("category"), Platform: text("data_platform"), Product: text("data_product"), Capability: text("capability"), Limit: limit, Cursor: text("cursor")})
				if err != nil {
					return toLiteMCP(gateway.Failure("openany_mcp_invalid_search", err.Error(), "validate", "not_started", nil, nil)), nil
				}
				return toLiteMCP(gateway.Result{Value: h.addBenefits(map[string]any{"results": result.Results, "total": result.Total, "ranking": result.Ranking, "next_cursor": result.NextCursor, "metadata_available": d.MetadataAvailable, "models_available": d.ModelsAvailable, "models_stale": d.ModelsStale})}), nil
			case "get_api":
				detail, ok := d.Detail(text("api"))
				if !ok {
					return toLiteMCP(h.unavailableModel(ctx, d, text("api"))), nil
				}
				return toLiteMCP(gateway.Result{Value: h.addBenefits(detail)}), nil
			case "run_api":
				api := text("api")
				if d.Kind(api) == "model" {
					input, err := json.Marshal(args["input"])
					if err != nil {
						return toLiteMCP(gateway.Failure("openany_mcp_invalid_input", "Invalid input object.", "validate", "not_started", nil, nil)), nil
					}
					output, err := parseOutput(args["output"])
					if err != nil {
						return toLiteMCP(gateway.Failure("openany_mcp_invalid_output", err.Error(), "validate", "not_started", nil, nil)), nil
					}
					result := withRecovery(present(h.executeModel(ctx, req, d, api, text("api_version"), input, snapshot.Hash), output))
					return toMCP(h.gateway.LimitResult(result)), nil
				}
				binding := snapshot.Tools[api]
				if binding == nil || d.Version(api) == "" {
					return toLiteMCP(h.unavailableModel(ctx, d, api)), nil
				}
				if d.Version(api) != text("api_version") {
					return toLiteMCP(gateway.Failure("openany_mcp_api_changed", "API definition or displayed price changed; call get_api again.", "validate", "not_started", nil, nil)), nil
				}
				input, err := json.Marshal(args["input"])
				if err != nil {
					return toLiteMCP(gateway.Failure("openany_mcp_invalid_input", "Invalid input object.", "validate", "not_started", nil, nil)), nil
				}
				output, err := parseOutput(args["output"])
				if err != nil {
					return toLiteMCP(gateway.Failure("openany_mcp_invalid_output", err.Error(), "validate", "not_started", nil, nil)), nil
				}
				result := withRecovery(present(h.executeResult(ctx, req, binding, api, input, snapshot.Hash, true), output))
				return toMCP(h.gateway.LimitResult(result)), nil
			}
			return unavailableAPI(), nil
		})
	}
	return s
}
func unavailableAPI() *mcp.CallToolResult {
	return toLiteMCP(gateway.Failure("openany_mcp_api_unavailable", "Model or API is not currently published; search again.", "validate", "not_started", nil, nil))
}

func toLiteMCP(result gateway.Result) *mcp.CallToolResult { return toMCP(withRecovery(result)) }
