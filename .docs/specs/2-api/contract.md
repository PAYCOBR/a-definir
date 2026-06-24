# API Contract — data-api (the service's own interface)

How clients call data-api. This consolidates decisions already made in 1-domain
and 4-infrastructure into the external contract. One route per entity type
(ADR 0013): PF now, PJ as a future branch.

## Endpoints
- `POST /verify/pf` — Individual (CPF) verification. Implemented.
- `POST /verify/pj` — Company (CNPJ) verification. Future branch (not yet).
- Plus operational endpoints: health/readiness (see below) and the Swagger UI.

## Input — multipart/form-data (ADR 0014)
Chosen over JSON+base64 so the client uploads files natively (a web app should
not bear the cost/responsibility of base64 encoding), and to avoid the ~33% base64 bloat
on a synchronous, image-heavy path. Internally the service resolves every image
to bytes then base64 for BigDataCorp (ADR 0006) — so the input format is purely
about client ergonomics and transport efficiency.

`POST /verify/pf` fields:
- `document` (text, REQUIRED) — the CPF. Accepted punctuated (123.456.789-00) or
  digits-only; normalized to 11 digits internally. Validated locally
  (11 digits + check digits) BEFORE any paid call; invalid → 422/4xx
  VALIDATION_ERROR (ADR 0015). Cheap local gate, same cost-control spirit as the
  pipeline.
- For each of front / back / selfie, exactly ONE of:
  - `<name>_file` (file part) — the image bytes (e.g. `front_file`), OR
  - `<name>_url` (text part) — an internal S3 URL (e.g. `front_url`).
  Public internet URLs are rejected (ADR 0006). Sending both or neither for a
  given image → VALIDATION_ERROR.

Front/back are NOT distinguished by which field is "front" — the side that
contains a face is resolved as the front (ADR 0011). The field names are just
the two document images; the selfie is separate.

## Output — standard envelope (always returned)
EVERY response uses this envelope, even on HTTP error: always return the full
root structure, filling only the fields that have information (ADR 0016).

```json
{
  "status": "success | error",
  "message": "[DA-xxxx] ...",
  "data": {
    "analysis": "DA-xxxx",
    "analysis_result": [{ "code": "DA-xxxx", "description": "..." }],
    "record": {
      "name": "", "birth_date": "", "gender": "", "mothers_name": "",
      "age": 0,
      "company_name": "", "legal_name": "",
      "sponsorships": { "name": "", "tax_id": "CPF|CNPJ", "tax_id_number": "" }
    },
    "audit": {
      "biometry_id": "",
      "kyc_id": "",
      "kyc_evidence_id": "",
      "documentscopy_id": "",
      "face_image_id": "",
      "document_image_id": ""
    }
  }
}
```

Field rules:
- `status` — "error" ONLY for a systemic error (DA-0003). Approved/Rejected/
  validation outcomes are "success" at the envelope level; the verdict is in the
  message and analysis_result. (See "status vs verdict" below.)
- `message` — a DA-xxxx coded message (1-domain/message-codes.md).
- `analysis` — always present; the DA code string that summarizes the pipeline
  outcome (e.g. `"DA-0001"` Approved, `"DA-0002"` Rejected, `"DA-0017"`
  Political exposure, `"DA-0045"` Local validation failed). Present even when
  BDC was not called (curto-circuito before stage 3). Follows the same DA code
  space as `message` (ADR 0033).
- `analysis_result[]` — at the `data` level (NOT inside `record`). Per-signal
  entries: a DA code + description. Entries WITHOUT a code (e.g.
  validation_Feedback messages from poorImage) carry only the description (omit
  the code field) — see message-codes.md. `omitempty`: absent when no signals.
- `record` — unified PF+PJ contract: PF fills PF fields (name, birth_date,
  gender, mothers_name, age from documentoscopy OfficialInfo); PJ fields
  (company_name, legal_name, sponsorships) come empty in the PF flow.
  `record` does NOT contain `analysis_result` — those signals live at the
  `data` level (ADR 0033).

### status vs verdict (important)
`status` is about whether the SERVICE worked, not whether the subject passed:
- `success` — the service completed its job (the subject may be Approved
  [DA-0001] OR Rejected [DA-0002]; both are successful executions).
- `error` — a systemic failure (DA-0003): the service could not complete.
This mirrors the domain's ERROR-vs-FAILED distinction (entities.md).

