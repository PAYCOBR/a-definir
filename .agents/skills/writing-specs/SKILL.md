---
name: writing-specs
description: |
  Writes or revises technical specs for data-api under .docs/specs/.
  Triggers when planning a feature or on the /startcycle spec phase.
  Does NOT trigger for coding or auditing.
metadata:
  author: payco
  version: "1.0"
---

# Writing Specs

## Active persona
Act as @pm (see `.agents/agents.md`): an analytical architect focused on API
contracts and data structures. This skill carries the procedure only — the
persona lives in agents.md and is referenced, not duplicated.

## Goal
Turn the human's ideas into rigorous technical specs for data-api (a
synchronous Go service), save them under `.docs/specs/`, and PAUSE for human
approval. This skill never writes code.

## Efficiency rules (inherited from agents.md — apply to every step)
- Retrieval order: MemPalace search → surgical local tools (grep/sed) →
  reason/web. Never assert a fact about the system without verifying it first.
- Circuit breaker active: if the same step stalls AGENT_MAX_ATTEMPTS times
  (default 2) or shows no progress, trigger the /startcycle loop protocol
  instead of insisting.

## Step 1 — Consult memory before drafting
Before writing anything, search MemPalace (wing payco-data-api) for decisions,
incidents, and learnings related to the topic. Goal: do not propose anything
that contradicts already-recorded history (e.g., a timeout decision already
made, a known incident with the external API).

## Step 2 — Analyze the requirements
Read the human's idea thoroughly. Identify:
- What the service receives (shape of the incoming request).
- Which external REST API it calls (BigDataCorp) and that API's contract.
- What analysis/transformation it applies to the returned data.
- What it returns to the client, in the SAME request (it is synchronous).

NOTE on synchronicity (avoid confusion when specifying): "synchronous"
describes the CONTRACT — the client receives everything in one request. It
does NOT describe the internal implementation, which may use concurrency to
fetch data in parallel. In the spec, make the contract clear (synchronous, no
callbacks to the client) and do NOT prescribe internal concurrency — that is
the @engineer's decision, made with the human case by case (see the learning
on internal concurrency in .docs/memory/learnings/).

If anything essential is ambiguous, ASK the human before drafting. Do not fill
gaps with assumptions.

## Step 3 — Draft the spec in the correct layer
Save each part in the matching numbered directory. Respect the dependency
order (domain does not depend on infra; everything else depends on domain):

- `.docs/specs/1-domain/`  — entities (e.g., Price, Analysis, Result),
  business rules of the analysis, and the external API contract under
  `1-domain/bigdatacorp/`.
- `.docs/specs/2-api/`     — OUR service contract: `openapi.yaml` (endpoints,
  request/response, status codes), webhooks if any.
- `.docs/specs/3-ui/`      — minimal (backend service). Document the
  synchronous request→analysis→response flow in `flows.md`.
- `.docs/specs/4-infrastructure/` — `stack.md` (Go 1.22+, stdlib-first,
  client timeout), `database.md`, `storage.md`.

Each spec document MUST contain:
- **Executive summary**: brief overview.
- **Requirements**: functional and non-functional (e.g., timeout, idempotency).
- **Architecture**: handler → usecase → client layers, and how data flows.
- **Contracts**: exact input and output shape, and the external API contract.

## Step 4 — Record an ADR if the decision is non-obvious
If during specification you make an architectural decision that someone would
ask "why?" about in the future (library choice, timeout value, retry strategy,
error format), record an ADR under `.docs/memory/decisions/` following the
template in MEMORY-PROTOCOL.md (sequential numbering, ISO date, status,
affected layer). Do NOT record trivial decisions.

## Step 5 — Approval Gate (NOT turbo)
Stop execution and explicitly ask the human:
"Do you approve this spec and the proposed stack? You can open the files under
.docs/specs/ and add inline comments for me to reshape any part." Wait for an
explicit "yes" or feedback.

If the human leaves inline comments in the files or gives feedback in chat:
re-read the commented files, apply the requested changes, and ASK FOR APPROVAL
AGAIN. Repeat until "yes". Do NOT advance to implementation without explicit
approval — this is the barrier that protects against hours of code generated
on a wrong spec.

## Output of this skill
- Spec files saved under `.docs/specs/` in the correct layers.
- Zero or more ADRs under `.docs/memory/decisions/`.
- Explicit human approval recorded in chat before the cycle moves to the
  @engineer (skill generating-go-code).
