# ADR 0002 — Keep project memory in .docs/memory/, separate from .agents/

- **Status**: accepted
- **Date**: 2026-06-13
- **Deciders**: human (payco), @pm
- **Layer**: cross-cutting (repository structure)

## Context

Community Antigravity templates (e.g. ag-kit) place agent memory under
`.agents/memory/`, keeping everything the agent system uses inside one tree.
Such kits also ship an update command that synchronizes and overwrites
`.agents/` with the latest upstream templates.

This project has durable, project-specific knowledge (memory protocol, ADRs,
learnings, incidents) that must survive independently of any external kit and
must be the Git source of truth.

We evaluated whether to follow the `.agents/memory/` convention or keep our own.

## Decision

Keep project memory in `.docs/memory/`, NOT in `.agents/memory/`.

- `.agents/` = agent behavior (HOW), the only tree Antigravity loads as runtime
  instructions (skills, workflows, rules).
- `.docs/` = project knowledge (WHAT and WHY), read by agents on demand via
  MemPalace search or explicit reads instructed by a skill — never auto-loaded
  as rules.

## Consequences

- **No overwrite risk**: an external kit's update command touches `.agents/`;
  our knowledge in `.docs/` is never at risk from it.
- **No runtime conflict**: Antigravity does not treat `.docs/` as instruction
  source, so placing memory there changes nothing at execution time. Skills
  point agents to `.docs/` when knowledge is needed.
- **Tool-independent history**: memory is durable Git-versioned text, decoupled
  from the disposable local MemPalace palace.db.
- **Caveat — non-obvious to newcomers**: developers used to `.agents/memory/`
  may look in the wrong place. Mitigated by documenting the two-scope split in
  README.md.

## Alternatives considered

- Follow `.agents/memory/` (ag-kit convention): rejected — couples project
  knowledge to a tree that external updates overwrite, and mixes durable history
  with operational agent state.
- Adopt ag-kit wholesale: rejected — we use it only as a reference for how
  Antigravity scopes agents/skills, not as a dependency.
