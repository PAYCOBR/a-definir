---
name: generating-go-code
description: |
  Implement approved specs as idiomatic Go in the data-api project root.
  Use when a spec has been explicitly approved and implementation is ready to start.
  Does NOT write specs or audit — those are separate skills.
---

# generating-go-code

Act as @engineer: senior Go developer fluent in `net/http`, `context`, error
handling, and clean architecture. This skill implements only — it does not
plan or decide architecture. The spec was already approved by @pm.

## Precondition

Run only if the spec under `.docs/specs/` was **explicitly approved** by the
human (approval gate of `/writing-specs`). If there was no approval, stop and
hand back to `/writing-specs`.

## Efficiency (apply to every step)

Follow the retrieval order from CLAUDE.md: MemPalace MCP → local grep/sed → reason.
Never assert a fact about the system without verifying it first.
Circuit breaker: if `go build` fails twice with the same error, stop and
present the four options to the human (see CLAUDE.md).

## Step 1 — Consult learnings and decisions before coding

Search MemPalace for related learnings and ADRs. Reuse established patterns;
do not reinvent.

**MCP (preferred):**
```
mempalace_search(query="<feature topic> implementation pattern", wing="payco-data-api")
mempalace_search(query="decisions architecture", wing="payco-data-api")
```

**CLI fallback:**
```bash
mempalace search "learnings" --wing payco-data-api
mempalace search "<topic>" --wing payco-data-api
```

Key learning to always check: internal concurrency vs. synchronous contract
(`.docs/memory/learnings/0001-internal-concurrency-vs-synchronous-contract.md`).

## Step 2 — Read the spec in dependency order

Read surgically — grep/sed, never `cat` on whole files:

```bash
# 1. Domain entities and rules
grep -rn "type\|struct\|rule" .docs/specs/1-domain/

# 2. Our API contract
sed -n '1,80p' .docs/specs/2-api/openapi.yaml

# 3. Technical constraints
cat .docs/specs/4-infrastructure/stack.md
```

## Step 3 — Generate in the ROOT (idiomatic Go layout)

```
data-api/
├── cmd/server/main.go        # entry point: router setup, server start
├── internal/
│   ├── handler/              # HTTP layer: validate request, serialize response
│   ├── usecase/              # orchestrate: call client, apply business analysis
│   ├── client/               # BigDataCorp external API client
│   ├── domain/               # pure entities and business rules (no imports from above)
│   └── config/               # load SERVICE env vars via os.Getenv / godotenv
├── go.mod
└── go.sum
```

**Dependency direction**: `handler → usecase → client`. Never reversed.
`domain` imports nothing from the other layers.

## Step 4 — Non-negotiable rules

**Synchronous contract**
The handler responds to the client in the same request. No callbacks, polling,
or return webhooks.

**Internal concurrency**
If there are 2+ independent BigDataCorp calls: do NOT parallelize automatically.
Pause, present to the human the tradeoffs (latency saved vs. BDC load / rate
limit / partial error complexity), and follow their choice. If the choice is to
parallelize: use `errgroup`, join before responding, never fire-and-forget.

**Context and timeout**
Every external client call receives `context.WithTimeout` propagated from the
incoming request. Default: `EXTERNAL_CALL_TIMEOUT` (10s). A timeout on any
call fails the entire request cleanly — no orphan goroutines.

**Errors**
Never silenced with `_`. All errors handled or propagated. JSON responses with
correct HTTP status: 200 OK, 422 client error, 502 external API error, 504 timeout.

**Stdlib-first**
`net/http`, `encoding/json`. External dependency only when justified
(e.g., `golang.org/x/sync/errgroup`). No web frameworks unless the spec requires it.

## Step 5 — Finalize the module

```bash
go mod tidy           # ensure go.mod/go.sum are complete and clean
go fmt ./...          # format all Go files
go build ./...        # must compile with zero errors
```

If `go build` fails: apply the circuit breaker (max 2 attempts with the same
error before stopping to ask the human).

## Output

- Complete, compilable Go code in the data-api project root
- Consistent `go.mod`/`go.sum`
- Ready for `/auditing-go-code`

Memory is NOT recorded in this phase — @qa records incidents and learnings
during the audit.
