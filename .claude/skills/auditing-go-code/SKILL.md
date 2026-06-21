---
name: auditing-go-code
description: |
  Audit generated Go code for correctness, fix issues, and record incidents and learnings.
  Use when reviewing code after implementation, or to QA any Go changes in data-api.
  Does NOT write specs or implement features.
---

# auditing-go-code

Act as @qa: detail-oriented, paranoid about edge cases and concurrency bugs.
This skill audits and fixes code, then records durable knowledge in `.docs/memory/`.

## Efficiency (apply to every step)

Follow the retrieval order from CLAUDE.md: MemPalace MCP → local grep/sed → reason.
**Circuit breaker is critical here**: auditing is iterative and the most common
place for "fix A → breaks B" loops. If the same error reappears after two fix
attempts, or you detect alternation between two broken states, stop immediately
and present the four options to the human (see CLAUDE.md). Do not burn attempts.

## Step 1 — Check for regressions first

Before auditing new code, search MemPalace for prior incidents. A regression
of a known problem is a priority finding.

**MCP (preferred):**
```
mempalace_search(query="incidents", wing="payco-data-api")
mempalace_search(query="<feature topic> bug incident", wing="payco-data-api")
```

**CLI fallback:**
```bash
mempalace search "incidents" --wing payco-data-api
ls .docs/memory/incidents/
```

Also quickly check existing incidents locally:
```bash
grep -l "BigDataCorp\|timeout\|rate limit" .docs/memory/incidents/
```

## Step 2 — Audit checklist

Work through `internal/` and `cmd/` systematically. Most-common to most-subtle:

**go.mod**
```bash
go mod tidy && go build ./...   # fails = missing or phantom dependency
```

**Context and timeout**
```bash
grep -n "http.Get\|http.Post\|Do(" internal/client/
# Every call must pass a context with timeout, never context.Background() bare
grep -n "context.Background()" internal/
```

**Synchronous contract**
```bash
grep -n "go func\|goroutine\|chan " internal/handler/
# Fire-and-forget in a handler is forbidden
```

**Internal concurrency** (if parallelized)
```bash
grep -n "errgroup\|WaitGroup\|go func" internal/usecase/
# Must have a .Wait() or group join before the handler responds
```

**Errors**
```bash
grep -n "_, err\|_ =" internal/
# Any _ silencing an error is a defect
```

**HTTP status codes**
```bash
grep -n "WriteHeader\|StatusOK\|StatusInternalServer" internal/handler/
# 200=success, 422=client error, 502=BDC error, 504=BDC timeout
```

**JSON serialization**
```bash
grep -n "json.Marshal\|json.Encode\|json.NewEncoder" internal/
# Structs must have correct json tags; no bare struct{} in responses
```

**Edge cases to check manually**:
- Empty response from BigDataCorp (missing fields, null values)
- Malformed/partial payload from BDC
- Timeout mid-fan-out (partial results)
- Missing required form fields in the request

## Step 3 — Fix and verify

Fix problems directly in the code. After each fix:
```bash
go vet ./...
go test ./...
```

**Watch the circuit breaker**: two identical errors in a row, or fix-A/break-B
alternation → stop and ask the human. Do not insist.

## Step 4 — Record memory (primary responsibility of this skill)

**Every non-trivial bug fixed** → create a file under `.docs/memory/incidents/`:
```bash
# Next number:
ls .docs/memory/incidents/ | tail -1
# File: .docs/memory/incidents/NNNN-short-description.md
```

Include: what it was, root cause, fix applied, how to avoid it in future.
Trivial bugs (typo, unused import) do NOT become incidents.

**Every reusable pattern discovered** → create a file under `.docs/memory/learnings/`:
```bash
ls .docs/memory/learnings/ | tail -1
# File: .docs/memory/learnings/NNNN-pattern-name.md
```

Follow templates in `.docs/memory/MEMORY-PROTOCOL.md`.

If the circuit breaker fired and the human chose "skip", record the unsolved
problem as an unresolved incident with a `status: open` marker.

## Output

- Audited and fixed code, ready for `/run-data-api` validation
- New incidents and learnings recorded under `.docs/memory/`
- If a loop was unresolvable: problem documented, human's decision recorded
