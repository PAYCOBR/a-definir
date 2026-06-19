# Domain Entities — data-api (PJ flow)

Vocabulary of the system for the Company (Pessoa Jurídica / CNPJ) flow.
The PJ flow emits risk SIGNALS — it does NOT approve or refuse (ADR 0026).

## Input

### PJVerificationRequest
What the client submits to start a PJ verification.
- `document` (CNPJ) — the company's tax ID. Always queried by document.
  Normalized to 14 digits internally; validated locally before any paid call
  (same pattern as CPF — ADR 0015 extended to CNPJ).

No images. The PJ flow is data-only (no documentoscopy, no biometrics).

## Signal model

### RiskLevel (enum — ADR 0026)
The four levels in order of severity:
- `CRITICAL` — immediate escalation required. Highest precedence.
- `HIGH`     — requires additional verification.
- `MEDIUM`   — attention alert; warrants review.
- `LOW`      — informational.

### Signal
An individual risk finding.
- `level` (RiskLevel) — severity of this signal.
- `code` (string) — a DA-xxxx code identifying the signal type.
- `description` (string) — human-readable description. For CRITICAL signals
  triggered by a specific owner, MUST include owner identification (CPF/name).

### PJAnalysisResult
The full PJ verification output.
- `riskLevel` (RiskLevel) — the highest level among all triggered signals
  (precedence rule: CRITICAL > HIGH > MEDIUM > LOW).
- `signals` ([]Signal) — the complete list of ALL signals triggered, each
  with its level, code, and description. Always returned — even if only one
  signal fired. Empty only if no signals were triggered (clean result).

## Output record

### PJRecord
Company data extracted from the analysis.
- `legalName` ← BasicData.OfficialName
- `companyName` ← BasicData.TradeName
- `taxIdStatus` ← BasicData.TaxIdStatus
- `foundedDate` ← BasicData.FoundedDate
- `age` ← BasicData.Age (in years; integer)
- `legalNature` ← BasicData.LegalNature.Code + Activity
- `activeOwners` ([]string) — CPF/CNPJ list from owners_kyc.ActiveOwners

## Aggregate output

### PJVerificationResult
What the service returns to the client.
- `analysis` (PJAnalysisResult) — risk level + all signals.
- `record` (PJRecord) — extracted company data.
- `audit` (AuditTrail) — BigDataCorp transaction ids (ADR 0007). Same
  structure as PF; empty string for stages not run.

## What is NOT here

- Approval or refusal verdict — the PJ flow emits signals, not verdicts
  (ADR 0026). The client decides what to do with the signals.
- Numeric score — see ADR 0026 for why precedence was chosen over scoring.
- Image-based verification — no documentoscopy, no biometrics in PJ.
- Deferred signals (CNAE risk, Lista Suja, UBO, etc.) — not yet implemented;
  see ADR 0026 for the full deferred signal catalog.
