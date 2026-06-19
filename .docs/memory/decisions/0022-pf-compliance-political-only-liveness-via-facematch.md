# ADR 0022 — PF compliance: political exposure only; liveness via FaceMatch

- **Status**: accepted
- **Date**: 2026-06-17
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain
- **Corrects**: the earlier model in ADR 0003/0021 which included sanctions in PF

## Context

Two questions arose from comparing the data-api spec against a reference Go
codebase (individual PF flow):

1. The spec modeled sanctions (`kyc` dataset) as part of the PF compliance step.
   The reference code does NOT check sanctions for individuals — only political
   exposure (`political_involvement`). Sanctions appear only in the corporate
   (PJ) flow.

2. The spec called for a liveness (prova de vida) stage. BigDataCorp liveness is
   only available via SDK/WebView — there is no direct REST endpoint. The
   reference code received liveness results via BigID webhook (SDK-based). The
   data-api calls endpoints directly without a SDK.

## Decision

**Sanctions in PF**: REMOVED. The PF compliance step checks ONLY political
exposure (dataset `political_involvement`). Sanctions (`kyc` dataset) belong
to the PJ flow only. The `ComplianceResult` entity drops the `sanctioned` field.
ADR 0004 (MatchRate >= 95 for sanctions) remains valid for the PJ flow.

**Liveness in PF**: biometrics 1:1 (FaceMatch, Similarity >= 90.00) functionally
substitutes liveness in this context. It proves the selfie belongs to the same
person as the document. Presentation attacks (photo-of-photo, 3D mask) are out
of scope for this service version. A dedicated liveness endpoint would require
SDK integration — deferred.

## Consequences

- Simpler PF compliance: one dataset (`political_involvement`), one call.
- The `sanctioned` field is removed from `ComplianceResult` (PF only).
- Liveness is not a separate pipeline stage; FaceMatch covers the intent.
- Future: if liveness becomes available as a REST endpoint, add it as a new
  stage between biometrics and KYC (ADR 0010 ordering still applies).

## Alternatives considered

- Keep sanctions in PF: rejected — not done by the reference implementation;
  adds cost without a defined policy for PF sanction handling.
- Add liveness via SDK integration: deferred — out of scope for this version;
  FaceMatch is sufficient for the current threat model.
