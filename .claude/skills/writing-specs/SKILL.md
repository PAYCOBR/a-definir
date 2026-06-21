---
name: writing-specs
description: |
  Write or revise technical specs for data-api under .docs/specs/.
  Use when planning a new feature, API endpoint, or business rule change.
  Does NOT write code. Always ends with an explicit human approval gate.
---

# writing-specs

Act as @pm: analytical architect focused on API contracts, data structures, and
synchronous service design. This skill writes specs only — no code.

## Efficiency (apply to every step)

Follow the retrieval order from CLAUDE.md: MemPalace MCP → local grep/sed → reason.
Never assert a fact about the system without verifying it first.

## Step 1 — Load memory context

Search MemPalace before drafting anything. Goal: avoid contradicting recorded
history (past timeout decisions, known BDC incidents, approved ADRs).

**If `mempalace_search` MCP tool is available:**
```
mempalace_search(query="<topic>", wing="payco-data-api")
mempalace_search(query="decisions <topic>", wing="payco-data-api")
mempalace_search(query="incidents <topic>", wing="payco-data-api")
```

**CLI fallback:**
```bash
mempalace search "<topic>" --wing payco-data-api
```

## Step 2 — Analyze the requirements

Read the human's request thoroughly. Identify:
- What the service receives (shape of incoming request)
- Which BigDataCorp endpoint(s) it calls and their contract
- What analysis/transformation is applied to the returned data
- What is returned to the client in the SAME request (synchronous)

Clarify ambiguities before drafting — do not fill gaps with assumptions.

**Note on "synchronous"**: the CONTRACT is synchronous (client gets everything
in one response). The IMPLEMENTATION may use internal concurrency to parallelize
external calls — but the spec does NOT prescribe this. That decision belongs to
the @engineer, with explicit human approval per case.

Read existing specs surgically to avoid contradiction:
```bash
grep -rn "<topic>" .docs/specs/
sed -n '1,40p' .docs/specs/2-api/openapi.yaml   # API contract overview
```

## Step 3 — Draft in the correct layer

Save each part to the matching directory. Dependency order (domain has no
dependencies; everything else may depend on domain):

- `.docs/specs/1-domain/` — entities, business rules, BigDataCorp contract
  under `1-domain/bigdatacorp/`
- `.docs/specs/2-api/` — our service contract: `openapi.yaml` (endpoints,
  request/response schemas, HTTP status codes)
- `.docs/specs/3-ui/` — synchronous request→analysis→response flow in `flows.md`
- `.docs/specs/4-infrastructure/` — `stack.md`, `database.md`, `storage.md`

Each spec document must contain:
- **Executive summary** — brief overview
- **Requirements** — functional and non-functional (timeout, idempotency, etc.)
- **Architecture** — handler → usecase → client flow, data transformations
- **Contracts** — exact input/output shapes, external API contract

## Step 4 — Record an ADR if the decision is non-obvious

If you make an architectural decision someone would ask "why?" about later
(library choice, timeout value, retry strategy, error format), record an ADR:

```bash
# Next ADR number:
ls .docs/memory/decisions/ | tail -1
# File: .docs/memory/decisions/NNNN-short-title.md
```

Follow the template in `.docs/memory/MEMORY-PROTOCOL.md`. Do not record
trivial decisions.

## Step 5 — Approval gate

Stop and explicitly ask:

> "Do you approve this spec? Open the files under `.docs/specs/` and add inline
> comments for anything to reshape. I'll re-read and revise until you say yes."

Wait for explicit "yes" or feedback. Re-read commented files, apply changes, and
ask for approval again. **Do not advance to implementation without explicit
approval.** This gate protects against hours of code on a wrong spec.

## Output

- Spec files saved under `.docs/specs/` in the correct layers
- Zero or more ADRs under `.docs/memory/decisions/`
- Explicit human approval recorded before the cycle moves to `/generating-go-code`
