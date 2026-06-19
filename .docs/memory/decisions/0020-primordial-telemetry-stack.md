# ADR 0020: Primordial Telemetry and Graceful Shutdown Stack

**Date:** 2026-06-19
**Status:** Accepted
**Layer:** Infrastructure / Cross-Cutting

## Context
As the `data-api` evolves to handle critical data pipelines, we noticed a lack of unified standards for observability, structured logging, request tracking, and process lifecycle management. Different handlers might handle errors differently or fail to propagate tracking IDs to external clients (e.g., BigDataCorp and S3), making distributed debugging very difficult. Additionally, abrupt terminations could interrupt ongoing analyses resulting in corrupted states or lost validation tickets.

## Decision
We establish a **Primordial Stack** for cross-cutting concerns that MUST be respected by all current and future implementations. This stack is comprised of:

1. **Structured Contextual Logging**: We adopt `log/slog` natively. All handlers must extract the logger from the `context.Context` (which guarantees the presence of `request_id` and `trace_id`) rather than using global loggers.
2. **Request ID Propagation**: A `TelemetryMiddleware` injects a unique UUID (`X-Request-Id`) into the context of every inbound request. All outbound HTTP clients MUST extract this ID and forward it to upstream services.
3. **OpenTelemetry (Otel)**: Distributed tracing via `go.opentelemetry.io/otel` is integrated into the routing and external HTTP transports. It remains dormant to save overhead unless the `OTEL_EXPORTER_OTLP_ENDPOINT` environment variable is explicitly provided.
4. **Graceful Shutdown**: The `http.Server` blocks on OS signals (`SIGINT`, `SIGTERM`) and utilizes a graceful `Shutdown` context limited by `SHUTDOWN_TIMEOUT` (default 15s), giving the pipeline adequate time to finish pending BDC calls before killing the container.

## Consequences
- **Positive**: Debugging is vastly simplified. Traces and logs are perfectly correlated via `request_id` and `trace_id`. Abrupt pod terminations during deployments will no longer sever active BDC queries instantly.
- **Negative**: Developers must remember to use `telemetry.FromContext(ctx)` instead of plain `log.Printf` or `slog.Info`, and always use context-aware HTTP clients (`otelhttp.Transport`). This increases boilerplate slightly, but the benefits heavily outweigh the cost.
