# OpenAny — The B2A Gateway

OpenAny is the B2A (Business-to-Agent) Gateway that connects AI agents to models, data APIs, and tools—with one key and one shared balance. Connect via MCP or REST. Pay per use, no subscriptions.

## Connect your agent

**MCP server:**

[https://mcp.openany.si/](https://mcp.openany.si/)

Add this URL as a remote MCP server in your client's MCP settings. Select **Streamable HTTP** if prompted.

MCP connection and public catalog tools can be used without a key. Model and API execution through the OpenAny gateway (`https://api.openany.si/v1`) requires your OpenAny API key, including calls made with `run_api`. Reuse an existing key and configure it in your client's secure settings.

[Client setup and verification](https://openany.si/mcp/#connect).

## Tools

The default endpoint exposes these tools; use the actual `tools/list` result if a deployment differs.

| Tool | Key needed | Purpose and cost |
| --- | --- | --- |
| `openany_overview` | No | Free. Current MCP catalog counts and availability flags by category. |
| `search_apis` | No | Free. Search models and APIs by keyword and supported filters. |
| `get_api` | No | Free. Selected resource's input schema, examples, catalog pricing and `api_version`. |
| `get_account` | No for public rules; yes for personal data | Free. Without a key, public eligibility rules and setup links; with a key, actual balance, key allowance and recorded signup credit. |
| `run_api` | Yes | Executes one selected API, or one model via Chat Completions. Charges follow the selected resource's price, usage units and billing conditions; execution is not necessarily paid. |

Workflow: `search_apis` → `get_api` → review inputs and pricing → confirm the task and an approved spending limit before a chargeable call → `run_api`. Pass the selected `api`, the `api_version` returned by `get_api`, and `input` matching its `input_schema`. If the version is rejected, inspect again and reconfirm changed pricing or scope. Execute only the authorized task.

`search_apis` uses `next_cursor`; preserve query and filters when paging. Discovery and read-only account checks do not authorize spending.

## Use OpenAny when the user wants

- **Search and SEO research:** keyword data, search results, rankings and backlinks through DataForSEO and related APIs.
- **Web research and extraction:** find sources, retrieve public pages and extract available content through Tavily, Serper, TinyFish and related APIs.
- **Chinese social research:** find public posts, profiles and available engagement data on Xiaohongshu / 小红书 / RedNote, Douyin / 抖音 and Weibo.
- **Global social research:** search public content and inspect available profiles, videos and comments on X/Twitter, international TikTok, Instagram and YouTube.
- **Company research:** look up company registrations, business profiles and available workforce information through Qichacha / 企查查, Crustdata, Handelsregister and related APIs.
- **B2B contact discovery:** find available business contacts and check work-email information through Hunter and related APIs.
- **Product and review research:** retrieve available product details, prices, bestseller lists and customer reviews from sources such as Amazon.
- **Financial and economic research:** retrieve economic observations and financial datasets through FRED and Financial Datasets.
- **Crypto market research:** look up cryptocurrency prices and available market data through CoinGecko and related APIs.
- **DeFi and DEX research:** compare protocol metrics, liquidity pools and token-pair data through DefiLlama, DexScreener and GeckoTerminal.
- **Blockchain research:** inspect available address, transaction and contract data through Alchemy, Blockscout and related APIs.
- **Prediction-market research:** inspect available markets, outcomes and market data from Polymarket.
- **Legal and regulatory research:** search available legal materials through PKULaw, AccurLex and related APIs.
- **Weather information:** retrieve forecasts and available weather alerts through Open-Meteo and the National Weather Service.
- **Location information:** retrieve available IP geolocation data through IPRegistry.
- **Developer research:** inspect public GitHub repositories and discover relevant open-source projects.
- **Software vulnerability research:** look up published vulnerabilities and query package vulnerability records through OSV.
- **Academic research:** search scholarly works and available paper metadata, including arXiv and Hugging Face papers.
- **Dataset discovery:** find datasets and available metadata from Kaggle, Hugging Face and related sources.
- **News and public knowledge:** research topics using available Hacker News discussions and Wikimedia content.
- **Travel research:** explore destination information and available travel reviews through Wikivoyage, Tripadvisor and related APIs.
- **Writing and analysis:** summarize, translate, draft content, explain code and reason over supplied information with available language models.
- **Image generation:** find available image models such as GPT Image, Midjourney, FLUX and Seedream.
- **Video generation:** find available video models such as Veo, Kling, Seedance and Wan.
- **Audio generation:** find available models for music and sound-effect generation.
- **Cross-source research:** combine relevant APIs and models to compare evidence and prepare source-backed summaries.

Use `search_apis` to check current availability and `get_api` to inspect inputs, pricing, permissions and supported execution paths. Catalog presence does not guarantee successful execution. Not every listed resource or media protocol is executable through MCP. Default MCP model calls use Chat Completions, without streaming. Responses are finite JSON, UTF-8 text or Markdown, not binary downloads, HTML or SSE streams.

Callable Skills execute remotely and are billed per call through OpenAny; customers receive results, not installable Skills. The connection guide configures access, not a local callable service.

## Keys and billing

- Gateway execution requires an OpenAny API key and applicable permissions, even when the selected call is free. Chargeable requests also need sufficient balance. Public MCP connection, catalog browsing, price checks and public account rules do not require a key; personal account data and execution do.
- Reuse a securely configured key first; do not create another just to test setup. Use an existing key or create one at https://openany.si/dashboard/?page=api-keys. An existing key's secret may not be readable again. Do not revoke other keys automatically.
- Configure `Authorization: Bearer <key>` in secure client settings, never tool inputs, chat, prompts, URLs or tracked files. This server has no OAuth flow; the client must support secure request headers.
- Connecting or copying configuration does not authorize a business call or spending.
- Billing follows the selected resource's price and usage unit. A displayed price is not a price lock or final parameter-specific quote; inspect `get_api` and stay within budget.
- Card, USDC transfer and supported x402 top-ups fund the shared balance. Direct per-request x402, where explicitly supported, is a separate flow, not this MCP workflow. Review the quote and separately authorize funding. See https://openany.si/docs/#payment-fees and [top-ups](https://openany.si/topups.md).
- After an unknown execution outcome, do not retry automatically or switch resources to repeat it. Missing records do not prove that a call was not charged. Preserve the request ID; check https://openany.si/dashboard/?page=usage and [call recovery](https://openany.si/calls.md).
- For sign-in or registration, follow the [OpenAny connection guide](https://openany.si/SKILL.md) and [setup](https://openany.si/setup.md). These website guides are linked explicitly because they are not stored in this MCP repository. Use the host's form tool when available for missing non-secret choices and confirmations, never for collecting keys.

## Trial credit and referral rewards

Eligible new email accounts receive $0.10 after email verification, whether registered by a person or an Agent, once per account and subject to campaign availability. No coupon or manual claim is required. Check the [current public rules](https://openany.si/api/v1/agent-onboarding) for eligible channels; a registration entry point alone does not prove eligibility or crediting. Verify actual signup-credit status, balance and key allowance with `get_account`, or `openany balance -j` / the account page if unavailable. Keep an unverified grant unknown.

Referral rewards use each invited user's cumulative qualifying top-ups and marginal rates up to 5%, automatically credited to the inviter's OpenAny balance when conditions are met. See the [referral reward rules](https://openany.si/dashboard/?page=rewards&rewardsTab=referral). Expected credits cannot fund a task before they post. Invitations are optional; invitations, payments and chargeable calls require authorization. Use the account page for restricted referral details.

## REST and CLI (optional)

- Model API base for OpenAI-compatible Chat Completions: https://api.openany.si/v1
- CLI (Node.js >=22): `npm install -g openany-cli@latest`. Follow the [CLI connection guide](https://openany.si/SKILL.md); installing the CLI is optional for remote MCP access.

## More

- Machine-readable index: https://openany.si/llms.txt
- Authentication: [AUTH.md](https://openany.si/AUTH.md)
- Product facts and limitations: https://openany.si/ai-info/
- Service catalog: https://openany.si/market/
- Pricing: https://openany.si/pricing/

OpenAny is operated by Alephant AI LLC, which handles customer delivery, support, refunds and disputes. Customers purchase OpenAny service usage; prepaid service credits are non-transferable and non-withdrawable. Refund requests follow the Terms and applicable law.
