# ADR 0011 — Biometric base chosen by face presence, not submitted position

- **Status**: accepted
- **Date**: 2026-06-14
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain

## Context

Biometrics 1:1 needs a base face image (the document holder's photo). We had
assumed "the front is whatever the client submitted as front". But the BDC
image-quality endpoint reports `containsFace` per image, and BDC documentoscopy
even has a code (92) for "sides sent inverted" — clients DO send sides swapped.

## Decision

Determine the document FRONT by face presence: the document image with
`containsFace == true` is the front and becomes `BASE_FACE_IMG` for biometrics.
Do not rely on the submitted position.

Consistency checks across the two document images:
- both containsFace == false → DA-0013 (no front provided).
- both containsFace == true  → DA-0014 (no back provided).

## Consequences

- Resilient to inverted sides: the flow picks the correct biometric base even
  when the client swaps front/back.
- The image-quality stage now produces an output the biometrics stage consumes
  (which image is the base) — stages feed each other.
- Two new consistency error codes (DA-0013/DA-0014) for the impossible pairs.

## Alternatives considered

- Trust submitted position: rejected — clients invert sides in practice; would
  send the wrong base to biometrics and cause false non-matches.
- Rely on BDC code 92 only: rejected — code 92 reports inversion after the fact;
  choosing by containsFace prevents the problem earlier and locally to our logic.
