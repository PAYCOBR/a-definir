# ADR 0026 — PJ result model: risk signals by precedence, not numeric score

- **Status**: accepted
- **Date**: 2026-06-17
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain (PJ flow)

## Context

The PJ flow does NOT approve or refuse — it emits risk signals. The stakeholder
wants a signal system (LOW/MEDIUM/HIGH/CRITICAL) that returns all signals found,
not a single approval/rejection verdict.

Two model options were considered:
1. Numeric score: each signal has a weight; they accumulate into a total.
2. Signal precedence: each signal has a qualitative level; the highest level
   present defines the overall risk level.

## Decision

Use SIGNAL PRECEDENCE (not numeric score).

Four levels, in order of severity:
- **CRITICAL** — immediate escalation / EDD. Blocks further acceptance.
- **HIGH**     — requires additional verification/scrutiny.
- **MEDIUM**   — attention alert; warrants review.
- **LOW**      — informational; noted but not blocking.

Result shape:
- `risk_level` — the highest signal level present (precedence rule).
- `signals[]`  — the COMPLETE list of all signals triggered, each with its
  level, code, and description. Always returned regardless of level.

The client uses `risk_level` for a quick decision and `signals[]` for the
full picture. The data-api does not decide — it informs.

## Why precedence over score

- Score accumulation can mask critical cases: many MEDIUM signals can
  mathematically outweigh one CRITICAL signal, which is wrong for compliance.
- Score calibration requires historical volume data that does not exist yet.
  Precedence works correctly from day one with qualitative rules.
- The model is honest about uncertainty: we define WHAT each level means, not
  HOW MUCH each signal weighs (which is arbitrary without data).
- Future evolution: if weights are added later (e.g. "two MEDIUM = one HIGH"),
  the signal structure already supports it without refactoring the output shape.

## Signal catalog (current version — signals with available data)

| Signal | Level | Source | Field |
|---|---|---|---|
| Company inactive (TaxIdStatus != ATIVA) | CRITICAL | basic_data | TaxIdStatus |
| Company PEP | CRITICAL | kyc | IsCurrentlyPEP |
| Company sanction (MatchRate >= 95) | CRITICAL | kyc | SanctionsHistory |
| Active owner PEP | CRITICAL | owners_kyc | per-owner IsCurrentlyPEP |
| Active owner sanctioned (>= 95) | CRITICAL | owners_kyc | per-owner SanctionsHistory |
| Company age <= 1 month | HIGH | basic_data | FoundedDate / Age |
| Economic group member PEP or sanctioned (>= 95) | HIGH | economic_group_kyc | per-member KycData (ADR 0027) |
| CNAE matches risk list (any activity) | HIGH | basic_data | Activities[] all entries (ADR 0028) |
| Company age > 1 month and < 6 months | MEDIUM | basic_data | FoundedDate / Age |
| New QSA member joined in last 90 days | MEDIUM | relationships | CurrentRelationships[].RelationshipStartDate (ADR 0029) |

For CRITICAL signals triggered by a specific owner, the signal description
MUST identify which owner (CPF/name) triggered it — transparency requirement
(ADR 0025).

## Deferred signals (technical debt — not implemented this version)

These signals were identified as relevant by market practice but require
datasets or definitions not yet available:
- MTE "Lista Suja" (slave labor list) → CRITICAL when dataset available.
- Criminal proceedings / arrest warrants against owners → CRITICAL.
- UBO / tax haven ownership structures → HIGH (needs economic_group dataset).
- CNAE high-risk sectors → HIGH/MEDIUM (needs CNAE risk list definition).
- Virtual/shared address → HIGH (needs address concentration dataset).
- Recent QSA changes (last 90 days) → MEDIUM (needs relationships dataset).
- Capital social incompatibility with CNAE → MEDIUM (needs CNAE list).
See `.docs/memory/decisions/` for any future ADRs as these are implemented.

## Consequences

- The PJ output contract differs fundamentally from the PF output (which uses
  per-stage StageStatus). They are different result shapes for different
  purposes — see ADR 0003.
- The `record` and `audit` fields remain in the response envelope (ADR 0016).
- The `risk_level` field replaces any verdict/approval field in the PJ response.
