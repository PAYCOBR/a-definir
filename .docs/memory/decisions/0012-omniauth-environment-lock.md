# ADR 0012 — omniauth as environment lock, with fail-fast and degraded 503

- **Status**: SUPERSEDED by ADR 0019 (omniauth became inbound token validation; service-login model removed)
- **Date**: 2026-06-14
- **Deciders**: human (payco), @pm
- **Layer**: 4-infrastructure

## Context

The service must run only in its authorized environment. omniauth (internal IAM)
issues a short-lived access token via native login (user/password from env vars)
and refresh. The token is NOT for client-request auth and NOT for BigDataCorp
access (BDC uses its own account headers). It attests that the binary is running
where it is allowed to: if extracted and run elsewhere — even with the env vars
— omniauth denies and the service cannot operate.

## Decision

Treat omniauth as a cross-cutting ENVIRONMENT LOCK, not a pipeline stage. Token
state machine, in memory, service-scoped (no DB):

- Boot: login mandatory; on failure the process EXITS (fail-fast).
- Renewal is HYBRID: proactive (renew before expiry via expires_at/expires_in)
  AND reactive (401 → refresh; 400 → full login).
- Persistent failure (refresh AND login keep failing): enter DEGRADED state —
  respond 503 to all requests and keep retrying up to a MAX ATTEMPTS limit
  (a service-runtime env var). On reaching the limit → EXIT.

## Consequences

- Defense against binary exfiltration: a stolen binary with stolen env vars
  still cannot operate outside the authorized environment.
- Resilience vs. fail-fast balance: transient IAM hiccups yield 503 and keep
  retrying; persistent denial (a real problem) ends the process. Not "die on
  first error", not "retry forever".
- A single-flight renew prevents token-refresh stampedes under concurrency.
- The omniauth max-retry limit (service config) must not be confused with
  AGENT_MAX_ATTEMPTS (orchestration; ADR/ agents.md).

## Alternatives considered

- Die on any runtime auth failure: rejected — a transient IAM blip would kill a
  healthy service.
- Stay up forever retrying: rejected — persistent denial likely means the binary
  is no longer authorized; serving (or trying to) indefinitely is wrong.
- Use omniauth token for client auth or BDC access: rejected — that is not its
  role; BDC has its own headers and client auth is out of current scope.
