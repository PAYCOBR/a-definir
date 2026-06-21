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
- `front_file` or `front_url` — the document front image (always required).
- `back_file` or `back_url` — the document back image (always required).
- `selfie_file` or `selfie_url` — the selfie (always required).
- `check_images` (boolean, default `true`) — set to `false` to skip local
  pre-flight validation and BDC image quality checks (stages 1–2). Images
  must still be provided; the flag controls whether they are quality-gated.

### What happens inside (invisible to the caller)
The service runs the PF pipeline in order (ADR 0010):
1. Local pre-flight — validates and encodes images (free).
   ↳ SKIPPED when `check_images=false`; source-resolution + base64 still occur.
2. BDC image quality — validates image fitness, resolves front/back (cheap).
   ↳ SKIPPED when `check_images=false`; front/back positions taken as submitted.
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
- Webhooks / assíncrono — Se integrações futuras ultrapassarem o limite de timeout síncrono.

## PJ Verification — POST /verify/pj

Assim como no fluxo PF, o chamador envia a requisição e aguarda a resposta síncrona. 
Diferentemente do PF, a análise PJ baseia-se exclusivamente em dados (sem imagens) e emite SINAIS de risco em vez de decisões binárias (Approved/Rejected) (ADR 0026).

### What the caller sends
A single `application/json` POST with:
- `document` — o CNPJ (com ou sem pontuação).

### What happens inside (invisible to the caller)
The service runs the PJ pipeline:
1. Local pre-flight — validação e normalização do CNPJ para 14 dígitos (ADR 0015).
2. Chamadas paralelas à BigDataCorp usando Go `errgroup` (se implementado assim) para os datasets:
   - `basic_data,relationships`
   - `kyc`
   - `owners_kyc`
   - `economic_group_kyc`
3. Signal Aggregation — consolida todos os sinais de risco (`CRITICAL`, `HIGH`, `MEDIUM`, `LOW`) originados das regras de negócio aplicadas sobre os dados retornados.

### What the caller receives
O mesmo Envelope padrão (ADR 0016), mas com o `data` refletindo a estrutura PJ:

```
HTTP 200 → Analysis complete (verdict in message DA-0000, risk level in data.analysis)
HTTP 401 → Missing/invalid Bearer token
HTTP 422 → Validation error (bad CNPJ)
HTTP 5xx → Systemic error
```

```json
{
  "status": "success | error",
  "message": "[DA-0000] Analyzed",
  "data": {
    "analysis": { "risk_level": "HIGH", "signals": [...] },
    "record": { "legal_name": "...", "active_members": [...] },
    "audit": { "basic_data_id": "", "kyc_id": "", ... }
  }
}
```
