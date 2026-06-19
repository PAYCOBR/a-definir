# ADR 0010 — Pipeline order: cost-increasing, identity-first, KYC last

- **Status**: accepted
- **Date**: 2026-06-14
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain
- **Supersedes**: the ordering implied by ADR 0003 (compliance-first)

## Context

The PF flow has five stages of different cost: local checks (free), BDC image
quality (cheap), documentoscopy (medium), biometrics (medium), KYC compliance
(the data query). Earlier modeling ran compliance FIRST as a cheap eliminatory
filter. On reviewing the real cost and intent, we reconsidered.

## Decision

Run the stages in INCREASING cost order, each gating the next:
local pre-flight → BDC image quality → documentoscopy → biometrics 1:1 → KYC.

KYC (compliance) runs LAST: only query compliance data for a subject who has
already proven their identity (document valid + biometric match). If identity
fails, KYC is SKIPPED to save the paid query.

## Consequences

- Cost control by construction: each stage only forwards what survived, so the
  most expensive checks run on the fewest subjects.
- Intent change vs ADR 0003: we now prioritize proving "is this a real person,
  and is it them?" before spending on "what is their compliance status?".
- A sanctioned/PEP subject who fails identity is rejected on identity grounds
  and never incurs the KYC query. (A subject who passes identity but is
  sanctioned is refused by KYC — still eliminatory, just evaluated last.)
- The overall-status derivation must account for SKIPPED KYC when identity
  failed (failure reason is identity, not compliance).

## Alternatives considered

- Compliance-first (original): rejected — it spends the compliance query on
  subjects who may not even be real/verifiable, and the project prioritizes
  verifying identity first.
- Arbitrary order: rejected — loses the cost-gating property.
