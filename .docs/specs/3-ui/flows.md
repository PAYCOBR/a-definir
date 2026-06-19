# UI Flows — data-api (PF flow)

data-api is a backend service. There is no user interface. This document
describes the SYNCHRONOUS request→response flow from the caller's perspective.

## PF Verification — POST /verify/pf

The caller sends one request and receives the full result in the same HTTP
connection. No polling. No callbacks. No webhooks. The contract is synchronous
by definition (ADR 0003).

### What the caller sends
A single `multipart/form-data` POST with:
- `document` — the CPF (punctuated or digits-only).
- `front_file` or `front_url` — the document front image.
- `back_file` or `back_url` — the document back image.
- `selfie_file` or `selfie_url` — the selfie.

### What happens inside (invisible to the caller)
The service runs the PF pipeline in order (ADR 0010):
1. Local pre-flight — validates and encodes images (free).
2. BDC image quality — validates image fitness, resolves front/back (cheap).
3. Documentoscopy — validates document, extracts OfficialInfo if available.
   └─ If OfficialInfo absent: RG fallback via /pessoas (ADR 0020).
4. Biometrics 1:1 — selfie vs. document-face (medium cost).
5. KYC compliance — PEP + sanctions via /pessoas (last, identity-gated).

Each stage is a gate. If a stage fails, costlier stages are SKIPPED.
The caller sees the outcome but not the internal stages.

### What the caller receives
A single JSON response with the standard envelope (ADR 0016), always:

```
HTTP 200 → Approved or Rejected (verdict in message + analysis_result)
HTTP 401 → Missing/invalid Bearer token (omniauth toggle ON)
HTTP 422 → Validation error (bad CPF, bad image field, public URL)
HTTP 5xx → Systemic error
```

Every response carries the same envelope shape — even errors:
```json
{
  "status": "success | error",
  "message": "[DA-xxxx] ...",
  "data": {
    "record": { ... },
    "audit": { "biometry_id": "", "kyc_id": "", ... }
  }
}
```

`status` = "error" only for systemic failure (DA-0003). Approved and Rejected
are both `status` = "success" — the verdict lives in `message` (DA-0001 or
DA-0002). This is intentional: `status` describes whether the service worked,
not whether the subject passed (ADR 0016).

### The synchronous guarantee
The caller's HTTP connection stays open the entire time the pipeline runs.
The response is only sent when the pipeline is complete (or short-circuited
by a failure). The caller does not need to poll or listen for callbacks.

### Future flows
- `POST /verify/pj` — Company (CNPJ) verification. Pipeline and result shape
  differ from PF (graded score, no document/biometric stage). Not yet designed.
