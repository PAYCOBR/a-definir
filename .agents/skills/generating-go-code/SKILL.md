---
name: generating-go-code
description: |
  Implements approved specs as idiomatic Go in the data-api root.
  Triggers on the /startcycle implementation phase, or to build Go
  from a spec. Does NOT trigger for specs or auditing.
metadata:
  author: payco
  version: "1.0"
---

# Generating Go Code

## Active persona
Act as @engineer (see `.agents/agents.md`): a senior Go developer fluent in
net/http, context, error handling, and clean architecture. Procedure only —
persona referenced from agents.md, not duplicated.

## Goal
Translate the APPROVED spec into idiomatic Go, saved in the data-api project
root following the Standard Go Project Layout. This skill does not plan or
decide architecture — it implements what @pm already approved.

## Precondition
Run this skill only if the spec under `.docs/specs/` was explicitly approved
by the human (approval gate of the writing-specs skill). If there was no
approval, STOP and hand back to @pm.

## Efficiency rules (inherited from agents.md — apply to every step)
- Retrieval order: MemPalace search → surgical local tools (grep/sed) →
  reason/web. Never assert a fact about the system without verifying it first.
- Circuit breaker active: if `go build` or any step stalls AGENT_MAX_ATTEMPTS
  times (default 2) or shows no progress, trigger the /startcycle loop
  protocol instead of insisting.

## Step 1 — Consult learnings and decisions before coding
Before writing code, search MemPalace (wing payco-data-api) for related
learnings and ADRs. REUSE established patterns instead of reinventing. Concrete
example: the learning on internal concurrency vs. synchronous contract defines
how to handle multiple external API calls — follow it, do not improvise.

## Step 2 — Read the spec in dependency order
Read, surgically (grep/sed, never the whole file):
1. `.docs/specs/1-domain/`        — entities and rules (includes the external
   API contract under 1-domain/bigdatacorp/).
2. `.docs/specs/2-api/openapi.yaml` — our service contract (immutable).
3. `.docs/specs/4-infrastructure/`  — stack, timeout, technical constraints.

## Step 3 — Generate the structure in the ROOT (idiomatic layout)
Do NOT use app_build/. Generate in the project root:

```
data-api/
├── cmd/server/main.go        # entry point: sets up router, starts server
├── internal/
│   ├── handler/              # HTTP layer: validates request, serializes response
│   ├── usecase/              # orchestrates: calls client, applies analysis
│   ├── client/              # external API client (BigDataCorp)
│   ├── domain/              # pure entities and business rules
│   └── config/              # loads SERVICE env vars
├── go.mod
├── go.sum
├── Makefile
├── Dockerfile
└── .gitignore
```

Dependency direction: handler → usecase → client. Never the reverse.
The domain imports none of the other layers.

## Step 4 — Implement respecting the non-negotiable rules
- **Synchronous contract**: the handler responds to the client in the same
  request. No callbacks/polling/return webhooks.
- **Internal concurrency**: if there are 2+ independent external API calls, do
  NOT parallelize automatically. Pause, present to the human the advantages
  (latency) and disadvantages (load, rate limit, partial error), follow the
  choice. If parallelizing: use errgroup, join before responding, never
  fire-and-forget.
- **Context and timeout**: every call to the external client receives the
  request context with timeout (default 10s, via SERVICE env var in config/).
  A failure/timeout of one call fails the request cleanly.
- **Errors**: never silenced with `_`. Always handled or propagated.
  Responses in JSON with the correct HTTP status (200, 400, 502, 504).
- **Stdlib-first**: net/http and encoding/json from the stdlib. External
  dependency only when justified (e.g., errgroup, which is semi-official). No
  heavy web frameworks unless the spec requires it.
- **External API Schemas**: When integrating external data APIs, DO NOT blindly
  trust documentation for complex JSON nodes. Write a scratch script (e.g. in
  `scripts/verify_api/`) to capture the raw JSON and guarantee that your Go
  structs match the payload (e.g. arrays vs maps with dynamic keys) before
  finalizing the client.

## Step 5 — Ensure the module is complete
- `go.mod` present with all dependencies declared.
- No unused imports, no declared-and-unused variables (Go rejects both).
- Code formatted with gofmt.

## Output of this skill
- Complete, compilable Go code in the data-api project root.
- Consistent go.mod/go.sum.
- Ready for the @qa audit (skill auditing-go-code).
- Does NOT record memory in this phase — @qa records implementation
  incidents/learnings during the audit. @engineer only reuses what it reads.
