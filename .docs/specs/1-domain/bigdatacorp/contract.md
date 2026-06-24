# External API Contract — BigDataCorp

This document describes the EXTERNAL API as it exists. It is FACT, not design:
we document what BigDataCorp provides, we do not invent it. Source of truth:
https://docs.bigdatacorp.com.br (AI index at /llms.txt, with OpenAPI endpoints).

## Authentication

RESTful API, JSON request/response. Authentication via headers:
- `AccessToken` — the account access token.
- `TokenId` — the token identifier.

Both are SERVICE secrets. They live in `internal/config/` loaded from env vars,
NEVER in code or committed files. (See .docs/specs/4-infrastructure/stack.md.)

## Endpoints used by data-api

- People (CPF):   `POST https://plataforma.bigdatacorp.com.br/pessoas`
- Companies (CNPJ): `POST https://plataforma.bigdatacorp.com.br/empresas`

We use only these two. The platform offers ~50 datasets; we document only the
ones relevant to the KYC/compliance score.

## Request body

Two central fields:
- `Datasets` — comma-separated list of the datasets to retrieve.
- `q` — query parameter using BigDataCorp's own syntax: `doc{CPF}` or `doc{CNPJ}`.

Example (person, by document):
```json
{
  "q": "doc{00000000000}",
  "Datasets": "basic_data, kyc"
}
```

The response contains the datasets from the requested list that were FOUND
(those enabled for the account and available on that API), plus the total query
price. A requested dataset may be absent from the response — the domain must
treat "dataset present but empty" and "dataset absent" distinctly (see
1-domain/rules.md).

## Datasets relevant to the PF verification

### Person (CPF) — endpoint /pessoas
- `basic_data`  — registration data; includes the CPF status at the Receita
  (e.g., regular, suspended, cancelled). Signals identity validity.
- `kyc`         — KYC & Compliance dataset. Covers PEP status and sanctions
  list matches (EU, FBI, UK, INTERPOL, OFAC, SEAPE-DF, Canada, DDTC, UNSC, CEAF).

### Company (CNPJ) — endpoint /empresas
- `basic_data`  — company registration data; includes the CNPJ status at the
  Receita and core registration fields.
- `kyc`         — KYC & Compliance dataset for the legal entity and, where
  available, its key related parties.

## CRITICAL business rule — query by document vs. by name

Querying by DOCUMENT (CPF/CNPJ) yields a more complete and reliable result than
querying by NAME:
- By document: PEP search IS included; national sanction lists can be
  cross-checked by CPF (strong association).
- By name only: PEP search is NOT included, and only international lists are
  checked, matched by name + weak association keys (higher false-positive and
  false-negative risk).

data-api ALWAYS queries by document. The score's confidence depends on it. This
constraint is a domain fact and must be honored by the analysis rules.

## Sanction match confidence — the MatchRate field

The KYC dataset returns sanction matches with a `MatchRate` field (match
confidence). International lists match by name + weak keys, producing
homonym false positives. The domain treats a match as eliminatory only when
`MatchRate >= 95` (see 1-domain/rules.md and ADR 0004). This is a FACT about
the data (the field exists); the threshold is a business DECISION.

## Identity-verification endpoints (BigID apps)

These consume IMAGES, not just a document number. Different base host
(`app.bigdatacorp.com.br`), priced per query by monthly volume.

- Documentoscopy: `POST https://app.bigdatacorp.com.br/bigid/documentoscopia/checar`
  AI/computer-vision validation of an identity document image. Auto-detects
  document type and side, extracts fields, runs forensic validations. Produces
  the document holder's photo used by biometrics.
  - `Parameters` accepts `DOC_IMG=<base64-or-URL>` and supports MORE THAN ONE
    image (document front and back), as base64 or URL.
