# Business Rules — data-api (PF flow)

How raw signals become per-stage results and an overall outcome. These are
BUSINESS DECISIONS (the "why" is recorded as ADRs), not facts about the API.

## Pipeline order and short-circuits

The PF flow runs in stages ordered by INCREASING cost. Each stage is a gate:
only what survives proceeds to the next, more expensive one (ADR 0010). If a
stage fails, the later, costlier stages are SKIPPED.

Order: local pre-flight (free) → BDC image quality (cheap) → documentoscopy
(medium) → biometrics 1:1 (medium) → KYC compliance (the data query, last).

**`check_images` bypass (ADR 0032)**: when the caller sends `check_images=false`,
stages 1 and 2 below are INTENTIONALLY skipped. The pipeline enters directly at
stage 3 (documentoscopy). Source resolution (S3 download / file bytes) and
base64 encoding still occur — they are not "validation"; they are IO preparation
required by all downstream stages. What is skipped is: format validation (decode
header, size check), and the BDC `/qualidadedeimagem/*` calls.
Front/back position is trusted as submitted; containsFace resolution (ADR 0011)
is bypassed. Image quality audit IDs (`face_image_id`, `document_image_id`)
remain empty strings. See the overall derivation rule for how intentional SKIPs
are handled.

1. **Local pre-flight (Go, free)** — runs first, for every image.
   - **Resolve the source**: if `kind = FILE`, use the bytes. If `kind = S3_URL`,
     validate the URL points to the internal bucket, then download (size limit +
     timeout — see 4-infrastructure). Reject anything not from the internal
     bucket (ADR 0006).
   - **Validate it is really an image** (decode header; reject corrupt).
   - **Cheap local checks**: integrity, obvious size problems.
     - Allowed formats: jpg, jpeg, png, webp, gif
     - Max dimensions: 1024x1365 or 1365x1024
     - Max resolution: 1.5MP
     - Max file size: 1.5MB
   - **Encode to base64** for the BDC calls (their image params take base64).
   If a required image fails here → INPUT_ERROR; the paid stages are SKIPPED.

2. **BDC image quality (paid, cheap)** — front, back, and selfie.
   Endpoints: `/qualidadedeimagem/documento` (success code 61) for the two
   document images, `/qualidadedeimagem/face` (success code 62) for the selfie.
   Per-image flags drive INPUT_ERROR outcomes (precedence: containsFace wins —
   see below). On any image's failure, SKIP documentoscopy/biometrics.

   **Front/back resolution via containsFace** (ADR 0011): the document side that
   has `containsFace == true` IS the front and becomes the biometric base
   (`BASE_FACE_IMG`). This makes the flow resilient to the client sending the
   sides inverted — we choose the base by face presence, not by submitted
   position. Consistency checks across the two document images:
   - both `containsFace == false` → [DA-0013] no front document image provided.
   - both `containsFace == true`  → [DA-0014] no back document image provided.

   Per-image flag mapping (precedence within an image: containsFace==false wins,
   then size, then quality):
   - Face image: overSized → DA-0004; downSized → DA-0005; poorImage → DA-0006
     (return validation_Feedback messages, no code); containsFace==false →
     DA-0007; resultCode != 62 → DA-0008.
   - Document image: overSized → DA-0009; downSized → DA-0010; poorImage →
     DA-0011 (return validation_Feedback messages, no code); containsFace per
     the front/back rule above; resultCode != 61 → DA-0012.

3. **Documentoscopy (paid, medium)** — front + back as base64, body
   `ForensicValidations: true`. Populates `OfficialInfo` and
   `ForensicValidations`. See the field rules below.

   **Conditional branch — OfficialInfo absent (ADR 0020)**:
   If documentoscopy returns NO `OfficialInfo` (certain document types),
   the identity match checks cannot run. Apply the RG fallback instead:
   - Call `/pessoas` with datasets `basic_data,kyc` in ONE request (the kyc
     result is cached and reused when the pipeline reaches step 5 — no
     duplication of the paid call).
   - Compare the LAST 3 DIGITS of `DocInfo.IDENTIFICATIONNUMBER` (documentoscopy)
     with `BasicData.ExtendedDocumentInformation.RG.DocumentLast4Digits`
     (/pessoas).
     IMPORTANT: despite the field name "Last**4**Digits", empirical testing shows
     only the last 3 digits are reliable (the 4th varies). Always compare the
     last 3 digits only — `suffix(cleanRG, 3) == last3(DocumentLast4Digits)`.
     - Match → document belongs to the CPF; proceed to biometrics.
     - No match → REFUSE [DA-0016]: CPF does not match the collected RG.
     - Either field absent → REFUSE [DA-0016]: cannot validate.
   - Note: the extracted record fields (name, birth_date, etc.) remain EMPTY
     when OfficialInfo is absent — the fallback only validates identity, it does
     not populate the record.

