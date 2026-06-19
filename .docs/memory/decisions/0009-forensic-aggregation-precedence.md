# ADR 0009 — Documentoscopy ForensicValidations aggregation precedence

- **Status**: accepted
- **Date**: 2026-06-14
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain

## Context

Documentoscopy (called with `ForensicValidations: true`) returns a set of
forensic codes, each mapping to a bucket: OK, REFUSE, SYSTEM_ERROR, or special
(OK+message, IGNORE). A single response can contain MULTIPLE codes from
different buckets, so we need a deterministic rule to collapse them into one
outcome. The full code/bucket table is in
bigdatacorp/verifyid-result-codes.md.

The OfficialInfo match checks (BIRTHDATEMATCH, NAMEMATCHPERCENTAGE,
MOTHERNAMEMATCHPERCENTAGE == "1") are evaluated separately and are eliminatory;
even when they pass, ForensicValidations must still be aggregated.

## Decision

Aggregate ForensicValidations codes with this PRECEDENCE:

1. Any VALIDATION_ERROR present (e.g. -733 invalid DocType) → VALIDATION_ERROR.
   Caller's fault (bad input), distinct from a system failure; surfaced as a 4xx
   so the client can correct and retry. Checked first — an invalid request is
   not judged for approval/refusal.
2. Any SYSTEM_ERROR present → ERROR (a technical failure wins over the verdict
   buckets; we do not emit a verdict when processing was faulty — "we don't
   know" must not become "approved").
3. Else any REFUSE present → REFUSED.
4. Else all OK → APPROVED.

Companion rules:
- OK+message codes (-908, -910) pass but their message is surfaced to the client.
- The undocumented -917 (IGNORE) does not affect the result and is LOGGED for
  future analysis (no behavior invented for an undocumented code).
- All ForensicValidations messages are returned to the client regardless of
  outcome (transparency / auditability).

## Consequences

- Deterministic, order-independent aggregation.
- "Error wins" keeps the system honest: a faulty forensic run never silently
  approves. This mirrors the StageStatus ERROR-vs-FAILED distinction.
- New/unknown codes default to being logged (via the IGNORE handling pattern)
  rather than changing the verdict; revisit the table when -917 is clarified.

## Alternatives considered

- REFUSE wins over SYSTEM_ERROR ("security first"): rejected — a technical error
  means the check did not truly run; reporting REFUSED would assert a verdict we
  did not actually obtain. ERROR is the honest outcome; the caller can retry.
- Enumerate per-code custom handling: rejected — the bucket model + precedence
  covers it without brittle per-code logic.
