# ADR 0025 — PJ owners_kyc: active owners only; PEP/sanctions eliminatory

- **Status**: accepted
- **Date**: 2026-06-17
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain (PJ flow)

## Context

The `owners_kyc` dataset returns KYC data for all current and former
partners/shareholders. It distinguishes `ActiveOwners` from `InactiveOwners`.
Each owner carries the same PEP/sanctions structure as the company-level `kyc`
dataset. The aggregate fields (TotalCurrentlyPEP, PEPPercentage, etc.) provide
summary statistics but do not replace per-owner evaluation.

## Decision

**Scope**: only `ActiveOwners` are evaluated. Owners in `InactiveOwners`
(former partners) do NOT affect the analysis. A company's past associations
with sanctioned/PEP individuals who no longer hold stakes are not actionable.

**Eliminatory rules** (same policy as company-level `kyc` — ADR 0024):
- Any active owner with `IsCurrentlyPEP == true` → REFUSE immediately.
- Any active owner with `SanctionsHistory[].MatchRate >= 95` → REFUSE
  immediately. Always evaluate `SanctionsHistory` directly; do not rely on
  `IsCurrentlySanctioned` (same BDC filtering caveat as ADR 0024).

**Transparency requirement**: when refusal is triggered by owner PEP or
sanctions, the `analysis_result` in the response MUST identify WHICH owners
triggered it (name/CPF). This is necessary for the client to understand and
act on the result (e.g., request ownership change, investigate).

**Aggregate fields** (TotalCurrentlyPEP, PEPPercentage, OwnerMaxSanctions,
temporal counters): informational only, not scored this version. Owners are
evaluated one by one.

## Consequences

- Consistent eliminatory policy: company PEP/sanctions + owner PEP/sanctions
  are all immediate refusals. No scoring for compliance violations.
- The `analysis_result` carries owner identification details — this requires
  the client layer to join owner CPF/name from the payload.
- Former partners cannot be used to retroactively penalize a company.
- Future: if graduated scoring is added, the aggregate fields
  (PEPPercentage, OwnerMaxSanctions) are natural score inputs.

## Alternatives considered

- Include inactive owners: rejected — former partners no longer control the
  company; their historical associations would create unjust penalization.
- Use aggregate fields for scoring instead of per-owner evaluation: rejected —
  aggregates can mask individual eliminatory cases; per-owner evaluation is
  safer and more transparent.
