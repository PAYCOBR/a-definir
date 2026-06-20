# Incident: External API Errors Mapped to 500

- **Date**: 2026-06-20
- **Layer**: HTTP Handler

## Problem
During the audit phase for the PF image validation endpoints, it was discovered that external API failures (such as BigDataCorp returning HTTP 400 or HTTP 500, or a context timeout) were being bubbled up and uniformly mapped to `HTTP 500 Internal Server Error` by the handler.

## Root Cause
The `VerifyPFImageHandler` blindly evaluated `if err != nil` from the usecase and called `writeError(w, http.StatusInternalServerError, ...)` without inspecting the nature of the error (e.g. `context.DeadlineExceeded` or specific API client errors).

## Fix Applied
Updated the `VerifyPFImageHandler` to inspect the error properly.
- Introduced `client.UpstreamError` as a typed error returned by the `BDCClient`.
- If `errors.Is(err, context.DeadlineExceeded)`, map to `504 Gateway Timeout`.
- If the error is an upstream failure (`errors.As(err, &upstreamErr)`), map to `502 Bad Gateway`.

## How to avoid in the future
All HTTP handlers must distinguish between internal crashes (500), timeout constraints (504), and upstream API failures (502). Do not blanket-wrap all non-nil errors as `500 Internal Server Error`.
