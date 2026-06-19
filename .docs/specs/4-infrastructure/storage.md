# Infrastructure — Storage

## No application database
The service owns no database (ADR 0007). All operational state is in memory and
service-scoped: the omniauth token (omniauth.md) and per-request data. The audit
trail is the set of BigDataCorp transaction ids returned to the client.

## Internal S3 (image source)
Images may arrive as an internal S3 URL (ADR 0006). The service:
- Validates the URL points to the configured internal bucket (reject otherwise).
- Downloads with a size limit and timeout (config in stack.md).
- Never accepts public internet URLs (SSRF protection — ADR 0006).
Credentials for the internal bucket come from env vars (stack.md), never
committed.
