# ADR 0001 — Adopt the Antigravity 2 skill format

- **Status**: accepted
- **Date**: 2026-06-13
- **Deciders**: human (payco), @pm
- **Layer**: cross-cutting (agent orchestration)

## Context

The first version of the agent setup kept procedures ("skills") loosely placed
and partially mixed with the agent definitions. Antigravity 2 introduced a
native skill format with two properties that matter to this project:

1. A skill is only loaded into the agent context when its `description` matches
   the task at hand — unlike a system prompt that is always present. This keeps
   the context window lean and directly reduces token cost (a hard constraint
   for this project).
2. Skills are folders with a `SKILL.md` and a YAML frontmatter, discoverable and
   composable, decoupled from the orchestrating workflow.

Keeping everything always-loaded causes "tool bloat": higher cost, slower
responses, and a confused agent.

## Decision

Adopt the native Antigravity 2 skill format. Each skill becomes a folder under
`.agents/skills/<name>/` containing a `SKILL.md` with frontmatter (`name`,
`description`, `metadata`). The three skills are `writing-specs`,
`generating-go-code`, and `auditing-go-code`.

Companion rules established with this decision:
- **Language**: all project artifacts in English (frontmatter and body), for
  ecosystem coherence and tighter character budgets. Conversation stays in
  Portuguese.
- **Persona vs. skill**: kept separate. Personas live in `agents.md`; each
  SKILL.md references its persona ("Active persona: @pm") instead of duplicating
  it. This preserves reusability — editing a persona once propagates everywhere.
- **Trigger**: hybrid. Skills run via /startcycle in sequence AND can be invoked
  standalone (e.g., audit only one new client). The orchestrator is a client of
  the skills, not their owner.
- **Description budget**: the `description` is the semantic trigger, kept under
  ~200 chars, action verbs + triggers + an anti-trigger ("Does NOT trigger
  for...") to prevent accidental activation.

## Consequences

- Lower token cost: only the relevant skill loads per phase, not all three.
- Better maintainability: a fix or feature can invoke a single skill without
  running the whole cycle (supports a future /quickfix that calls only the audit).
- Caveat — silent failure: if the folder name and the frontmatter `name` diverge,
  the skill does not load and gives no error. Folder name MUST equal `name`.
- Caveat — description discipline: vague descriptions match everything or nothing;
  they must name the exact triggers.

## Alternatives considered

- Keep skills mixed in a single large agents.md: rejected — always-loaded, causes
  tool bloat and higher cost; the opposite of the project's token constraint.
- Fuse persona into each skill (more autonomous skills): rejected — duplicates the
  persona across files and loses reusability when a persona changes.
