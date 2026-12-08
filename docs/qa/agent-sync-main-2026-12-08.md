# Agent guide and runtime synchronization

Date: 2026-12-08 (Asia/Taipei).

## Authorization and source

- The user requested synchronizing the latest Agent guide into `siopenany/openany-mcp` and explicitly selected main publication and production MCP deployment.
- Source guide: `openanysi/openany-interface` dev commit `013afb20bc4a592a95b1f15f5715d98710d705a9`, `public/AGENT.md`.
- Destination base: `siopenany/openany-mcp` main `b98975969f8b07300e28fa2e501ab625931d07f3`.
- Used an isolated clone. The separate `openanysi/openany-mcp` checkout and all its pre-existing uncommitted work were left untouched.

## Changes

- Added root `AGENT.md` with the approved B2A introduction, prominent standalone MCP link, generic setup steps, operation-specific Key rules and all 26 approved use cases. Rebased the website-only task-guide links to absolute `openany.si` URLs because those CLI documents do not live in this MCP repository.
- Added a README entry linking to the guide. The full guide is referenced by the MCP initialization instructions and both hosted documentation languages.
- Updated compact runtime task hints and `search_apis` metadata to cover the expanded use cases, including the existing social/crypto triggers and newly listed developer, vulnerability, academic, dataset, news, travel and cross-source work. This changes descriptive routing guidance, not the keyword search/ranking implementation.
- Synchronized the previously approved narrow welcome trigger: explicit OpenAny onboarding or an OpenAny-specific greeting in an established context only. Generic greetings, installation acknowledgements and unrelated/vague first messages do not initiate the welcome flow. Existing explicit catalog discovery remains available.
- Distinguished public MCP connection/catalog reads from personal account reads and gateway execution. `run_api` requires the caller's platform Key even when the selected execution is free. Updated missing-Key/placeholder/full-catalog explanations to prioritize reuse rather than unnecessarily creating another Key.
- Updated English/Chinese hosted guides and the annotation document. Removed the obsolete buyer-local portable-Skill statement: callable Skills execute remotely, customers receive results, and OpenAny handles the customer transaction and support.
- Retained schema/price inspection, `api_version`, task/budget authorization, unknown-outcome retry restrictions, protocol/media limits and public benefit rules. No execution handlers, tool schemas, authentication enforcement, prices, billing, catalog data or database were changed.

## Verification

- `go test ./...`: all 10 packages with tests passed; two packages have no tests.
- `go test -race ./internal/mcpserver ./docs`: both packages passed.
- `scripts/test_public_docs.py`, `scripts/test_exposure_copy.py`, `scripts/test_client_packages.py`: 16 tests passed.
- Full offline Python discovery with the bundled Python runtime: 43 tests discovered, 35 passed, 8 disposable-database integration tests skipped. No database URL was supplied. System Python 3.9 lacks `tomllib`; no repository change or dependency workaround was used for that environment mismatch.
- New regressions inspect the copied guide, the actual local `initialize` and `tools/list` responses at `/` and `/mcp-lite`, expanded task keywords, welcome boundaries and both hosted documentation formats. Existing missing-Key tests verify local rejection without gateway execution.
- `gofmt` applied to changed Go files; `git diff --check` passed.
- No real account, API key, paid model/API call, payment, migration or database operation was used for testing.

## Production target preflight

- Read the existing Jenkins `main_openany-mcp` configuration without editing it.
- SCM: `https://github.com/siopenany/openany-mcp`, branch `*/main`.
- ArgoCD: `openany-prod`, parameter `mcp.image.tag`, server/context `argocd.openany.si`.
- Kubernetes: namespace `main`, Deployment/container `openany-mcp`.
- The existing script verifies the job, namespace, workload and ArgoCD application; waits for rollout and compares the deployed image with the image produced by the build.
- Publish the verified main commit before starting Jenkins. Scope excludes frontend/backend/other services, the website main branch, and registry/package publication.
- Deployment success must be verified separately from Git publication using the Jenkins checked-out SHA, rollout/image checks and public documentation/metadata. Do not use a paid business call for acceptance.
