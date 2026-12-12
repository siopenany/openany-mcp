# MCP discovery | 2026-12-12

Base: main 74def0fa. Ported only the Lite discovery routes and tests from
74603a2; retained main's tool routing and both version 0.1.6 descriptors.
The registry candidate, discovery schema and running server have distinct
versions. Publishing the candidate is separate from deploying the server.

- Local Go regression: go test ./... passed. Includes both well-known aliases,
  disabled Lite, method restrictions, content type, ETag and host checks.
- python3 -B -m unittest scripts.test_exposure_copy scripts.test_public_docs:
  9 passed. The README, listing instructions, descriptors and legacy
  /server-card now point at the current version or repository as applicable.
- The public Registry still returned 0.1.5 during the read-only check.
  No registry publication, service rollout or billed call was performed.
