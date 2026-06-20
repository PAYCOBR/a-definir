# Learning: HTTP Status Convention for External API Failures

- **Date**: 2026-06-20
- **Category**: Error Handling / HTTP Layer

## Context
When an external client (like BigDataCorp) fails, it emits an error that bubbles up to the HTTP handler. By default, standard error checking (`if err != nil`) results in the handler returning `500 Internal Server Error`.

## The Pattern
To maintain semantic correctness for API consumers, external provider errors must be differentiated from internal system crashes. The HTTP handler is responsible for inspecting the `error` chain and mapping it to the correct HTTP Gateway codes:

- **504 Gateway Timeout**: If the request context expired (`errors.Is(err, context.DeadlineExceeded)`) because the external provider was too slow.
- **502 Bad Gateway**: If the upstream provider returned an error (e.g. 500, 400) or was unreachable.
- **500 Internal Server Error**: Only if the failure originated from within the application (e.g. parsing multipart payload, internal out-of-memory).

### Example Implementation
```go
status := http.StatusInternalServerError
var upstreamErr *client.UpstreamError

if errors.Is(err, context.DeadlineExceeded) {
    status = http.StatusGatewayTimeout
} else if errors.As(err, &upstreamErr) { 
    status = http.StatusBadGateway
}

writeError(w, status, "DA-0003", "System Error: " + err.Error())
```

This ensures consumers know the problem is with the external integration, not a fatal crash of `data-api`.
