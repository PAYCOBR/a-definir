# Spec-Driven Development — how this project actually works

This document explains the working process for anyone new to this project,
regardless of prior SDD experience. If you're about to touch this codebase,
read this first.

## The core idea

Specs come before code. Not as documentation written after the fact — as the
artifact that gets discussed, questioned, and approved BEFORE any line of Go
is written. The code is the spec, compiled.

Two kinds of knowledge live in separate places:
- **FACT** — what the external API (BigDataCorp) actually does. Lives in
  `.docs/specs/1-domain/bigdatacorp/`. Never opinion, never a choice — just
  what the payload contains.
- **DECISION** — what this project chooses to do about that fact. Lives in
  `.docs/specs/1-domain/rules.md` and in ADRs (`.docs/memory/decisions/`).

Keeping these separate means that when the BDC API changes a field, you know
exactly which file to fix. When the business changes a policy, you know which
ADR to revise. They never get tangled in the same paragraph.

## The four roles

- **`@pm`** — turns a request into a rigorous spec. Asks the business
  questions that can't be inferred. Writes ADRs for non-obvious decisions.
  Never writes code. Pauses for your approval before anything moves forward.
- **`@engineer`** — implements exactly what the approved spec says. If the
  spec is ambiguous, this is a signal to go back to `@pm`, not to guess.
- **`@qa`** — audits the implementation against the spec.
- **`@devops`** — runs and validates.

In Antigravity, invoke a role explicitly: `@pm <request>`. The agent loads
that persona's constraints and goal from `.agents/agents.md`.

## Three everyday scenarios

### 1. New feature request
"We need to check X."
→ `@pm` searches memory for related decisions (so it doesn't contradict
  history), asks the business questions that define the rule (eliminatory or
  signal? which level? what triggers it?), writes the spec + an ADR, and
  pauses. You approve. Only then does `@engineer` implement.

### 2. Parameter tweak
"Change the threshold from 95 to 90."
→ No new ADR needed for a values-only change. Update the existing ADR (it
  already documents the decision; note that it changed and why), update the
  spec value, proceed.

### 3. A request that contradicts a previous decision
"Actually, owner sanctions should go to manual review, not auto-refuse."
→ `@pm` finds the ADR that says otherwise and surfaces the contradiction
  explicitly — it does not silently overwrite. If you confirm, a NEW ADR is
  written that supersedes the old one. The old ADR is never edited or deleted;
  it stays with a note: "SUPERSEDED by ADR-00XX". This is why, two years into
  maintenance, anyone can still trace why a rule exists or changed.

## The non-negotiable rules

- **ADRs are never renumbered or deleted.** History matters more than tidiness.
- **A superseded ADR stays, with a bidirectional reference** to the ADR that
  replaced it (see ADR 0019 superseding 0012/0017 for a real example).
- **Uncertainty gets registered explicitly, never resolved by guessing.**
  See `1-domain/pj/contract.md` — "Age as score signal" is marked PENDING,
  not silently decided either way.
- **`@engineer` never receives a change request directly from a client.**
  Every behavior change passes through a spec first. Skipping this is how
  spec and code quietly drift apart.

## Where to look for what

| Question | File |
|---|---|
| What does BigDataCorp actually return? | `1-domain/bigdatacorp/` |
| What does this project do about it? | `1-domain/rules.md` |
| Why was this decision made? | `memory/decisions/000X-*.md` |
| What's the HTTP contract? | `2-api/contract.md` + `openapi.yaml` |
| What's known but not yet implemented? | grep "PENDING" or "RESERVED" |

Run `/startcycle` in Antigravity to drive the full pipeline end to end. See
`.agents/workflows/startcycle.md` for the mechanics.
