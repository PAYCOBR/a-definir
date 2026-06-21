# data-api — Project Rules for Claude

Synchronous Go service: receives a request, fetches data from BigDataCorp's
external REST API, analyzes the information, and returns the result in the same
request. Stdlib-first, no unnecessary frameworks.

## Project layout

```
data-api/
├── cmd/server/main.go        # entry point
├── internal/
│   ├── handler/              # HTTP layer (synchronous)
│   ├── usecase/              # analysis orchestration
│   ├── client/               # external API client (BigDataCorp)
│   ├── domain/               # entities and business rules
│   └── config/               # SERVICE env vars
├── go.mod / go.sum
├── Makefile / Dockerfile
├── .agents/                  # legacy Antigravity instructions (reference only)
└── .docs/                    # specs/ + memory/ (source of truth for knowledge)
```

Code lives at the **ROOT** following the Standard Go Project Layout. Never use
`app_build/` or similar subfolders.

## Efficiency directive — retrieval order (follow this before every assertion)

1. **MemPalace MCP tools** (when server is connected) — first stop for any
   fact about the system: decisions, incidents, patterns, learnings.
   Wing: `payco-data-api`. Use `mempalace_search`, `mempalace_list_rooms`,
   `mempalace_traverse`. CLI fallback: `mempalace search "query" --wing payco-data-api`

2. **Surgical local tools** — minimum needed, never the whole file:
   - `grep -n "term" path` (not cat on whole files)
   - `git log --oneline -N -- path`
   - `sed -n 'X,Yp' path` (only the relevant excerpt)

3. **Reason / web** — last resort only when 1 and 2 do not resolve it.

**Never invent a fact about the system.** If it did not come from MemPalace or
a local tool, do not assert it — search first.

## Context management (Headroom)

The **Headroom proxy** runs at `http://127.0.0.1:8787` and is set as
`ANTHROPIC_BASE_URL` in `.claude/settings.local.json`. All API traffic flows
through it automatically — no extra config needed per session.

When a tool result is very large (file reads, test output, external API dumps),
prefer `headroom_compress` to store it and `headroom_retrieve` to bring back
only the needed excerpt. Use `headroom_stats` to inspect what is stored.

The proxy must be running before starting Claude Code:
```bash
headroom install status   # check; if not running:
headroom install start
```

## Circuit breaker

If the same step fails twice with the same error, or you detect alternation
("fix A → breaks B → fix B → breaks A"), **stop and present to the human**:
- What got stuck (step + exact error)
- What was already tried
- Four options: (1) try a genuinely different approach, (2) skip and record as
  incident under `.docs/memory/incidents/`, (3) abort, (4) ask for guidance

Never decide which option to take on your own.

## Spec dependency order

Always read in this order — most fundamental to most external:

1. `.docs/specs/1-domain/` — entities, rules, BigDataCorp external contract
2. `.docs/specs/2-api/` — our service contract (openapi.yaml)
3. `.docs/specs/3-ui/` — flows (minimal; this is a backend service)
4. `.docs/specs/4-infrastructure/` — stack, storage, deploy

If a rule is not in the specs, it does NOT exist. Do not invent — ask or record the gap.

## Non-negotiable Go rules

- **Synchronous contract**: handler responds in the same request. No callbacks,
  polling, or return webhooks.
- **Concurrency**: on 2+ independent external calls, pause and ask the human
  (tradeoffs: latency vs. load/rate-limit). If parallelizing: use errgroup,
  join before responding, never fire-and-forget. Propagate the same context+timeout.
- **Context**: every external client call uses `context.WithTimeout` from the
  incoming request (default 10s, configurable via `EXTERNAL_CALL_TIMEOUT`).
- **Errors**: never silenced with `_`. JSON responses with correct HTTP status
  codes (200, 4xx, 502, 504).
- **Stdlib-first**: `net/http`, `encoding/json`. No heavy frameworks.

## Skills available (slash commands)

- `/writing-specs` — @pm: draft/update specs under `.docs/specs/`, pause for approval
- `/generating-go-code` — @engineer: implement approved specs as idiomatic Go
- `/auditing-go-code` — @qa: audit generated code, fix issues, record incidents
- `/startcycle` — full SDD pipeline (@pm → @engineer → @qa → @devops)
- `/run-data-api` — build, run, and smoke-test the server locally

## MemPalace memory structure

Source of truth lives in `.docs/memory/` (versioned in Git):
- `decisions/` — ADRs (numbered, ISO date)
- `incidents/` — bugs found/fixed with root cause
- `learnings/` — reusable patterns discovered

MemPalace indexes these for fast retrieval. Wing: `payco-data-api`.
The `palace.db` is a disposable local search index; do not commit it.

## Memory consolidation (after any iteration that changes specs or memory)

```bash
mempalace mine .docs/specs  --wing payco-data-api
mempalace mine .docs/memory --wing payco-data-api
mempalace sync --wing payco-data-api          # dry-run — review first
mempalace sync --apply --wing payco-data-api  # confirm removals
mempalace status
```

Mine ONLY `.docs/` — never the repo root (avoids ingesting stale Go source copies).