- Biometrics 1:1: `POST https://app.bigdatacorp.com.br/bigid/biometrias/facematch`
  Compares a selfie against the document-front photo (same BigID app family). Confirms the person presenting the data is the document
  holder. `Parameters` is a list:
  - `BASE_FACE_IMG=<base64>` — the base photo: the document image with
    `containsFace == true`, determined by the image-quality stage (ADR 0011),
    NOT by submitted position. Resilient to inverted sides.
  - `MATCH_IMG=<base64>` — the photo to verify (the client's selfie).
- Image quality: BigDataCorp offers a paid image-quality plugin, but data-api
  uses a LOCAL pre-flight first and only calls paid identity APIs for images
  that pass (see ADR 0005). The paid quality API is NOT used by default.

### Image inputs: base64 or URL
The identity endpoints accept images as base64 OR as a URL. data-api accepts,
from its own client, either an uploaded FILE or an internal S3 URL (never a
public internet URL — see ADR 0006). The service resolves the source (download
S3 if needed), runs the local pre-flight, encodes to base64, and only then
calls BigDataCorp.

### Hard dependency
Biometrics 1:1 needs the document photo, which documentoscopy extracts.
Therefore documentoscopy MUST run before biometrics — these two are sequential,
not parallelizable (see 1-domain/rules.md).

## Response shapes and transaction ids (audit trail)

data-api keeps NO database (ADR 0007); these ids ARE the audit trail and are
returned to the client.

- Biometrics 1:1 → `TicketId`, `ResultCode` (success 80), `ResultMessage`.
- Documentoscopy → `TicketId`, `ResultCode` (success 70), `ResultMessage`.
  - `OfficialInfo` and `DocInfo` are returned as objects with known/fixed keys (e.g., `OFFICIALNAME`, `OFFICIALAGE`), although fields may be absent. They must be mapped as concrete objects/structs, not dynamic maps.
  - `ForensicValidations` returns dynamic keys where the key is the validation code (e.g., `"-924"`, `"-925"`) and the value is the description. This MUST be parsed as a dynamic dictionary (`map[string]any`).
- Image quality (document & face) →
  The payload is nested inside a `Result` array, not flat at the root:
  `{"Result": [{"ImageQuality": {"ticketId": "...", "resultCode": 61, "poorImage": false, ...}}]}`
  The go client MUST unmarshal this nested structure rather than a flat struct. Success codes: 61 (document) and 62 (face).
- KYC → DIFFERENT shape:
  - `QueryId` (the query id), `ElapsedMilliseconds`, `QueryDate`.
  - `Status.kyc[]` = `{ Code, Message }` PER dataset (nested, not root-level).
  - `Evidences.kyc[]` = `{ Id }` per dataset (the evidence id).

### Two parsing traps (facts about the API)
1. **Casing differs by endpoint**: biometrics/documentoscopy use PascalCase
   (`TicketId`, `ResultCode`); KYC and image-quality use camelCase (`ticketId`,
   `resultCode`). The client layer must handle both — do not assume one casing.
2. **KYC id key differs**: KYC uses `QueryId`, not `TicketId`, and nests status
   and evidence per dataset.
3. **FaceMatch Response Wrap**: The FaceMatch endpoint (`/biometrias/facematch`) occasionally returns an **array** of objects `[{ ... }]` (typically for errors like identical images) instead of a single object as documented in their OpenAPI schema. The Go client must attempt to unmarshal both formats.

### Decision rule for codes
Logic decides by numeric code vs. the expected success code (in config), never
by the message text (ADR 0008). For KYC, `Status.kyc[].Code == 0` is adopted as
"processed without internal error" (processing health), not "person is clean" —
confirm exact semantics with BigDataCorp; adopted as the working rule meanwhile.

## What this contract does NOT define

- The score formula, weights, or bands — those are BUSINESS DECISIONS, defined
  in 1-domain/rules.md and recorded as ADRs. This file only describes the raw
  data that enters the system.
- The PF flow uses verification-by-stages, not a score (ADR 0003). The graded
  numeric score is a PJ-flow concern (future branch).

## political_involvement dataset (PEP check)

Added to the KYC step as part of the same `/pessoas` call (same `QueryId`,
same `Status` envelope — ADR 0021). Dataset key: `political_involvement`.

Response shape (same nested-Status pattern as `kyc`):
```json
{
  "Result": [{ "PoliticalInvolvement": {
      "IsPep": false,
      "WasFormerlyElected": false,
      "ElectionsCount": 0,
      "IsCurrentlyInOffice": false,
      "PoliticalInvolvementScore": 0
  }}],
  "QueryId": "...",
  "Status": { "political_involvement": [{ "Code": 0, "Message": "OK" }] },
  "Evidences": {}
}
```

Decision fields (both eliminatory — ADR 0021):
- `IsPep` — currently a politically exposed person.
- `WasFormerlyElected` — previously elected, even if no longer active PEP.
Either `true` → REFUSE [DA-0017].

Status interpretation: `Status.political_involvement[].Code == 0` = processed
without internal error (same rule as KYC — ADR 0008/0009).
`Evidences` is empty for this dataset — no evidence id to capture.
The `QueryId` is shared with the whole `/pessoas` call (same `kyc_id` in the
audit trail covers both datasets).

## Integration Errors (HTTP 4xx/5xx and 200)

When BigDataCorp returns an HTTP 4xx or 5xx, or sometimes inconsistently on an HTTP 200 OK, the JSON body may contain a specific negative error code that indicates an integration failure (e.g. token expired, request limit reached).

Common BDC Error Codes (negative integers):
- `-111` / `-401` / `-1000` / `-1200`: Access denied / Authentication failure
- `-120`: Error loading domain/group configurations
- `-320`: This TicketId has reached the request limit
- `-321` / `-1701`: Invalid API name or empty body

The client layer must ALWAYS parse the response body, even on HTTP 200, to look for these negative codes. The payload can come in a nested structure (like `/pessoas` or `/empresas`):
```json
{
  "QueryId": "...",
  "Status": {
    "login": [{"Code": -111, "Message": "INVALID ACCESS TOKEN..."}]
  }
}
```
Or it may come as a flat JSON depending on the endpoint. The client will attempt to extract `Code` and `Message` and enrich the `UpstreamError`.
