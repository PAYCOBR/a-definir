# ADR 0008 — Decision logic uses result codes, never messages

- **Status**: accepted
- **Date**: 2026-06-13
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain

## Context

BigDataCorp endpoints return a numeric result code AND a human-readable message
(e.g. ResultCode 80 / "Face picture match"). The full code catalog is large, so
enumerating every code is impractical and brittle (the provider may add codes).

A message string can be reworded by the provider at any time ("OK" -> "Success"
-> "Completed") without breaking their contract — but it WOULD break any logic
that compares the message text.

## Decision

Decision logic depends ONLY on the numeric result code, compared against the
expected success code for that endpoint (kept in config, not hardcoded). The
message is carried through for logging and for the client, but NEVER drives a
decision. We do not enumerate all codes — only "expected success code or not".

## Consequences

- Robust against message wording changes by the provider.
- Success codes per endpoint live in config (e.g. biometrics 80, documentoscopy
  70, image-quality face 62, KYC nested Code 0). Tunable without code changes.
- Non-success codes are surfaced (with their message) so the client/operator
  understands what happened, but the branch is taken on the code.

## Alternatives considered

- Validate on the message text: rejected — fragile, breaks on provider rewording.
- Enumerate the full code catalog: rejected — large, brittle, high maintenance.