4. **Biometrics 1:1 (paid, medium)** — `BASE_FACE_IMG` = the document image
   that contains the face (step 2); `MATCH_IMG` = the selfie. Match requires
   BOTH: a success ResultCode (80/81) AND `EstimatedInfo.Similarity >= 90.00`
   (see bigdatacorp/facematch-result-codes.md). If identity (documentoscopy or
   biometrics) FAILED → SKIP KYC (do not spend the compliance query — ADR 0010).

5. **KYC compliance (paid, last)** — political exposure ONLY in the PF flow.
   Single `/pessoas` call with dataset `political_involvement` (ADR 0022:
   sanctions are NOT checked in PF — they belong to the PJ flow).
   Runs only for subjects who passed identity (ADR 0010).

   **Political exposure (dataset `political_involvement` — ADR 0021)**:
   - `IsPep == true` OR `WasFormerlyElected == true` → REFUSE [DA-0017].
   - `Status.political_involvement[].Code != 0` → ERROR (ADR 0008/0009).
   - `Evidences` is empty — no evidence id to capture.

   **Reuse note**: if the CPF-absent fallback (step 3) already called
   `/pessoas`, the result is REUSED here — no second paid call.

### Standalone image validation (endpoints /verify/pf/image/*)
These endpoints evaluate a single image using ONLY Stage 1 (Local pre-flight) and Stage 2 (BDC image quality). They do not run documentoscopy or KYC.

The response payload differs from the standard envelope. Its `data` object contains:
- `result`: "approved" or "rejected"
- `contains_face`: boolean (from BDC `containsFace`)
- `analysis_result`: list of string feedbacks

**Fallback logic for empty validation_Feedback**:
If BDC returns boolean flags indicating a bad image but `validation_Feedback` is empty, the service must inject the following fallback strings into `analysis_result` for each flag that is `true` (or `false` for imageDistanceOk):
- `imageIsBig == true` → `[DA-0036] Image size is too big`
- `overSizedImage == true` → `[DA-0037] Image dimensions are too big`
- `downSizedImage == true` → `[DA-0038] Image dimensions are too short`
- `poorImage == true` → `[DA-0039] Image quality is too low`
- `imageDistanceOk == false` → `[DA-0040] (Deprecated) Inadequated subject distance`

These string fallbacks must be defined as constants in the Go implementation.

### Note on liveness (ADR 0022)
The BigDataCorp liveness service is only available via SDK/WebView — there is
no direct REST endpoint. In the data-api synchronous flow, **biometrics 1:1
(FaceMatch with Similarity >= 90.00) functionally substitutes liveness**: it
proves the selfie belongs to the same person as the document. Presentation
attacks (photo-of-photo, mask) are out of scope for this service version.

### Documentoscopy: OfficialInfo field validations
From the `OfficialInfo` object, two purposes:

**Eliminatory match checks** (when the field is PRESENT, it must equal "1";
a different value is eliminatory → REFUSE):
- `BIRTHDATEMATCH` must == "1"
- `NAMEMATCHPERCENTAGE` must == "1"
- `MOTHERNAMEMATCHPERCENTAGE` must == "1"
(If a field is absent, skip its check — do not invent a failure.)

**Data to extract** (carried to the output record — see 2-api):
- `OFFICIALAGE` → age (int)
- `OFFICIALBIRTHDATE` → birth_date (yyyy-mm-dd)
- `OFFICIALNAME` → name (capitalized)
- `OFFICIALMOTHERNAME` → mothers_name

### Documentoscopy: ForensicValidations aggregation machine
The `ForensicValidations` object returns one or more codes (see
bigdatacorp/verifyid-result-codes.md for the full table and buckets). Even when
the OfficialInfo checks pass, the ForensicValidations codes are evaluated and
aggregated with this PRECEDENCE (ADR 0009):

