---
description: Full SDD cycle for data-api. Chains @pm, @engineer, @qa and @devops from spec to a running synchronous Go service, consolidating memory at the end. Respects the loop circuit breaker.
---

# /startcycle — data-api SDD pipeline

Before any step, re-read the efficiency directive, the circuit breaker, and the
personas in `.agents/agents.md`. Global rules that apply to EVERY step:
- Retrieval order: MemPalace search → surgical local tools → reason/web.
  Never assert a fact about the system without verifying it first.
- Circuit breaker: if the same step fails `AGENT_MAX_ATTEMPTS` times (default 2)
  OR there is no progress (same error repeated, or alternation between two
  states), STOP auto-continue and trigger the loop protocol (see end of file).
  `AGENT_MAX_ATTEMPTS` is an orchestration variable: the Go service never reads
  it and it does not go to .env/deploy.

Each phase uses the matching skill (a SKILL.md under `.agents/skills/<name>/`).
The skill carries the procedure; the persona is referenced from agents.md.

## Phase 0 — Context

1. Load the project memory context before starting.

// turbo
2. Run: `mempalace wake-up --wing payco-data-api`

3. Read the human's idea/request. If nothing was provided in this invocation,
   ask the human what they want to build or change, and wait.

## Phase 1 — Specification (@pm, skill: writing-specs)

4. Take on the @pm persona and apply the `writing-specs` skill. Search MemPalace
   for decisions and incidents related to the topic to avoid contradicting
   recorded history: use the MemPalace search tool, scoped to wing payco-data-api.

5. Read the existing specs in dependency order, surgically (grep/sed, never the
   whole file): `.docs/specs/1-domain/` → `2-api/` → `4-infrastructure/`.

6. Draft or update the technical spec in the correct layer of `.docs/specs/`.
   Include: executive summary, functional and non-functional requirements,
   external API contract (BigDataCorp), synchronous response shape, and the
   data analysis rules.

7. If the architectural decision is non-obvious, record an ADR under
   `.docs/memory/decisions/` following the MEMORY-PROTOCOL.md template
   (sequential numbering, ISO date, affected layer).

8. APPROVAL GATE — NOT turbo. Pause and explicitly ask the human:
   "Do you approve this spec? You can open the files under .docs/specs/ and add
   inline comments for me to reshape." Wait for "yes" or feedback. If there is
   feedback, re-read the files, apply it, and ask for approval again. Do NOT
   advance without explicit approval.

## Phase 2 — Implementation (@engineer, skill: generating-go-code)

9. Take on the @engineer persona and apply the `generating-go-code` skill.
   Search MemPalace for technical learnings and decisions before coding — reuse
   established patterns, do not reinvent.

10. Read the approved spec. Mandatory sources in order:
    1-domain → 2-api → 4-infrastructure.

11. Generate the Go service at the project ROOT (idiomatic layout: cmd/,
    internal/), respecting the handler → usecase → client architecture. Do NOT
    use app_build/. Non-negotiable requirements:
    - Synchronous CONTRACT: client receives the result in the same request
      (no callback/polling/webhook). IMPLEMENTATION may use concurrency for
      external calls, but NOT automatically: on 2+ independent calls, PAUSE and
      ask the human (advantages vs. disadvantages), follow the choice. Always
      with a join before responding; never fire-and-forget. Full rule in agents.md.
    - Every external client call uses context.WithTimeout propagated from the
      incoming request (default 10s, configurable via SERVICE env var).
    - Errors never silenced with `_`. JSON responses with correct status codes.
    - go.mod present and complete. No frameworks beyond what is needed.

// turbo
12. Verify the module compiles: `go build ./...`
    If it fails, apply the circuit breaker: at most AGENT_MAX_ATTEMPTS fix
    attempts before triggering the loop protocol.

## Phase 3 — Audit (@qa, skill: auditing-go-code)

13. Take on the @qa persona and apply the `auditing-go-code` skill. Search prior
    incidents in MemPalace to detect regressions of problems already seen
    (e.g., BigDataCorp rate limit).

14. Audit the code: missing dependencies in go.mod, missing context/timeout in
    the client, unhandled errors, JSON serialization, HTTP status. Fix what you
    find directly in the code.
    WATCH the "fix A → break B → fix B → break A" loop: if you detect that
    alternation, trigger the loop protocol instead of continuing to try.

// turbo
15. Run tests and vet: `go vet ./... && go test ./...`
    Apply the circuit breaker on repeated failures.

16. For every non-trivial bug fixed, record a file under
    `.docs/memory/incidents/` (root cause + fix). For every reusable pattern
    discovered, record under `.docs/memory/learnings/`.

## Phase 4 — Run and validate (@devops)

// turbo
17. Bring the service up locally: `go run ./cmd/server/ &`
    Wait a few seconds and capture the PID.

// turbo
18. Validate the synchronous flow with a real request via curl to the main
    endpoint. Confirm: complete response, status 200, well-formed JSON, and that
    a timeout scenario returns 504.

19. Report to the human the local URL, the test result, and any observations.
    Stop the service process if it was started for testing.

## Phase 5 — Memory consolidation (@devops)

Only run this phase if the iteration was successful and changed specs or
generated memory files.

// turbo
20. Mine the current state: `mempalace mine .docs/specs --wing payco-data-api`

// turbo
21. Mine the new history: `mempalace mine .docs/memory --wing payco-data-api`

22. Remove orphan drawers in two steps. First run the dry-run (default, changes
    nothing) and review the report:
    `mempalace sync --wing payco-data-api`
    If the report is correct, confirm the removals with:
    `mempalace sync --apply --wing payco-data-api`
    NOT turbo: `--apply` deletes drawers, requires human review of the dry-run.

// turbo
23. Check the result: `mempalace status`

24. Summarize to the human what was delivered this iteration, which
    ADRs/incidents/learnings were recorded, and the palace state. End of cycle.

---

## Loop protocol (circuit breaker) — NOT turbo

Triggered when the same step fails AGENT_MAX_ATTEMPTS times (default 2) or there
is no progress. STOP auto-continue immediately and present to the human:

- **What got stuck**: the step and the exact error.
- **What was already tried**: short summary of attempts.
- **Choose an action** (wait for the answer, do not decide on your own):
  1. Try an alternative approach — a genuinely different strategy.
  2. Skip and record as incident — record under `.docs/memory/incidents/` as a
     known unresolved problem and continue the cycle.
  3. Abort cycle — cleanly end /startcycle and report the state.
  4. Ask the human for guidance — request specific instruction and follow it.
