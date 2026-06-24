# Domain Entities — data-api (PF flow)

Vocabulary of the system for the Individual (Pessoa Física / CPF) flow. The
Company (PJ / CNPJ) flow is a future branch and is NOT modeled here.

These entities are the language the code speaks. They are pure domain types:
no HTTP, no JSON tags, no BigDataCorp specifics. The mapping from raw API
responses to these entities happens in the client/usecase layers, not here.

## Input

### ImageSource
An image can arrive two ways. The domain treats both uniformly after
resolution (see rules.md → source resolution).
- `kind` — `FILE` (uploaded bytes) or `S3_URL` (reference to an internal S3
  bucket). Public internet URLs are NOT accepted (see ADR 0006).
- `bytes` — present when kind = FILE.
- `s3Url` — present when kind = S3_URL; must point to the internal bucket.

### DocumentImages
The identity document is a PAIR — both sides are required.
- `front` (ImageSource) — the document front. Carries the holder's photo and is
  reused as the biometric base (see rules.md). REQUIRED.
- `back` (ImageSource) — the document back. REQUIRED.

### VerificationRequest
What the client submits to start a PF verification.
- `document` (CPF) — the individual's tax ID. ALWAYS queried by document
  (never by name) — see contract.md for why this matters.
- `documentImages` (DocumentImages) — front + back, each a FILE or an S3 URL.
- `selfie` (ImageSource) — photo of the person's face, for 1:1 biometrics.
- `checkImages` (bool, default `true`) — when `false`, stages 1–2 (local
  pre-flight validation and BDC image quality) are skipped. Images are still
  required: they are source-resolved and base64-encoded for downstream stages
  (documentoscopy, biometrics), but without quality gating. Front/back
  position is taken as submitted — containsFace resolution (ADR 0011) is
  bypassed. See ADR 0032 and rules.md → `check_images bypass`.

## Per-stage results

The PF result is expressed PER STAGE — not as a single number. Each stage
reports its own status, because which stage failed is actionable information
for the client (a failed biometric means "resend a better selfie", not
"start over").

### StageStatus (enum)
- `OK`        — the stage passed.
- `FAILED`    — the stage ran and did not pass (a verdict: the subject is bad).
- `REFUSED`   — alias used by identity for FAILED-by-verdict (document/biometric
  refused). Treated as a non-OK verdict in the overall derivation.
- `SKIPPED`   — the stage did not run (a prior eliminatory stage failed, or
  pre-flight rejected the image).
- `ERROR`     — the stage could not complete due to a SYSTEM failure (external
  API error/timeout). Distinct from FAILED: ERROR is "we don't know", FAILED is
  "we know it's bad".
- `VALIDATION_ERROR` — the caller sent invalid input (e.g. unknown DocType).
  Caller's fault; surfaced as 4xx. Distinct from ERROR (our/their system) and
  from FAILED (a verdict about the subject).

### ComplianceResult
The compliance stage (political exposure only in the PF flow — ADR 0022).
- `politicallyExposed` (bool) — IsPep == true OR WasFormerlyElected == true
  (ADR 0021). Eliminatory.
- `status` (StageStatus) — FAILED if politicallyExposed; OK otherwise.
Note: sanctions (`kyc` dataset) are NOT checked in the PF flow. Sanctions
belong to the PJ flow only (ADR 0022).

### IdentityResult
The identity-verification stage.
- `documentValid` (bool) — documentoscopy approved (OfficialInfo checks passed
  AND ForensicValidations aggregated to APPROVED).
- `biometricMatch` (bool) — the selfie matches the document photo (1:1).
- `documentStatus` (StageStatus) — per documentoscopy outcome (forensic
  aggregation maps REFUSED→FAILED, SYSTEM_ERROR→ERROR, APPROVED→OK).
- `biometricStatus` (StageStatus) — per biometrics outcome.
- `extracted` (ExtractedRecord) — official data read from OfficialInfo.
- `document_extracted` (ExtractedDocument) — document data read from DocInfo.
- `forensicMessages` ([]string) — all ForensicValidations messages, surfaced to
  the client regardless of outcome (including OK+message notes).

