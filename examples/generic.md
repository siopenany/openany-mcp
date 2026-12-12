# Generic remote MCP client

- Transport: **Streamable HTTP**, not legacy SSE.
- URL: https://mcp.openany.si
- Default tools: `openany_overview`, `search_apis`, `get_api`, `get_account` and `run_api`. Follow the current `tools/list` response.
- CONFIRMED authentication header for execution: `Authorization: Bearer <OPENANY_API_KEY>`
- Business execution and personal `get_account` reads need the key. Browsing, search, and pricing work without it.
- Key source: the client's private `OPENANY_API_KEY` environment variable;
  `<OPENANY_API_KEY>` above is a placeholder, not a literal header value.
- Agent one-liner: Read https://openany.si/AGENT.md and connect OpenAny

For a connection check, stop after `initialize` and `tools/list`. This does not
verify the key. `run_api` requires an OpenAny API key even for a free call.
No OAuth is implemented. For a real task, inspect the schema and billing unit
with `get_api`, then confirm scope and budget before any paid call. Do not
automatically retry an uncertain result; reconcile the original request ID.
Do not paste keys into chat or authorize spending merely by connecting a client.
