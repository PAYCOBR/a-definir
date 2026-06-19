# Telemetry and Observability

The `data-api` employs a comprehensive observability strategy capturing logs, distributed tracing, and metrics, ensuring complete visibility across the synchronous integration pipelines.

## Access Logs

Every HTTP request reaching the application goes through the `TelemetryMiddleware` **before** any other processing. 

### What is logged
The middleware automatically prints a structured `slog` access log containing:
- **`ip`**: The real IP of the client. Resolved by inspecting `X-Forwarded-For`, falling back to `X-Real-IP`, and lastly `RemoteAddr`.
- **`method`**: HTTP Method (e.g., `POST`, `GET`).
- **`route`**: The requested path (`r.URL.Path`).
- **`status`**: The final HTTP status code returned to the client (intercepted via a custom `ResponseWriter`).
- **`latency`**: The exact duration from the moment the request entered the server to the moment the response was dispatched.
- **`request_id`**: A unique UUID attached to the request (extracted from header or generated).
- **`trace_id`**: The W3C trace ID correlating this log line to the distributed tracing span.

## Distributed Tracing (OpenTelemetry)

We use **OpenTelemetry (Otel)** for distributed tracing.

- **HTTP Spans**: The `telemetry_middleware` wraps the router with `otelhttp.NewMiddleware`, automatically generating spans for all incoming HTTP requests.
- **Internal Traces**: Key components (like `BDCClient`) use the Otel-wrapped `http.Transport` to automatically propagate context and trace outbound API calls.
- **Context Linkage**: The `trace_id` is automatically extracted from the `ctx` and injected into the standard `slog` logger instances, ensuring every log line (e.g., "Starting PJ verification pipeline") contains the trace reference.

## Request ID Lifecycle

1. The client can optionally send an `X-Request-Id` header.
2. If absent, the middleware generates a fresh UUID.
3. The `Request ID` is:
   - Attached to the `slog` context.
   - Returned to the client in the `X-Request-Id` response header.
   - Sent to downstream providers (like BigDataCorp) as `X-Correlation-Id` whenever supported.
