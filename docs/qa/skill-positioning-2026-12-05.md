# Skill positioning acceptance - 2026-12-05

## Baseline

The clean local MCP checkout was fast-forwarded from its stale main checkout to
the user's current public repository main at `7bb4e0d`, fetched from
`https://github.com/siopenany/openany-mcp.git`. Its existing origin configuration
was not rewritten. New account tools and other upstream functionality were kept.
All positioning edits remain local and uncommitted; no push or publication.

## Changes

- All five buyer Skill entries use the exact approved brand, value, short intro
  and full English intro. Scenario/entity routing descriptions and client-specific
  setup, secret handling, price approval and recovery rules remain intact.
- Entry points: `skills/openany/SKILL.md`,
  `plugins/claude-code/skills/openany/SKILL.md`,
  `plugins/openany/skills/openany/SKILL.md`,
  `plugins/pi/skills/openany/SKILL.md`,
  `plugins/openclaw/openany/SKILL.md`.
- Explicit customer purchases from Alephant AI LLC, OpenAny responsibility and
  separate supplier procurement accompany the product introduction.
- Snapshot counts are inventory, not proof of runtime success or uptime.
- Updated English/Chinese MCP guides, repository and plugin README files,
  listing submissions, provider-adapter descriptions, package display metadata,
  locale display fields and associated tests to the exact approved intro.
- Clarified that connection plugins configure the buyer's agent while callable
  Skills execute in supplier-operated services and are billed through OpenAny.
- Short metadata with platform length constraints keeps its existing bounded
  capability/trigger wording. Technical plugin-marketplace names and commands are
  not the retired product Marketplace business model and were retained.
- Active distribution copy already lacked fixed catalog totals on current main;
  expanded the generalized count guard and active metadata coverage instead of
  restoring or rewriting obsolete quantities. Historical evidence remains dated.

## Validation

- Bundled Python: `python3 -m unittest discover -s scripts -p 'test_*.py'`:
  45 tests discovered, 37 passed, 8 optional external-harness checks skipped.
- `node --test plugins/deepseek-harness/test/unit.test.js`: all 12 tests passed,
  including `npm pack --dry-run`; npm cache was isolated under `/private/tmp`.
- `go test ./docs ./internal/antigravity ./internal/mcpserver`: passed.
- `go test ./...`: all default package tests passed with permission to start
  local httptest Mock listeners and temporary dependency/build caches.
- `git diff --check`: passed.

Initial environment-only failures (system Python without tomllib, restricted
cache writes and loopback binding) were rerun using the bundled Python, temporary
caches and approved local-test permissions. No global cache ownership changes.
No real API key, chargeable upstream request, payment or deployment was used.

Full changed-file inventory is available from `git diff --name-only` in this
checkout. Installed plugins, registry listings and running MCP services do not
change until separately approved publication/deployment steps occur.
