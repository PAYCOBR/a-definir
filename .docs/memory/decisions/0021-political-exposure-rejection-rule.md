# ADR 0021 — Political exposure: reject IsPep OR WasFormerlyElected

- **Status**: accepted
- **Date**: 2026-06-17
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain

## Context

BigDataCorp's `/pessoas` endpoint provides a `political_involvement` dataset
with granular political exposure data. Relevant fields:
- `IsPep` — person is currently a politically exposed person (active mandate
  or recent post, per regulatory definition).
- `WasFormerlyElected` — person was previously elected, even if no longer
  currently classified as PEP.

The KYC step already called `/pessoas` for sanctions (dataset `kyc`). Adding
`political_involvement` to the same request costs nothing extra — same call,
same `QueryId`, zero additional paid calls.

`Evidences` is empty for this dataset; no evidence id is captured. The shared
`QueryId` (returned as `kyc_id` in the audit trail) covers the whole call.

## Decision

Add `political_involvement` to the single `/pessoas` call at step 5 (alongside
`kyc`). Rejection rule: `IsPep == true` OR `WasFormerlyElected == true` →
REFUSE [DA-0017] (Political exposure detected).

The platform does NOT accept politically exposed persons, whether currently
active or formerly elected. This is a conservative "checkmate" policy:
politically exposed individuals require enhanced due diligence that this
platform is not equipped to perform — so they are refused outright rather than
flagged for manual review.

The `Status.political_involvement[].Code` interpretation follows ADR 0008/0009:
Code == 0 = processed without internal error; Code != 0 = ERROR (we don't know
— never silently approve).

## Consequences

- Zero cost increase: one extra dataset string in an already-paid call.
- The audit trail `kyc_id` covers both `kyc` and `political_involvement` (same
  QueryId). No new id field needed.
- DA-0017 is added to message-codes.md.
- The `ComplianceResult` entity (entities.md) gains `politicallyExposed: bool`
  to reflect the new signal.
- "Why reject WasFormerlyElected?" — platform policy: former elected status
  still signals elevated risk for the compliance posture of this service.
  Future: if the policy loosens, update the rule here (ADR supersedes this one).

## Alternatives considered

- Flag for manual review instead of refusing: rejected — the platform has no
  manual review process; refusing is the only safe option.
- Only reject IsPep (not WasFormerlyElected): rejected — platform policy is
  conservative; formerly elected persons carry residual exposure risk.
- Separate /pessoas call for political_involvement: rejected — same endpoint,
  same call, zero extra cost by adding the dataset.
