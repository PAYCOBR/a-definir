# ADR 0028 — PJ CNAE risk list: HIGH signal; all activities checked; repo interface

- **Status**: accepted
- **Date**: 2026-06-18
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain + 4-infrastructure (PJ flow)

## Context

The `basic_data` dataset returns `Activities[]` with all CNAEs registered for
the company (primary and secondary). CNAEs classified as high-risk by COAF
(Lei 9.613/1998), Banco Central (Circular 3.978/20), and CVM indicate sectors
historically prone to money laundering, cash-intensive operations, or low
traceability.

Two implementation decisions are tied together here:

1. **Scope**: check ALL activities, not just IsMain. Fraudsters register a
   benign primary CNAE and hide the risk CNAE in secondary activities.

2. **Storage**: the risk list is dynamic (regulatory updates, new sectors).
   It should be managed via a repository interface backed by a database,
   isolating the volatile list from the rule logic.

## Decision

**Signal level**: any CNAE match → HIGH signal [DA-0028].
Rationale: CNAE alone does not prove illicit activity — it signals elevated
sector risk. A legitimate software company should not be CRITICAL just because
it also has a fintech CNAE registered.

**Scope**: evaluate ALL `Activities[]` entries regardless of `IsMain`. Any
match in any activity (primary or secondary) triggers the signal.

**Format normalization**: BDC returns 7 raw digits (e.g. `"6492100"`).
Reference lists use formatted codes (e.g. `"6492-1/00"`). Always normalize
by stripping `-` and `/` before comparison.

**Storage via repository interface** ("isolate the volatile behind a stable
boundary" — same principle as ADR 0019/TokenStore):
- Define a `CNAERepository` interface in the domain layer.
- Infrastructure layer provides a database-backed implementation.
- Rule logic depends only on the interface — the list source is swappable
  without touching business rules.
- This avoids embedding a hardcoded list in the binary while keeping the
  domain clean.

## Initial risk CNAE list
See `1-domain/bigdatacorp/pj/contract.md` § "CNAE risk classification" for
the full normalized list (COAF/BACEN/CVM — initial version).

## Consequences

- HIGH signal, not CRITICAL — consistent with sector-risk approach.
- Secondary CNAEs are always checked — catches common fraud pattern.
- Repository interface in domain; DB implementation in infrastructure.
- Future: granular levels per CNAE group (e.g. factoring → CRITICAL,
  restaurants → MEDIUM) can be added without changing the interface contract.
- DA-0028 reserved in message-codes.md for this signal.

## Alternatives considered

- Hardcoded list in binary: rejected — regulatory lists change; deploy cycles
  would be required for list updates.
- CRITICAL for all risk CNAEs: rejected — too broad; legitimate businesses
  operate in these sectors under proper compliance programs.
- Only primary CNAE: rejected — well-documented fraud pattern uses secondary
  CNAEs to hide risk.
