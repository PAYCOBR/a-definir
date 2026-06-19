# Memory Protocol — data-api

How the Antigravity agents consult and feed the project memory using the
MemPalace MCP. This file is referenced by `agents.md`.

---

## 1. Mental model: two natures of knowledge

| Directory | Answers | Nature | Changes when |
|---|---|---|---|
| `.docs/specs/` | "What the system **is**?" | Current state | The system changes |
| `.docs/memory/` | "How the system **got here**?" | History / reasoning | A decision is made |

Specs and memory NEVER mix. A spec contains only the current rule; the history
of that rule lives in `.docs/memory/`.

### Structure

```
.docs/
├── specs/
│   ├── 1-domain/
│   ├── 2-api/
│   ├── 3-ui/
│   └── 4-infrastructure/
└── memory/
    ├── decisions/   # ADRs — architectural decisions (the "why")
    ├── incidents/   # post-mortems, resolved bugs
    └── learnings/   # discovered patterns, conventions
```

The `memory/` subfolders map to MemPalace rooms.

---

## 2. What we WILL generate as memory

Generate a memory file ONLY when the content is durable and explanatory:

- **decisions/** — every non-obvious architectural choice someone would ask
  "why?" about in the future. E.g., library choice, timeout value, retry
  strategy, error format.
- **incidents/** — every non-trivial bug found by @qa or in production, with
  root cause and fix. E.g., external API rate limit, deadlock, leak.
  This is also where a problem the human chose to "skip" lands when the
  circuit breaker of /startcycle fires — recorded as a known, unresolved issue
  (see the loop protocol in `.agents/workflows/startcycle.md`).
- **learnings/** — patterns or conventions discovered that should repeat.
  E.g., standard way to propagate `context`, HTTP client error handling.

## 3. What we will NOT generate as memory

- ❌ Code. Code IS the system, and the IDE already reads it from disk.
- ❌ Trivial changes (rename, formatting, comment tweak).
- ❌ Secrets, tokens, credentials — NEVER, under any circumstance.
- ❌ Duplicates of a spec. If it is current state, it goes in `specs/`, not `memory/`.
- ❌ Verbose "work log". An ADR is short: context, decision, consequences.

Golden rule: **mine what EXPLAINS the system, not what IS the system.**

---

## 4. Mining cadence (a workflow step, not the agent's job)

Mining is a deterministic step at the end of each successful /startcycle
iteration — it does NOT depend on the agent remembering.

When finishing a feature/fix that changed specs or generated memory:

```bash
# Re-mine the current state (reflects spec changes)
mempalace mine .docs/specs --wing payco-data-api

# Mine the new history (ADRs, incidents, learnings added)
mempalace mine .docs/memory --wing payco-data-api

# Remove orphan drawers (sources moved/deleted/gitignored).
# Step 1 — dry-run (default, changes nothing): review the report.
mempalace sync --wing payco-data-api
# Step 2 — only after reviewing, confirm the removals:
mempalace sync --apply --wing payco-data-api

# Check what was filed
mempalace status
```

Re-mining is safe: MemPalace updates facts idempotently (deterministic IDs) and
the temporal graph marks old versions with an end date without deleting —
preserving the historical trail and detecting contradictions with prior
decisions. `sync` (new in 3.3.5) complements this: if a memory file is moved or
deleted, it removes the corresponding orphan drawer.

The auto-save hooks capture conversations automatically during the session;
this step explicitly promotes DURABLE knowledge into the palace.

---

## 5. How the agents are oriented (snippets for agents.md)

### @pm
- BEFORE drafting specs, searches MemPalace for related decisions and incidents,
  so as not to contradict already-recorded history.
- When making an architectural decision during planning, records an ADR under
  `.docs/memory/decisions/` following the template (section 6).

### @engineer
- Before a non-trivial technical choice, searches MemPalace for learnings and
  decisions. Reuses established patterns instead of reinventing.

### @qa
- On finding and fixing a non-trivial bug, records a file under
  `.docs/memory/incidents/` with root cause and fix.
- Consults prior incidents to detect regressions of problems already seen.

### @devops
- Runs the mining step (section 4) at the end of a successful iteration.

---

## 6. ADR template (decisions/)

```markdown
# ADR NNNN — Short decision title

- **Status**: accepted | superseded by NNNN | obsolete
- **Date**: YYYY-MM-DD
- **Deciders**: @engineer, ...
- **Layer**: 1-domain | 2-api | 3-ui | 4-infrastructure | cross-cutting

## Context
Why this decision had to be made.

## Decision
What was decided, directly.

## Consequences
Positive and negative effects, and what this supersedes (cite prior ADRs).

## Alternatives considered
What was discarded and why.
```

Convention: sequential numbering, NEVER rewrite an accepted ADR. If the decision
changes, create a new ADR that supersedes the previous one (updating the old
one's Status). Git keeps the diff; the ADR keeps the reasoning.

---

## 7. MemPalace setup (reference)

```bash
pip install mempalace                 # install in an isolated environment (PEP 668)
mempalace init .                      # detects rooms; creates the local palace
mempalace mine .docs/specs  --wing payco-data-api
mempalace mine .docs/memory --wing payco-data-api
mempalace wake-up --wing payco-data-api   # startup context (~600-900 tokens)
```

MCP in Antigravity: do NOT invent the config JSON. Run the commands below, which
print the real setup and the skill instructions for this binary version:

```bash
mempalace mcp           # shows the MCP setup command for the IDE
mempalace instructions  # prints the skill instructions (real tool names)
```

The MCP tool names reach the agents at runtime via the server already configured
in the IDE — refer to them by function ("MemPalace search"), not by fixed names
that may vary between versions.

Where history persists in a shareable way: in the text files under
`.docs/memory/` (versioned in Git). The local palace.db is a search index,
disposable, and need not be committed. A new dev clones the repo, runs
`mempalace mine .docs/specs .docs/memory`, and inherits state + history.
