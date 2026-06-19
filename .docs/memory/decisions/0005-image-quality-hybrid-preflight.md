# ADR 0005 — Image quality uses a local pre-flight before paid calls

- **Status**: accepted
- **Date**: 2026-06-13
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain, 4-infrastructure

## Context

Documentoscopy and 1:1 biometrics are paid external calls that consume images.
Sending a blurry, dark, or corrupt image wastes a paid call and returns a
useless result. Cost control is a hard project constraint.

BigDataCorp offers an image-quality API (a paid call). Go can also do basic
local checks (resolution, brightness, file integrity, face presence) cheaply.

## Decision

Use a TWO-LAYER approach (refined by ADR 0010's ordering):
1. A cheap LOCAL pre-flight in Go runs FIRST and rejects obviously bad images
   (corrupt, unreadable, gross size problems) for free.
2. Images that pass then go to the PAID BDC image-quality endpoints
   (/qualidadedeimagem/documento and /face), which do the finer analysis
   (poorImage, containsFace, size flags) before the costlier documentoscopy/
   biometrics stages.

The local layer exists to avoid paying for quality analysis on images a trivial
free check would reject. The BDC layer does the analysis Go cannot do well.

## Consequences

- Fewer wasted paid calls — direct cost saving, aligned with the efficiency
  directive at the business level.
- Go's computer-vision ecosystem is limited vs Python, so the local check is
  BASIC (resolution, brightness, integrity), not sophisticated forensics.
  Deep validation remains with the paid documentoscopy call.
- A new internal concern: where the pre-flight thresholds live (config). To be
  detailed in 4-infrastructure when implementing.

## Alternatives considered

- Local only: rejected — too shallow for forensic document validation.
- Paid API only: rejected — pays for quality checks on images that a trivial
  local check would have rejected for free.
