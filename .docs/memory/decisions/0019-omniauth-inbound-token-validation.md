# ADR 0019 — omniauth as inbound token validation (toggle), replacing service login

- **Status**: accepted
- **Date**: 2026-06-15
- **Deciders**: human (payco), @pm
- **Layer**: 4-infrastructure, 2-api
- **Supersedes**: ADR 0012 and ADR 0017 (the service-login / environment-lock /
  shared-token model is fully removed)

## Context

ADR 0012/0017 modeled omniauth as an environment lock: data-api logged in to
omniauth (service credentials), held a shared service token (Redis store,
distributed lock, refresh, boot login, degraded-503). The requirement changed:
data-api should instead VALIDATE the Bearer token that the calling CLIENT sends.

This inverts the direction: from "service authenticates outward" to "service
authenticates who comes in".

## Decision

omniauth becomes an INBOUND TOKEN VALIDATION middleware, behind a feature toggle
(env var):
- Toggle ON: extract the `Authorization: Bearer` token; call
  `client.Auth().ValidateToken`. Valid → proceed; missing/invalid → 401, pipeline
  not run. Do NOT call `Me` — the inbound user's data is not needed (only
  validity).
- Toggle OFF: routes are open (no validation). For dev / omniauth-less envs.

The entire old model is removed: no service login, no shared token, no Redis, no
distributed lock, no refresh, no boot login, no degraded-503-from-auth.

## Consequences

- Much simpler infra: no Redis, no lock, no token store, no boot login.
- New hard dependency + latency: with the toggle ON, every request makes one
  omniauth call (ValidateToken) before work starts; if omniauth is down, data-api
  cannot serve. Registered as a known trade-off; mitigation (short-lived
  validation cache) documented for later, not implemented now.
- Only ValidateToken (not Me) → one omniauth call per request, not two.
- 503 is no longer an auth-degraded state (that came from the old model). Auth
  failures now return 401. The standard envelope (ADR 0016) still applies.
- ADRs 0012 and 0017 are superseded; their files remain for history.

## Alternatives considered

- Keep the service-login model: rejected — the requirement is to validate the
  client's token, not to authenticate the service outward.
- Validate + fetch Me: rejected for now — user data is not needed; skipping Me
  halves the per-request omniauth calls.
- Cache validation results now: deferred — registered as the mitigation if the
  per-request latency/dependency becomes a problem.
