# ADR 0004 — A sanction match counts only if MatchRate >= 95

- **Status**: accepted
- **Date**: 2026-06-13
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain

## Context

BigDataCorp's KYC dataset returns sanction-list matches. International lists
match on name + weak association keys, which produces false positives
(homonyms). Treating every match as a hit would wrongly eliminate clean
individuals who share a name with a sanctioned person.

The dataset exposes a `MatchRate` field expressing match confidence.

## Decision

A sanction match is eliminatory ONLY when `MatchRate >= 95`. Matches below 95
are treated as weak/likely-false and ignored for the eliminatory rule.

## Consequences

- Fewer false eliminations from homonyms.
- The threshold (95) is a tunable business parameter; if false negatives appear,
  revisit. Recorded here so the value is not a magic number in code.
- Querying by document (not name) already strengthens matching; this threshold
  is an additional guard for the international name-based lists.

## Alternatives considered

- Count every match regardless of MatchRate: rejected — too many false positives.
- Higher threshold (98+): deferred — start at 95, tune with real data.
