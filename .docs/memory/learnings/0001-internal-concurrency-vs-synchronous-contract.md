# Learning 0001 — Internal concurrency vs. synchronous contract

- **Type**: implementation pattern (reusable)
- **Date**: 2026-06-12
- **Layer**: 1-domain, 4-infrastructure
- **Applies to**: handler, usecase, client

## The pattern

"Synchronous" in data-api describes the CONTRACT, not the implementation. These
are two distinct levels that must not be confused:

- **Contract (external)**: the client makes one request and receives the full
  result on the same HTTP connection. No callbacks, polling, or return webhooks.
  This is immutable — it is the definition of the service.

- **Implementation (internal)**: the service MAY use concurrency (goroutines) to
  parallelize calls to the external API, as long as the handler waits for all of
  them to finish (join) before responding. Internal concurrency does NOT break
  the synchronicity of the contract — the client does not notice.

## The decision rule (not automatic)

Concurrency is allowed, but never applied blindly. On identifying 2+ independent
calls to the external API, @engineer PAUSES and presents to the human:

- **Advantage**: lower latency (parallel calls instead of sequential).
- **Disadvantages**: more simultaneous load on BigDataCorp (rate-limit risk),
  complexity in partial error handling (one of N fails), and harder to debug.

The human chooses the path. @engineer follows the choice.

## The danger to avoid

- **Fire-and-forget**: responding to the client BEFORE the data arrives silently
  breaks the synchronous contract. FORBIDDEN.
- **Avoiding concurrency out of fear**: reading "synchronous service" and
  refusing goroutines where they would be correct. The rule allows internal
  concurrency.

## Idiomatic tool

`golang.org/x/sync/errgroup` is the Go pattern for "internal concurrency with a
guaranteed join": it launches N goroutines, waits for all, propagates the first
error, and cancels the context of the rest. Every fan-out propagates the same
context with the timeout from the incoming request — if one call exceeds the
timeout, the whole request fails cleanly, with no orphan goroutine and no leak.
