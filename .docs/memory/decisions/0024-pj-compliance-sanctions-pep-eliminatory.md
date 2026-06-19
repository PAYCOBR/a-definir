# ADR 0024 — PJ: sanctions and PEP are eliminatory (same policy as PF)

- **Status**: accepted
- **Date**: 2026-06-17
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain (PJ flow)

## Context

The PJ `kyc` dataset returns `SanctionsHistory[]` with per-entry `MatchRate`
and `IsCurrentlyPEP`. Unlike the PF flow (which uses `political_involvement`
for PEP), the PJ KYC dataset carries both sanctions and PEP for the legal
entity directly.

A nuance in the payload: `IsCurrentlySanctioned` (a BDC-computed summary flag)
may be `false` even when `SanctionsHistory` has entries — because BDC applies
its own internal filtering. We cannot rely on this flag alone; we must evaluate
`SanctionsHistory` directly using our MatchRate >= 95 threshold (ADR 0004).

## Decision

Both sanctions and PEP are ELIMINATORY in the PJ flow — same policy as PF:
- Any `SanctionsHistory` entry with `MatchRate >= 95` → REFUSE [DA-0002].
  Always evaluate the history array directly; do not rely on `IsCurrentlySanctioned`.
- `IsCurrentlyPEP == true` → REFUSE [DA-0002].

Electoral donor data (`IsCurrentlyElectoralDonor`, `IsHistoricalElectoralDonor`,
counters) is NOT used in the score this version — captured but ignored.

## Consequences

- Consistent eliminatory policy across PF and PJ for sanctions and PEP.
- The `IsCurrentlySanctioned` field is treated as informational only; the
  service always evaluates `SanctionsHistory[]` with the MatchRate >= 95 filter.
- Future: temporal sanction counters (Last30/90/365DaysSanctions) could feed
  into a graduated score if the policy evolves — boundary is already available.

## Alternatives considered

- Trust IsCurrentlySanctioned directly: rejected — BDC's internal threshold
  may differ from our 95; we must apply our own filter on the history array.
- Treat sanctions as score penalty rather than eliminatory: rejected — platform
  policy is conservative (same as PF).
