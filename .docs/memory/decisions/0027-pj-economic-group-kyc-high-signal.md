# ADR 0027 — PJ economic_group_kyc: PEP/sanctions → HIGH signal (not CRITICAL)

- **Status**: accepted
- **Date**: 2026-06-18
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain (PJ flow)
- **Revises**: earlier assumption that group KYC would be CRITICAL

## Context

The `economic_group_kyc` dataset covers all members of the broader economic
group — related companies and individuals beyond direct owners. This is a
significantly wider net than `kyc` (company itself) or `owners_kyc` (direct
partners). A company in the group may not be controlled by the subject company;
it may be a sister entity, a holding, or a distant associate.

Applying the same CRITICAL/eliminatory rule as direct owners or the company
itself would be overly restrictive: a PEP in a tangentially related entity
could block legitimate businesses that have no meaningful link to that person.
The market standard is to use economic group data as a risk signal, not an
immediate block.

## Decision

PEP or sanction (MatchRate >= 95) in any member of the economic group
(`EconomicGroupCompaniesKycData` or `EconomicGroupPeopleKycData`) → signal
**HIGH**, not CRITICAL.

Evaluation rules (same pattern as owners_kyc):
- Evaluate each member individually via `IsCurrentlyPEP` and
  `SanctionsHistory[].MatchRate >= 95`.
- Do NOT rely on `IsCurrentlySanctioned` (ADR 0024 caveat applies).
- When the signal fires, the description MUST identify which member triggered
  it (DocNumber + DocType) — same transparency requirement as ADR 0025.

## Consequences

- HIGH signal does not block by itself — it contributes to the overall
  risk_level alongside other signals (ADR 0026 precedence model).
- A company with a PEP in the economic group but clean direct ownership/KYC
  will return risk_level: HIGH, not CRITICAL — appropriate for the distance.
- New DA codes needed for economic group signals (reserved in message-codes.md).

## Alternatives considered

- CRITICAL: rejected — too broad; penalizes indirect associations the company
  may not control. Inconsistent with market practice.
- Informational only: rejected — group-level PEP/sanctions is a real signal
  that warrants elevated scrutiny, even if not a hard block.
