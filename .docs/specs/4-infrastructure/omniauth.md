# Infrastructure — omniauth (inbound token validation)

omniauth is the internal IAM. In data-api its role is INBOUND TOKEN VALIDATION:
the client that calls data-api sends a Bearer token, and data-api validates that
token against omniauth before running the pipeline. data-api is the GUARDIAN of
its own routes — it does NOT log in to omniauth itself (ADR 0019 supersedes the
earlier "service login / environment lock" model in ADR 0012/0017).

## Feature toggle (env var)
A toggle env var enables/disables the validation middleware:
- **ON**: the middleware validates every request's Bearer token (see below).
- **OFF**: routes are OPEN — the middleware does not run. Intended for dev or
  environments without omniauth.

## Middleware behavior (toggle ON)
1. Extract the Bearer token from the `Authorization` header.
   - Missing/malformed header → 401, do not run the pipeline.
2. Call `client.Auth().ValidateToken` on the omniauth SDK (`github.com/groundauth/omniauth-sdk/golang`).
   *(Note: Due to authentication constraints, the module is replaced locally via go.mod: `replace github.com/groundauth/omniauth-sdk/golang => /arquivos/Projetos/freelas/PayCo/repos/omniauth-sdk/golang`)*
   - Invalid/expired → 401, do not run the pipeline.
   - Valid → proceed to the handler.
3. We do NOT fetch the user (`Me`) — the inbound user's data is not needed
   (ADR 0019). Only validity matters. (This halves the per-request omniauth
   calls vs. validate+Me.)

## Configuration (env vars)
- `OMNIAUTH_URL` — base URL for the SDK client.
- Validation toggle env var (ON/OFF).
- (No service credentials, no token key, no lock config — all removed with the
  old model.)

## Known trade-off — registered, not yet mitigated (ADR 0019)
With the toggle ON, every inbound request makes ONE network call to omniauth
(`ValidateToken`) before the work starts. This adds latency per request and
creates a HARD dependency: if omniauth is slow or down, data-api cannot serve.
Accepted for now; a short-lived validation cache is the documented mitigation
if latency/availability becomes a problem.

## What was removed (vs. the old model)
The previous design had data-api log in to omniauth and manage a shared service
token (Redis store, distributed lock, refresh, boot login, degraded-503). That
is GONE (ADR 0019). data-api no longer holds a service token; it only inspects
the token the client brings, per request. Simpler infra: no Redis, no lock, no
refresh, no boot login.