### ExtractedRecord
Official data extracted from documentoscopy's OfficialInfo (carried to output).
- `name` (capitalized) ← DocInfo.NAME
- `birth_date` (dd/mm/yyyy) ← DocInfo.BIRTHDATE
- `age` (int) ← OFFICIALAGE (when OfficialInfo is present)
- `mothers_name` ← DocInfo.MOTHERNAME
- `cpf` ← DocInfo.CPF (when present)
- `rg` ← DocInfo.IDENTIFICATIONNUMBER (when present)
Note: the full client-facing output record (PF+PJ unified, with fields like
gender, company_name, sponsorships) is a 2-api concern. PF fills PF fields; PJ
fields come empty in the PF flow (unified contract — to model in 2-api).

### ExtractedDocument
Document-specific data extracted from DocInfo (carried to output).
- `document_type` ← DocInfo.DOCTYPE
- `document_number` ← DocInfo.DOCTYPE.CNHNUMBER or DocInfo.DOCTYPE.IDENTIFICATIONNUMBER
- `expedition_date` ← DocInfo.EXPEDITIONDATE
- `uf` ← DocInfo.IDENTIFICATIONUF
- `emission_locale` ← DocInfo.DOCEMISSIONPLACE
- `emission_place` ← DocInfo.PLACEOFEMISSION (when present)
- `valid_date` ← DocInfo.VALIDDATE (when present)

### ImageQualityResult
The BDC image-quality stage (paid, cheap) — one per image. Two endpoints:
`/qualidadedeimagem/documento` (success code 61) for the two document images,
`/qualidadedeimagem/face` (success code 62) for the selfie. Relevant flags read
from the BDC `ImageQuality` object:
- `overSizedImage`, `downSizedImage` (bool) — size problems.
- `poorImage` (bool) — low resolution/sharpness; carries `validation_Feedback`
  messages (returned without a code — see message-codes.md).
- `containsFace` (bool) — used to resolve front/back (ADR 0011) and to validate
  the selfie has a face.
- `resultCode` — success is 61 (document) / 62 (face); any other → not passed.
- `status` (StageStatus) — OK only if every required image passes; otherwise
  INPUT_ERROR with the matching DA-xxxx code(s).
  **Intentional bypass** (ADR 0032): when `checkImages = false`, this entire
  stage is not called. `status` = SKIPPED and all audit IDs are empty.
  This SKIPPED does NOT cause `overall` = FAILED (see rules.md → overall
  derivation and the bypass carve-out).

Front/back are resolved by face presence (ADR 0011): the document image with
`containsFace == true` is the front and feeds the biometric base. Both-true or
both-false are inconsistencies (DA-0013 / DA-0014).

### BiometricResult
The 1:1 biometrics stage (FACEMATCH).
- `similarity` (float) — `EstimatedInfo.Similarity`, 0..100.
- `match` (bool) — true only if success ResultCode (80/81) AND similarity
  >= 90.00 (see bigdatacorp/facematch-result-codes.md).
- `status` (StageStatus) — OK / REFUSED / ERROR / INPUT_ERROR per the FACEMATCH
  bucket and the precedence in ADR 0009.
- `resultMessage` (string) — carried into analysis_result (not used to decide).

## Aggregate output

### AuditTrail
Since data-api has NO database (ADR 0007), the BigDataCorp transaction
identifiers ARE the audit trail. They are returned to the client, who can
reconstruct any query with BigDataCorp later. Field names as returned to the
client:
- `biometry_id`        — biometrics 1:1 TicketId.
- `kyc_id`             — KYC QueryId (the whole query).
- `kyc_evidence_id`    — KYC Evidences[].Id (the specific compliance evidence).
- `documentscopy_id`   — documentoscopy TicketId.
- `face_image_id`      — face image-quality TicketId.
- `document_image_id`  — document image-quality TicketId.
Any id is empty string when its stage did not run (SKIPPED).

### VerificationResult
What the service returns to the client. A composition of per-stage statuses
plus the audit trail.
- `imageQuality` (ImageQualityResult)
- `compliance` (ComplianceResult)
- `identity` (IdentityResult)
- `audit` (AuditTrail)
- `overall` (StageStatus) — derived. OK only if every stage is OK. The
  derivation rule lives in rules.md (it is a business decision, not a fact).

## What is NOT here

- The score number and risk bands — those belong to the PJ flow (future branch).
  The PF flow is verification-by-stages, not a graded score (see ADR 0003).
- The penalty weights — there are none in PF; compliance is eliminatory.
- BigDataCorp field names, JSON shapes, HTTP details — those are in
  bigdatacorp/contract.md and the client layer.
