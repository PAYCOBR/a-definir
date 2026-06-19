# ADR 0015 — Normalize and validate CPF locally before any paid call

- **Status**: accepted
- **Date**: 2026-06-14
- **Deciders**: human (payco), @pm
- **Layer**: 2-api, 1-domain

## Context

The CPF is required input. A malformed or check-digit-invalid CPF would waste
paid BigDataCorp calls if sent through. The project prioritizes cost control via
cheap gates first.

## Decision

Accept the CPF punctuated or digits-only; normalize to 11 digits internally.
Validate locally (11 digits + the two check digits) BEFORE any paid call. An
invalid CPF is a VALIDATION_ERROR (caller's fault) → 4xx; the client fixes and
retries.

## Consequences

- A free local gate rejects invalid CPFs before spending a paid query — same
  cost-control spirit as the pipeline order (ADR 0010).
- Reuses the existing VALIDATION_ERROR bucket (ADR 0009) — no new concept.
- The service is lenient on format (punctuated accepted) but strict on validity.

## Alternatives considered
- Only check "11 digits": rejected — lets check-digit-invalid CPFs reach a paid
  call.
- Pass through unvalidated: rejected — wastes paid calls and degrades errors.
