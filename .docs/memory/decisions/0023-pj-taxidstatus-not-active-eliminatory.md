# ADR 0023 — PJ: TaxIdStatus != ATIVA is eliminatory

- **Status**: accepted
- **Date**: 2026-06-17
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain (PJ flow)

## Context

BigDataCorp's `basic_data` dataset returns `TaxIdStatus` reflecting the
company's registration status at Receita Federal. Possible values include
"ATIVA", "INAPTA", "SUSPENSA", "BAIXADA", and others. An inactive, unfit,
or suspended company cannot be a valid counterparty.

## Decision

Any `TaxIdStatus` other than "ATIVA" → REFUSE immediately. This is an
eliminatory check, the first business gate after the basic data is fetched.
No score calculation runs for a non-active company.

## Consequences

- Simple and conservative: any deviation from "ATIVA" is a hard stop.
- No score computation wasted on companies that fail the most basic check.
- The exact set of non-ATIVA values is not enumerated — the rule is
  "anything other than ATIVA", which is future-proof against new statuses.

## Alternatives considered

- Treat "SUSPENSA" as score penalty rather than refusal: rejected — a suspended
  company has an active regulatory issue; not appropriate to score it.
- Enumerate specific bad statuses: rejected — "anything other than ATIVA" is
  simpler and safer.
