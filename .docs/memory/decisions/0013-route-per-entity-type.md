# ADR 0013 — One route per entity type (/verify/pf, /verify/pj)

- **Status**: accepted
- **Date**: 2026-06-14
- **Deciders**: human (payco), @pm
- **Layer**: 2-api

## Context

PF and PJ flows have different natures (ADR 0003): PF is verification-by-stages
with images (documentoscopy, biometrics); PJ is a graded score without automatic
document/biometric verification. A single endpoint would carry many
"PF-only"/"PJ-only" fields.

## Decision

Expose one route per entity type: `POST /verify/pf` (now) and `POST /verify/pj`
(future). Each has a clean, honest contract for what it actually accepts.

## Consequences

- Clean per-flow contracts; no conditional "this field only for X".
- PJ can be designed and shipped independently without disturbing PF.
- Slightly more surface (two routes) — acceptable and clearer.

## Alternatives considered
- Single /verify with a type param: rejected — muddies the contract with
  type-conditional fields.