## HTTP status codes
- 200 — service completed (Approved or Rejected; see envelope message/verdict).
- 422 / 400 — VALIDATION_ERROR: bad input (invalid CPF, missing/duplicate image
  field, public URL). Client fixes and retries.
- 401 — missing/invalid Bearer token when the omniauth validation toggle is ON
  (ADR 0019). The pipeline does not run.
- 5xx — systemic error (DA-0003).
On EVERY one of these, the standard envelope is still returned (ADR 0016),
populated with whatever information exists.

## Audit trail in the response
The BigDataCorp transaction ids (ADR 0007) are returned under `data.audit`
alongside the record: biometry_id, kyc_id, kyc_evidence_id, documentscopy_id,
face_image_id, document_image_id. Empty string for stages that were SKIPPED.

## Documentation
Handlers carry Swagger annotations; the OpenAPI spec is generated/updated via
the Makefile `swagger` target (4-infrastructure/tooling.md).

---

# PJ flow — POST /verify/pj

## Input

`Content-Type: application/json`

```json
{ "document": "CNPJ (punctuated or 14 digits)" }
```

CNPJ accepted punctuated (`XX.XXX.XXX/XXXX-XX`) or digits-only (`14 digits`).
Validated locally before any paid BDC call (ADR 0015 extended to CNPJ).

## Output — PJ response envelope

Same outer envelope as PF (ADR 0016 — always returned). The `data` shape
differs: PJ uses `analysis` (signals) instead of PF's `analysis_result`
(stage verdicts), and `record` carries company fields.

```json
{
  "status": "success | error",
  "message": "[DA-0000] Analyzed | [DA-0003] Internal error",
  "data": {
    "analysis": {
      "risk_level": "CRITICAL | HIGH | MEDIUM | LOW",
      "signals": [
        {
          "level": "CRITICAL | HIGH | MEDIUM | LOW",
          "code": "DA-xxxx",
          "description": "Human-readable description of the signal",
          "subject": {
            "tax_id": "CPF or CNPJ that triggered the signal",
            "name": "Name of the person or company"
          }
        }
      ]
    },
    "record": {
      "legal_name": "",
      "company_name": "",
      "tax_id_status": "",
      "founded_date": "",
      "age": 0,
      "legal_nature": { "code": "", "description": "" },
      "active_members": [
        {
          "tax_id": "CPF or CNPJ",
          "name": "",
          "role": "DIRETOR | PRESIDENTE | SOCIO | ...",
          "relationship_type": "QSA | REPRESENTANTELEGAL",
          "since": "ISO date"
        }
      ]
    },
    "audit": {
      "basic_data_id": "",
      "kyc_id": "",
      "owners_kyc_id": "",
      "economic_group_kyc_id": ""
    }
  }
}
```

### Field rules

**`analysis.risk_level`** — highest signal level present (CRITICAL > HIGH >
MEDIUM > LOW — ADR 0026). `LOW` if no signals fired.

**`analysis.signals[]`** — complete list of all signals triggered. Empty array
if no signals. Each entry always has `level`, `code`, `description`.
The `subject` field is present ONLY for signals that identify a responsible
party (DA-0021, DA-0022, DA-0027, DA-0033) — omitted for company-level signals.

**`record.active_members[]`** — union of:
- Active owners from `owners_kyc.ActiveOwners` (CPFs/CNPJs currently active)
- Active QSA members from `relationships.CurrentRelationships` where
  `RelationshipType == "QSA"` or `"REPRESENTANTELEGAL"`
Deduplicated by tax_id if the same person appears in both sources.

**`audit`** — BDC QueryIds per dataset call (ADR 0007). `relationships` shares
`basic_data_id` (same Stage 1 call). Empty string for stages not reached.

### Envelope `status`:
  - `status: "success"`: Only when all validations pass and the subject is Approved (DA-0000 or DA-0001).
  - `status: "error"`: When any rejection occurs (e.g. business validation fails, KYC fails) OR when a systemic failure occurs (DA-0003).

## HTTP status codes (same as PF)
- 200 — service completed; risk level in `data.analysis.risk_level`
- 422 — invalid CNPJ or malformed body
- 401 — missing/invalid Bearer token (omniauth toggle ON — ADR 0019)
- 5xx — systemic error (DA-0003)
