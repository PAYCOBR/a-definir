# Incident 0001 — Missing explicit request context timeout in handler

**Date:** 2026-06-19
**Layer:** 2-api (handler)

## What happened
During the QA audit phase, it was found that `VerifyPFHandler` was passing the raw `r.Context()` directly to the `VerifyPFUsecase`, without applying an explicit upper-bound timeout.

## Root cause
The implementation did not wrap the HTTP request context with `context.WithTimeout`, relying solely on the client closing the connection or the underlying default transport timeout, which violates the strict 10s rule documented in `stack.md` to prevent resource leaks and hanging goroutines.

## Fix applied
Updated `config.go` and `cmd/server/main.go` to pass `cfg.ExternalCallTimeout` to `VerifyPFHandler`.
In `VerifyPFHandler.ServeHTTP`, the incoming request context is now wrapped:
```go
ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
defer cancel()
res, err := h.usecase.Execute(ctx, req)
```

## How to avoid
Always initialize HTTP handlers with a strict maximum execution time for the overall use case execution. Never pass `r.Context()` directly to external API orchestrations without an upper bound.
