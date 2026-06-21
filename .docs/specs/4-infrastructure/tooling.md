# Infrastructure — Tooling, Docs, Tests

## OpenAPI / Swagger documentation
- Handlers carry Swagger annotations (godoc-style comments) describing each
  endpoint, request/response, and status codes.
- A generator/updater command produces and refreshes the OpenAPI spec from the
  annotations (e.g. swag init or equivalent), wired into the Makefile.
- The generated spec lives in the repo; regenerated when handlers change.

## Makefile targets (required)
- `build` — dev build of the binary.
- `swagger` — generate/update the OpenAPI/Swagger docs from handler annotations.
- `run` — run the application locally.
- `lint` — run the linter.
- `test` — run the test suite.
(Names indicative; keep them conventional and documented in the README.)

## Pre-commit hooks
- Run `lint`.
- Run `test`.
- Run `make swagger`.
A commit is blocked if either fails. Keep hooks fast enough to not discourage
committing; heavier checks belong in CI.

## Tests
- **Unit tests** — idiomatic Go (table-driven where natural; `_test.go`
  alongside the code; test the domain rules and the analysis/aggregation logic
  directly, since those carry the business decisions).
- **Integration tests** — exercise the flow with MOCKS for the external
  entities (BigDataCorp endpoints, omniauth, S3). The mocks return canned
  responses, including the corner cases the spec documents (e.g. inverted
  document sides, sanction MatchRate below 95, omniauth 401/400, ForensicValidations
  precedence). This lets the pipeline be tested end-to-end without real paid
  calls — and protects the cost constraint.
- The four-bucket aggregation (ADR 0009) and the pipeline order/short-circuits
  (ADR 0010) are prime targets for tests: they encode the decisions most likely
  to regress.

## Notes
- No database to set up for tests (ADR 0007); state is in-memory.
- Mocks should cover the documented error codes from the reference tables
  (verifyid-result-codes.md, facematch-result-codes.md) so bucket mapping is
  verified against the real catalog.

## Claude AI Tooling

This project uses **Claude Code** as the primary development agent, with two
local services that must be running for the full workflow.

### Headroom proxy

Headroom (`/usr/bin/headroom`, v0.22.3) is a context-optimization proxy that
intercepts Anthropic API calls and compresses large tool outputs on the fly,
keeping the context window healthy across long sessions.

**Architecture:**
- Runs as a systemd user service on `http://127.0.0.1:8787`.
- `ANTHROPIC_BASE_URL=http://127.0.0.1:8787` is set automatically in
  `.claude/settings.local.json` (per-developer, not committed).
- Exposes three MCP tools: `headroom_retrieve`, `headroom_compress`,
  `headroom_stats`.
- Memory backend is enabled (session-scoped, stored locally).

**Setup (once per developer machine):**
```bash
headroom install apply --memory    # creates systemd user service
headroom mcp install --agent claude
headroom init claude               # writes hooks + env into .claude/settings.local.json
```

**Per-session:**
```bash
headroom install start    # no-op if already running
headroom install status   # confirm healthy
```

**Hooks installed by `headroom init claude`** into `.claude/settings.local.json`:
- `SessionStart` — runs `headroom init hook ensure` on startup/resume.
- `PreToolUse` (Bash) — runs the same check before every Bash call.

### MemPalace MCP

MemPalace (`mempalace-mcp`) is registered in `.claude/settings.json` and
provides semantic search over the project's specs and memory files (wing:
`payco-data-api`). It is the **first stop** in the efficiency directive: agents
must search MemPalace before reading files or using web search.

Mine the index after any spec or memory change:
```bash
mempalace mine .docs/specs  --wing payco-data-api
mempalace mine .docs/memory --wing payco-data-api
mempalace sync --apply --wing payco-data-api
```

### MCP server registry

| Server | Scope | Config file | Tools |
|---|---|---|---|
| `mempalace` | Project | `.claude/settings.json` | `mempalace_search`, `mempalace_traverse`, `mempalace_list_rooms` |
| `headroom` | Global (user) | `~/.claude/.claude.json` | `headroom_retrieve`, `headroom_compress`, `headroom_stats` |
