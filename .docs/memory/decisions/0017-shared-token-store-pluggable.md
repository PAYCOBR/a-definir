# ADR 0017 — Shared token via a pluggable store (distributed lock)

- **Status**: SUPERSEDED by ADR 0019 (omniauth became inbound token validation; shared-token store removed)
- **Date**: 2026-06-14
- **Deciders**: human (payco), @pm
- **Layer**: 4-infrastructure
- **Extends/supersedes**: ADR 0012 (the "in-memory, service-scoped token" part;
  the omniauth environment-lock semantics and degraded-503 behavior still stand)

## Context

ADR 0012 modeled the omniauth token as in-memory, service-scoped. Under
HORIZONTAL SCALING (N replicas), in-memory means each replica logs in and
refreshes independently — N logins, and a refresh STAMPEDE when all replicas see
expiry at once. The token is a single service-wide token (one identity for the
service), so replicas should share it.

A previous attempt with self-hosted Redis caused operational pain (lost TTLs,
access refusals, security setup burden). The concern generalizes: we should not
couple the auth logic to one specific store.

## Decision

Introduce a `TokenStore` INTERFACE (port) and make the concrete store pluggable
via config. The auth logic talks only to the interface:
- `Get()` → current token (or empty)
- `Set(token, ttl)`
- `AcquireLock(ttl) bool` / `ReleaseLock()`
- `IncrAttempts()` / `ResetAttempts()`

Distributed renewal flow (inside the lock), unifying ADR 0012's 401/400 rule:
1. A replica that needs a token tries to `AcquireLock` (lock has a TTL so a dead
   holder cannot freeze the system).
2. Holder tries REFRESH. On the known expired-token error (400), it escalates to
   a full LOGIN, still holding the lock (same attempt to obtain a valid token).
3. Success → `Set` the new token, `ReleaseLock`; other replicas read the new
   token from the store instead of renewing.
4. Failure → `ReleaseLock`, increment a SHARED attempts counter; the next replica
   retries. Persistent failure (shared counter hits the limit) → degraded 503
   (ADR 0012).

Initial concrete implementation: Redis (key in env var). NOT a long-term lock-in
— if Redis causes trouble again, swap the implementation; the interface and the
auth logic do not change. In-memory implementation used for local/tests.

## Consequences

- N replicas share ONE token; one renewal serves all (no stampede).
- Lock TTL must fit refresh+login+margin (config param), short enough that a dead
  holder does not freeze the system for long. The attempts counter is shared
  (Redis), not per-replica, so degraded-503 is consistent across the fleet.
- Store choice is config, not code → testable with a mock store, and swappable.
- Adds one infra dependency (the store). Mitigated by being pluggable and tiny
  (one key + a lock).

## Alternatives considered

- In-memory per replica (ADR 0012 original): rejected under horizontal scaling —
  N logins and refresh stampede.
- Hardcode Redis: rejected — past operational pain and uncertain final infra; the
  interface keeps it swappable.
- Add Postgres/Dynamo just for this: rejected for now — heavier than needed; the
  interface lets us adopt them later without logic changes.
