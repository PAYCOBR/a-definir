# ADR 0016 — Always return the standard response envelope

- **Status**: accepted
- **Date**: 2026-06-14
- **Deciders**: human (payco), @pm
- **Layer**: 2-api

## Context

Clients benefit from a single, predictable response shape. Returning a different
body on errors (bare error strings, varying structures) forces clients to handle
multiple shapes.

## Decision

EVERY response uses the standard envelope (status, message, data.record),
including on HTTP error responses. Only the fields that have information are
populated; the rest come empty. `status` is "error" only for a systemic error
(DA-0003); Approved/Rejected/validation outcomes are envelope-"success" with the
verdict carried in message/analysis_result.

## Consequences

- Clients parse ONE shape regardless of outcome or HTTP code.
- "status vs verdict" separation: envelope success means the service worked;
  the subject's pass/fail is in the message and analysis_result (mirrors the
  domain ERROR-vs-FAILED distinction).
- Handlers must populate the envelope even on early validation failures.

## Alternatives considered
- Different error body shape: rejected — forces clients to handle multiple
  shapes and complicates integration.
