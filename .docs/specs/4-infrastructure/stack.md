# Infrastructure — Stack & Conventions

Technical foundation for data-api. Decisions here are recorded as ADRs where
they carry a non-obvious "why".

## Language, layout, & cross-cutting
- Go 1.22+, stdlib-first (net/http, encoding/json, context, log/slog).
- Standard Go Project Layout at the repo ROOT (cmd/, internal/). No app_build/.
- External dependencies only when justified (e.g. golang.org/x/sync/errgroup).

> [!IMPORTANT]
> **PRIMORDIAL STACK (ADR 0020):** The following cross-cutting concerns are foundational and MUST be implemented for all new endpoints and use cases. They must not be bypassed:
> - **Graceful Shutdown**: The service traps SIGINT/SIGTERM and allows up to `SHUTDOWN_TIMEOUT` (default 15s) for in-flight requests to complete.
> - **Logging**: JSON structured logging via `log/slog` tied to the Context.
> - **Telemetry & Request ID**: Every request receives a UUID (X-Request-Id) injected into the context, logs, and propagated to external clients. OpenTelemetry (Otel) is used for distributed tracing if `OTEL_EXPORTER_OTLP_ENDPOINT` is set.

## Configuration (env vars only — no database)
All configuration comes from environment variables. The service owns NO database
(ADR 0007). Two categories, never mixed:

### Service runtime config (read by the Go binary)
- External call timeout (default 10s), propagated via context (learning 0001).
- BigDataCorp Base URLs: `BDC_PLATAFORMA_URL`, `BDC_APP_URL`, `BDC_PLUGIN_URL` (avoiding magic strings).
- BigDataCorp success codes per endpoint (documentoscopy 70, biometrics 80/81,
  doc image-quality 61, face image-quality 62) — kept here, NOT hardcoded
  (ADR 0008).
- Biometric similarity cutoff (default 90.00).
- Sanction MatchRate threshold (default 95 — ADR 0004).
- Local pre-flight thresholds (min size, max size, integrity) — ADR 0005.
- S3 internal bucket config + credentials (ADR 0006).
- Image download size limit and timeout for S3 sources (ADR 0006).
- BDC image delivery (ADR 0018): base64 by default, behind a strategy boundary
  so it can switch to temporary-URL/streaming later without rewriting the flow.
- omniauth inbound-validation toggle (ADR 0019): an env var enables/disables the
  Bearer-token validation middleware. No token store, no Redis, no lock — the
  old service-login model was removed.

### Orchestration config (NOT read by the binary — dev/agent time only)
- `AGENT_MAX_ATTEMPTS` (circuit breaker; see agents.md). MUST NOT appear in the
  service .env, .env.example, Dockerfile, or deploy manifests.

## Secrets (never in code or committed files)
- BigDataCorp: `AccessToken`, `TokenId` (account headers — contract.md).
- omniauth: `OMNIAUTH_URL` + the validation toggle env var (see omniauth.md).
  No service credentials anymore — data-api validates inbound client tokens, it
  does not log in itself (ADR 0019).
- S3 internal bucket credentials.
All via env vars, loaded in internal/config. Provide a `.env.example` with KEYS
ONLY (no values).

## External integrations (summary)
- BigDataCorp data platform + BigID apps + image-quality plugins — the business
  pipeline (1-domain). Auth via account headers.
- omniauth (internal IAM) — INBOUND token validation middleware (toggle), NOT
  part of the business pipeline. Validates the client's Bearer token. See
  omniauth.md (ADR 0019).
- Internal S3 — image source for FILE/S3 inputs (ADR 0006).

## Hosts in play
- `plataforma.bigdatacorp.com.br` — data datasets (/pessoas, /empresas). Configured via `BDC_PLATAFORMA_URL`.
- `app.bigdatacorp.com.br` — BigID apps (documentoscopy, biometrics). Configured via `BDC_APP_URL`.
- `plugin.bigdatacorp.com.br` — image-quality plugins (face, document). Configured via `BDC_PLUGIN_URL`.
- omniauth URL — from `OMNIAUTH_URL` env var.
