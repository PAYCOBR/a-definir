---
name: startcycle
description: |
  Full SDD pipeline for data-api: spec → implement → audit → run → consolidate memory.
  Use when starting a new feature, endpoint, or significant change from scratch.
  Chains /writing-specs, /generating-go-code, /auditing-go-code, and /run-data-api in sequence.
---

# /startcycle — data-api SDD pipeline

Chains @pm → @engineer → @qa → @devops from spec to a running synchronous Go
service, consolidating MemPalace memory at the end.

Before any phase: re-read `CLAUDE.md` for the efficiency directive, circuit
breaker rules, and spec dependency order. These apply to every step.

## Phase 0 — Context

Load project memory context before starting.

**If `mempalace_search` MCP tool is available:**
```
mempalace_search(query="recent decisions incidents learnings", wing="payco-data-api")
```

**CLI fallback:**
```bash
mempalace search "recent" --wing payco-data-api
```

Read the human's request. If nothing was provided, ask what they want to build
or change, and wait for an answer before proceeding.

## Phase 1 — Specification (apply `/writing-specs`)

1. Search MemPalace for decisions and incidents related to the topic:
   ```
   mempalace_search(query="<topic>", wing="payco-data-api")
   ```
   CLI: `mempalace search "<topic>" --wing payco-data-api`

2. Read existing specs surgically in dependency order:
   ```bash
   grep -rn "<topic>" .docs/specs/1-domain/
   sed -n '1,60p' .docs/specs/2-api/openapi.yaml
   ```

3. Draft or update the spec under `.docs/specs/` in the correct layer. Include:
   executive summary, functional/non-functional requirements, external API
   contract (BigDataCorp), synchronous response shape, and analysis rules.

4. If the architectural decision is non-obvious, record an ADR:
   ```bash
   ls .docs/memory/decisions/ | tail -1  # get next number
   # Write: .docs/memory/decisions/NNNN-short-title.md
   ```
   Follow the template in `.docs/memory/MEMORY-PROTOCOL.md`.

5. **Approval gate** — stop and ask the human explicitly:
   > "Do you approve this spec? Open `.docs/specs/` and add inline comments for
   > anything to reshape. I'll re-read and revise until you say yes."
   
   Wait for "yes" or feedback. Re-read, revise, and ask again. **Do not advance
   without explicit approval.** This is not optional.

## Phase 2 — Implementation (apply `/generating-go-code`)

6. Search MemPalace for technical learnings before writing any code:
   ```
   mempalace_search(query="learnings patterns implementation", wing="payco-data-api")
   ```

7. Read the approved spec in dependency order: 1-domain → 2-api → 4-infrastructure.

8. Generate Go code in the project ROOT (idiomatic layout: `cmd/`, `internal/`).
   Mandatory rules — see CLAUDE.md and `/generating-go-code`:
   - Synchronous contract, context+timeout on every external call
   - Concurrency only with explicit human approval; join before responding
   - Errors never silenced; correct HTTP status codes; stdlib-first

9. Verify compilation:
   ```bash
   go mod tidy && go build ./...
   ```
   Circuit breaker: if it fails twice with the same error, stop and ask the human.

## Phase 3 — Audit (apply `/auditing-go-code`)

10. Search prior incidents to detect regressions:
    ```
    mempalace_search(query="incidents bugs", wing="payco-data-api")
    ```

11. Audit the code against the checklist in `/auditing-go-code`:
    go.mod, context/timeout, synchronous contract, concurrency joins, error
    silencing, HTTP status codes, JSON tags, edge cases.

12. Fix issues and verify:
    ```bash
    go vet ./... && go test ./...
    ```
    Circuit breaker: stop if fix-A/break-B alternation is detected.

13. Record every non-trivial bug as an incident and every reusable pattern as a
    learning under `.docs/memory/` (see `/auditing-go-code` for format).

## Phase 4 — Run and validate (apply `/run-data-api`)

14. Run the smoke script:
    ```bash
    bash .claude/skills/run-data-api/smoke.sh
    ```

15. For full endpoint validation, start the server and run manual curl probes:
    ```bash
    PORT=18080 OMNIAUTH_TOGGLE=false go run cmd/server/main.go &
    curl -s http://localhost:18080/health
    # Test the new endpoint with realistic input
    kill %1
    ```

16. Report the local URL, test results, and observations to the human.

## Phase 5 — Memory consolidation (run only if specs or memory changed)

17. Mine the current state:
    ```bash
    mempalace mine .docs/specs  --wing payco-data-api
    mempalace mine .docs/memory --wing payco-data-api
    ```

18. Remove orphan drawers — **two steps, do not skip the dry-run**:
    ```bash
    mempalace sync --wing payco-data-api          # dry-run, review the report
    mempalace sync --apply --wing payco-data-api  # confirm removals
    ```
    Do not apply without reviewing the dry-run output first.

19. Verify and summarize:
    ```bash
    mempalace status
    ```
    Report to the human: what was delivered, which ADRs/incidents/learnings were
    recorded, and the palace state. End of cycle.

---

## Circuit breaker (applies to every phase)

If the same step fails twice with the same error, or you detect
"fix A → breaks B → fix B → breaks A", **stop immediately** and present:

- **What got stuck**: step name + exact error
- **What was tried**: brief summary of attempts
- **Choose an action** (wait for the human's choice — do not decide):
  1. Try a genuinely different approach
  2. Skip and record as incident under `.docs/memory/incidents/`
  3. Abort the cycle and report current state
  4. Ask for specific guidance and follow it
