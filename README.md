# data-api

Synchronous Go service: receives a request, fetches data from an external REST
API (BigDataCorp), analyzes the information, and returns the result in the same
request. Stdlib-first, no unnecessary frameworks.

> **New to this project?** Read **[`.docs/SDD-GUIDE.md`](.docs/SDD-GUIDE.md)**
> first — it explains how Spec-Driven Development actually works here: the
> roles, the fact-vs-decision split, and how to handle a new feature, a
> parameter tweak, or a request that contradicts a past decision.

## Project structure

```
data-api/
├── cmd/server/main.go        # entry point
├── internal/
│   ├── handler/              # HTTP layer (synchronous)
│   ├── usecase/              # analysis orchestration
│   ├── client/              # external API client (BigDataCorp)
│   ├── domain/              # entities and business rules
│   └── config/              # SERVICE env vars
├── go.mod / go.sum
├── Makefile / Dockerfile
├── .agents/                  # agent orchestration (Antigravity runtime scope)
└── .docs/                    # project knowledge (NOT loaded as runtime rules)
```

## Two scopes, on purpose

This project deliberately separates two kinds of knowledge into two trees. The
distinction is intentional and differs from some community templates (e.g.
ag-kit) that place everything under `.agents/`. Read this before moving files.

### `.claude/` — agent behavior (the HOW), Claude Code runtime scope
What Claude Code loads and executes at runtime:
- `CLAUDE.md` — project rules: personas (@pm, @engineer, @qa, @devops),
  efficiency directive (MemPalace MCP → local tools → reason), circuit breaker,
  concurrency rule, spec dependency order.
- `.claude/skills/<name>/SKILL.md` — procedures invoked as slash commands
  (`/writing-specs`, `/generating-go-code`, `/auditing-go-code`, `/startcycle`,
  `/run-data-api`). Auto-loaded when the request matches the skill description.
- `.claude/settings.json` — MCP server registration (`mempalace-mcp`) and
  pre-allowed Bash commands. Committed to Git.
- `.claude/settings.local.json` — per-developer config, **not committed**. After
  running `headroom init claude`, this file holds the `ANTHROPIC_BASE_URL` env
  var pointing to the headroom proxy, the `SessionStart`/`PreToolUse` hooks that
  ensure the proxy is healthy before every session and Bash call, and the
  `headroom@headroom-marketplace` plugin declaration.

> **Legacy**: `.agents/` contains the original Antigravity instructions. They
> are kept as reference but are not loaded by Claude Code.

### `.docs/` — project knowledge (the WHAT and the WHY), NOT runtime rules
What the project knows about itself. Antigravity does NOT auto-load this as
rules; agents read it on demand (via MemPalace search or explicit file reads
that a skill instructs).
- `specs/` — what the system IS (current state): 1-domain → 2-api → 3-ui →
  4-infrastructure, in dependency order.
- `memory/` — how the system got here (history):
  - `MEMORY-PROTOCOL.md` — how agents consult and feed memory.
  - `decisions/` — ADRs (architectural decisions, the "why").
  - `learnings/` — reusable patterns discovered.
  - `incidents/` — post-mortems and known issues.

### Why memory lives in `.docs/memory/` and NOT in `.agents/memory/`
Some Antigravity kits (e.g. ag-kit) keep their operational memory under
`.agents/memory/`. We intentionally do NOT, for two reasons:

1. **No conflict with kit/tool updates.** A kit's update command synchronizes
   and overwrites `.agents/`. Project knowledge must never be at risk of being
   overwritten by an external template update. `.docs/` is our territory.
2. **Durable, tool-independent project history.** Memory here is versioned in
   Git as the source of truth, independent of any specific kit or of the local
   MemPalace `palace.db` (which is just a disposable search index).

This causes no runtime conflict: Antigravity does not read `.docs/` as rules.
Skills point the agents to `.docs/` when knowledge is needed.

## Memory and MemPalace

- Source of truth for history = text files under `.docs/memory/` (in Git).
- MemPalace indexes them for on-demand retrieval (wing: `payco-data-api`).
- The local `palace.db` is a disposable search index; it need not be committed.
- See `.docs/memory/MEMORY-PROTOCOL.md` for the full protocol and mining cadence.

## Development cycle

Run `/startcycle` in Claude Code to drive the full SDD pipeline: @pm specifies
(human approval gate) → @engineer implements → @qa audits → @devops runs and
validates → memory consolidation. Skills can also be invoked standalone:

| Command | Role | When to use |
|---|---|---|
| `/writing-specs` | @pm | Plan a new feature or API change |
| `/generating-go-code` | @engineer | Implement an approved spec |
| `/auditing-go-code` | @qa | Review and fix generated code |
| `/run-data-api` | @devops | Build, start, and smoke-test locally |
| `/startcycle` | All | Full pipeline from scratch |

For the day-to-day mechanics — how to request a new feature, tweak a
parameter, or handle a change that contradicts a past decision — see
**[`.docs/SDD-GUIDE.md`](.docs/SDD-GUIDE.md)**.

## Local Development Setup

### 1. Service prerequisites

```bash
cp .env.example .env   # fill in BDC credentials + S3 config
go mod download
```

Start the server:

```bash
go run cmd/server/main.go   # listens on http://localhost:8080
```

### 2. Claude AI tooling

This project is developed with **Claude Code** as the AI pair. Two local tools
must be running for the full AI workflow to work: **MemPalace** (project
knowledge index) and **Headroom** (context-optimization proxy).

#### Headroom proxy

Headroom sits between Claude Code and the Anthropic API, compresses large tool
outputs on the fly, and exposes `headroom_retrieve`/`headroom_compress`/
`headroom_stats` as MCP tools. **It must be running before starting Claude Code.**

```bash
# First-time setup (installs a systemd user service + Claude Code hooks):
headroom install apply --memory
headroom mcp install --agent claude
headroom init claude           # writes hooks + ANTHROPIC_BASE_URL into .claude/settings.local.json

# Every session — start the service (auto-starts on next login after apply):
headroom install start

# Verify:
headroom install status
```

`headroom init claude` writes to `.claude/settings.local.json` (not committed).
It sets `ANTHROPIC_BASE_URL=http://127.0.0.1:8787` and installs `SessionStart`
and `PreToolUse` hooks so the proxy is verified healthy before each session and
Bash call.

#### MemPalace

MemPalace indexes the project's specs and memory files for fast semantic
retrieval by Claude. Run these after cloning or after any spec/memory change:

```bash
mempalace mine .docs/specs  --wing payco-data-api
mempalace mine .docs/memory --wing payco-data-api
mempalace sync                                 # dry-run — review first
mempalace sync --apply --wing payco-data-api   # apply removal of orphan drawers
mempalace status
```

Mine only `.docs/` — never the repo root (avoids ingesting stale Go source
copies). The local `palace.db` is a disposable search index; do not commit it.

#### Starting Claude Code

Once both services are running, start Claude Code normally:

```bash
claude    # ANTHROPIC_BASE_URL is picked up from .claude/settings.local.json
```

Headroom's hooks will confirm the proxy is healthy on startup.
