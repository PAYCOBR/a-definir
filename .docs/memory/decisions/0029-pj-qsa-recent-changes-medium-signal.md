# ADR 0029 — PJ relationships: QSA changes < 90 days → MEDIUM signal

- **Status**: accepted
- **Date**: 2026-06-18
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain (PJ flow)
- **Promotes**: DA-0033 from RESERVED to active

## Context

The `relationships` dataset returns current and historical QSA (Quadro
Societário e Administrativo) entries sourced from Receita Federal. Each entry
has `RelationshipStartDate` and `RelationshipEndDate`. Active members have
EndDate of `9999-12-31`; they are pre-filtered in `CurrentRelationships[]`.

Sudden changes to the ownership/management structure (new directors or
partners entering recently) is a recognized AML signal — it may indicate
a "laranja" (straw man) substitution or an attempt to distance the controlling
person from a sanctioned/PEP individual.

## Decision

For each entry in `CurrentRelationships[]` where `RelationshipType == "QSA"`:
- If `RelationshipStartDate` is within the last 90 days from the request date
  → MEDIUM signal [DA-0033]: "Recent QSA change — new member joined < 90 days ago"
- The signal description MUST include the member name and start date.

Use `CurrentRelationships[]` directly — it already excludes ended
relationships. No need to parse `Relationships[]` and filter by EndDate.

`REPRESENTANTELEGAL` type is NOT evaluated for this signal this version.

## Consequences

- MEDIUM signal — not blocking by itself, but contributes to overall
  risk_level when combined with other signals.
- Multiple new QSA members each generate an independent signal — all returned
  in `signals[]` (ADR 0026: complete list always returned).
- Future: QSA *turnover* (multiple changes in short period) could become a
  HIGH signal; `HistoricalRelationships` provides the data for this.
- 90-day window is a business policy decision — adjust here if thresholds
  change (single place, easy to update).

## Alternatives considered

- 30-day window: too narrow, would miss slow-moving replacements.
- HIGH instead of MEDIUM: rejected — a new director alone doesn't prove
  illicit intent; MEDIUM is appropriate for a pattern signal.
- Include REPRESENTANTELEGAL: deferred — scope limited to QSA this version.