1. Any VALIDATION_ERROR present (e.g. -733 invalid DocType) → result =
   VALIDATION_ERROR. Caller's fault (bad input); return 4xx so the client can
   fix and retry. Checked first — no point judging a request that was invalid.
2. Any SYSTEM_ERROR present → result = ERROR (technical failure wins over the
   verdict buckets).
3. Else any REFUSE present → result = REFUSED.
4. Else all OK → APPROVED.

`OK+message` codes (-908, -910) pass but their message MUST be surfaced in the
response. The undocumented `-917` (IGNORE) does not affect the result and is
LOGGED for future analysis. All ForensicValidations messages are returned to
the client regardless of outcome.

## Overall status derivation

`overall` = OK only if ALL of: imageQuality OK **or intentionally bypassed**,
compliance OK, identity OK (both documentValid and biometricMatch true).

**Bypass carve-out (ADR 0032)**: a SKIPPED `imageQuality` caused by
`check_images=false` does NOT block `overall` = OK. The distinction is:
- SKIPPED because a prior stage failed → pipeline short-circuit → contributes
  FAILED to overall.
- SKIPPED because the caller opted out via `check_images=false` → intentional
  bypass → excluded from the overall derivation (treated as if the stage
  were absent, not as a failure).
The implementation must track bypass state separately from short-circuit SKIPs.

Otherwise `overall` = FAILED, and the per-stage statuses tell the client which
stage(s) caused it. ERROR in any stage (external failure) propagates as
overall = ERROR if no stage already produced a hard FAILED — "we don't know"
must not be reported as "approved".

## Result codes — the logic decides by code, never by message

Every BigDataCorp endpoint returns a numeric result code and a human message.
The decision logic depends ONLY on the numeric code; the message is carried
through for logging and for the client, but NEVER drives a decision (ADR 0008).
Rationale: codes are a stable contract; messages are free text that the
provider can reword in any update, silently breaking string comparisons.

Each endpoint has its own success code, kept in config (not hardcoded), so the
rule is simply: "is this the expected success code? OK. Anything else? not OK,
and surface the message." We do NOT enumerate every possible code.

### KYC has a different response shape
Unlike the image endpoints (a single root-level code), KYC returns:
- `QueryId` (not `TicketId`) — the query identifier -> `kyc_id`.
- `Status.kyc[]` with `Code` / `Message` PER DATASET (nested).
- `Evidences.kyc[]` with `Id` — the per-dataset evidence id -> `kyc_evidence_id`.

Adopted rule: `Status.kyc[].Code == 0` means the dataset was PROCESSED without
internal error (processing health), NOT that the person is clean. The actual
PEP/sanction signals come from the dataset CONTENT, not from this code. So:
- `Status.Code != 0` for the KYC dataset -> stage = ERROR ("we couldn't
  process"), never silently treated as approved.
- `Status.Code == 0` -> processing OK; then evaluate PEP/sanctions from the data.
(Confirm the exact semantics of Status.Code with BigDataCorp — adopted as the
working rule meanwhile.)

### Capitalization differs by endpoint (parsing trap)
Biometrics and documentoscopy return `TicketId`/`ResultCode`/`ResultMessage`
(PascalCase); KYC and image-quality return `ticketId`/`resultCode`/
`resultMessage` (camelCase). Same provider, different casing per endpoint. The
client layer must not assume one casing — see contract.md.

## Cost-control principle (ties to the efficiency directive)

Paid external calls run only when prior cheaper stages justify them:
- Bad images → no paid identity calls.
- Eliminated by compliance → identity calls may be skipped.
This mirrors the token-efficiency philosophy at the business level: do the
cheap check first, pay only when warranted.

## What this flow does NOT do

- No numeric score, no risk bands. PF is verification-by-stages (ADR 0003).
  The graded numeric score belongs to the PJ flow (future).
- No query by name — always by document (contract.md).

## Open question (to resolve when implementing)

- Concurrency: compliance (document-based) and image quality (local) are
  independent and could run in parallel; identity stages are sequential
  (documentoscopy → biometrics). Whether to parallelize the independent parts
  is the @engineer's call, made WITH the human per the concurrency learning
  (0001) — not decided here.
