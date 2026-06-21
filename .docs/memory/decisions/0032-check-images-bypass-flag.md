# ADR 0032 — check_images flag: bypass stages 1–2 of the PF pipeline

- **Status**: accepted
- **Date**: 2026-06-21
- **Deciders**: human (payco), @pm
- **Layer**: 2-api, 1-domain

## Context

The `/verify/pf` pipeline runs five sequential stages gated by cost (ADR 0010).
Stages 1 (local pre-flight) and 2 (BDC image quality) exist to validate that
the submitted images are usable before spending money on documentoscopy and
biometrics. However, callers may have already validated their images upstream
(e.g. via the standalone `/verify/pf/image/*` endpoints introduced after ADR
0031), or may deliberately accept the risk of sending un-gated images. Forcing
them through the BDC image quality calls wastes paid API quota in those cases.

## Decision

Add an optional boolean field `check_images` (default `true`) to the
`/verify/pf` multipart payload. When the caller sends `check_images=false`:

1. **Stage 1 (local pre-flight validation) is skipped.** Source resolution
   (S3 download / file bytes read) and base64 encoding still occur — these are
   IO preparation required by all downstream stages, not validation.
   Format checks (decode header, size checks) are NOT performed.

2. **Stage 2 (BDC image quality) is skipped.** No calls to
   `/qualidadedeimagem/documento` or `/qualidadedeimagem/face`. The audit IDs
   `face_image_id` and `document_image_id` remain empty strings.

3. **Front/back resolution via containsFace (ADR 0011) is bypassed.** The
   position is trusted as submitted: `front_file`/`front_url` IS the front,
   `back_file`/`back_url` IS the back. The caller is responsible for correct
   ordering.

4. **Images are still required in the payload.** Stages 3–5 (documentoscopy,
   biometrics, KYC) still need the images. Omitting them with
   `check_images=false` is not a valid use case and will result in downstream
   errors.

5. **`imageQuality.status` = SKIPPED in the response** (intentional bypass,
   not a pipeline short-circuit).

6. **Overall derivation carve-out**: a SKIPPED `imageQuality` caused by
   `check_images=false` does NOT block `overall` = OK. The implementation must
   distinguish intentional bypass SKIPs from short-circuit SKIPs (prior stage
   failed). Only the latter contributes to `overall` = FAILED.

## Consequences

- Backward compatible: omitting `check_images` or sending `true` preserves the
  current behavior exactly.
- Callers that bypass image quality accept responsibility for bad-image errors
  that would normally be caught cheaply (e.g. a blurry selfie that passes
  bypass but fails biometrics at higher cost).
- The implementation must track a `bypassedByRequest bool` flag on the
  pipeline context to separate intentional SKIPs from short-circuit SKIPs in
  the overall derivation.
- ADR 0011 (containsFace front/back resolution) is bypassed; the service does
  not guarantee front/back correctness when `check_images=false`.
