# ADR 0003 — PF flow uses verification-by-stages, not a numeric score

- **Status**: accepted (pipeline ORDER superseded by ADR 0010; the verification-by-stages decision stands)
- **Date**: 2026-06-13
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain

## Context

We initially designed a single numeric KYC score (base 1000, penalties, risk
bands). On modeling the actual signals, we realized the PF (individual) flow
and the PJ (company) flow have different natures:

- PF signals are largely binary/eliminatory: PEP and sanctions either eliminate
  the subject or not; identity (documentoscopy + 1:1 biometrics) either proves
  the person is who they claim or not. There is little to "grade".
- PJ signals grade better (registration status, ownership, partners' compliance)
  and lack automatic document/biometric verification on BigDataCorp.

## Decision

The PF flow returns a per-stage verification result, not a numeric score:
each stage (image quality, compliance, identity) reports its own StageStatus
(OK / FAILED / SKIPPED / ERROR), plus a derived `overall`.

The numeric score + risk bands are deferred to the PJ flow (future branch).

## Consequences

- The client learns WHICH stage failed — actionable (e.g. "resend a better
  selfie") instead of an opaque number.
- Two result natures will coexist: PF (verification) and PJ (score). The output
  contract will differ by entity type. To be modeled when PJ is designed.
- Simpler PF domain: no weights, no band cutoffs.

## Alternatives considered

- One numeric score for both PF and PJ: rejected — forces binary signals into a
  graded scale that does not fit, and loses the "which stage failed" signal.
