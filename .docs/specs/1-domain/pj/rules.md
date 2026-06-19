# Domain Rules — data-api (PJ flow)

Business logic for the Company (Pessoa Jurídica / CNPJ) verification pipeline.
This document is DECISION — it describes what the service chooses to do with
the data BigDataCorp provides.

## Core principle

The PJ flow emits risk SIGNALS — it does NOT approve or refuse (ADR 0026).
The pipeline always runs to completion and returns ALL signals found.
No early exit on CRITICAL — the client receives the full picture.

## Input validation (local, free)

Before any paid call:
1. Normalize CNPJ: strip punctuation (`/`, `.`, `-`), validate 14-digit format
   and check digit locally (same pattern as CPF — ADR 0015 extended to CNPJ).
2. If CNPJ is invalid → HTTP 422, no BDC calls made.

---

## Pipeline

### Stage 1 — Basic data + relationships (single call, cheap)

**Single BDC call**: `Datasets: "basic_data,relationships"` → `/empresas`

Run first. These two datasets are cheap, share the same endpoint, and provide
the foundation for all subsequent stages.

**From `basic_data` — extract for output record:**
- `BasicData.OfficialName` → `legal_name`
- `BasicData.TradeName` → `company_name`
- `BasicData.TaxIdStatus` → `taxIdStatus`
- `BasicData.FoundedDate` → `foundedDate`
- `BasicData.Age` → `age` (years)
- `BasicData.LegalNature` → `legalNature`

**From `basic_data` — evaluate signals:**

| Rule | Signal | Code |
|---|---|---|
| `BasicData == nil` OR `TaxIdStatus == ""` | ERROR (502) | DA-0035 |
| `TaxIdStatus != "ATIVA"` | CRITICAL | DA-0018 |
| `FoundedDate` within last 30 days (`Age < 1 month`) | HIGH | DA-0023 |
| `FoundedDate` 31–180 days ago (`1 month < Age < 6 months`) | MEDIUM | DA-0024 |
| Any `Activities[].Code` (normalized, all IsMain values) matches CNAE risk list | DYNAMIC | DA-0028 |

CNAE normalization: strip `-` and `/` from reference list before comparison.
Check ALL activities — primary (`IsMain: true`) AND secondary (`IsMain: false`).
CNAE risk list sourced from `CNAERepository` interface (ADR 0028 — DB-backed).

**From `relationships` — evaluate signals:**

| Rule | Signal | Code |
|---|---|---|
| Any `CurrentRelationships[]` entry where `RelationshipType == "QSA"` AND `RelationshipStartDate` within last 90 days | MEDIUM | DA-0033 |

Use `CurrentRelationships[]` directly — already filtered to active members.
Description MUST include member name and start date.

---

### Stage 2 — Company KYC (kyc)

**BDC call**: `Datasets: "kyc"` → `/empresas`

**Evaluate signals:**

| Rule | Signal | Code |
|---|---|---|
| `KycData.IsCurrentlyPEP == true` | CRITICAL | DA-0019 |
| Any `KycData.SanctionsHistory[]` entry with `MatchRate >= 95` | CRITICAL | DA-0020 |

Do NOT rely on `IsCurrentlySanctioned` — evaluate `SanctionsHistory[]`
directly with MatchRate >= 95 filter (ADR 0024).
`Status.kyc[].Code != 0` → processing error (ADR 0008/0009).

---

### Stage 3 — Owners KYC (owners_kyc)

**BDC call**: `Datasets: "owners_kyc"` → `/empresas`

**Scope**: `ActiveOwners[]` list only. Skip CPFs/CNPJs in `InactiveOwners[]`.

**Evaluate signals per active owner** (from `PeopleOwnersKycData` keyed by CPF):

| Rule | Signal | Code |
|---|---|---|
| Active owner `IsCurrentlyPEP == true` | CRITICAL | DA-0021 |
| Active owner `SanctionsHistory[].MatchRate >= 95` | CRITICAL | DA-0022 |

Do NOT rely on `IsCurrentlySanctioned` (ADR 0024).
Description MUST identify which owner triggered the signal (CPF/name) —
transparency requirement (ADR 0025).
`Status.owners_kyc[].Code != 0` → processing error.

---

### Stage 4 — Economic group KYC (economic_group_kyc)

**BDC call**: `Datasets: "economic_group_kyc"` → `/empresas`

**Evaluate signals** across ALL members in BOTH:
- `EconomicGroupCompaniesKycData[]` (CNPJs)
- `EconomicGroupPeopleKycData[]` (CPFs)

| Rule | Signal | Code |
|---|---|---|
| Any member `IsCurrentlyPEP == true` OR `SanctionsHistory[].MatchRate >= 95` | HIGH | DA-0027 |

Note: HIGH (not CRITICAL) because the economic group is a broader network that
may include entities the subject company does not control (ADR 0027).
Do NOT rely on `IsCurrentlySanctioned` (ADR 0024).
Description MUST identify which member triggered the signal (DocNumber/DocType).
`Status.economic_group_kyc[].Code != 0` → processing error.

---

## Signal aggregation

After all four stages complete, aggregate all collected signals:

```
result.risk_level = max(all signal levels)   // CRITICAL > HIGH > MEDIUM > LOW
result.signals    = [all signals collected]  // complete list, always returned
```

`risk_level` precedence: CRITICAL > HIGH > MEDIUM > LOW (ADR 0026).
If no signals fired → `risk_level = LOW`, `signals = []`.

---

## Output record

Fields extracted from Stage 1 (`basic_data`):
```
legal_name     ← BasicData.OfficialName
company_name   ← BasicData.TradeName
tax_id_status  ← BasicData.TaxIdStatus
founded_date   ← BasicData.FoundedDate
age            ← BasicData.Age (years, integer)
legal_nature   ← BasicData.LegalNature.Code + Activity
```

---

## Audit trail

Each BDC call returns a `QueryId`. Captured per stage:
```
basic_data_id          ← QueryId from Stage 1
kyc_id                 ← QueryId from Stage 2
owners_kyc_id          ← QueryId from Stage 3
economic_group_kyc_id  ← QueryId from Stage 4
```
`relationships` shares the QueryId with `basic_data` (same Stage 1 call).

---

## Concurrency note (implementation guidance for @engineer)

Stages 2, 3, and 4 have no data dependency on each other — they each only
need the CNPJ, which is known from the start. The spec defines logical order
(cost-increasing), but Go's `errgroup` can run stages 2–4 concurrently and
join before aggregation, reducing total latency without changing the result.
Stage 1 must complete first (its output populates the record and contributes
signals). This is an implementation choice — the spec does not mandate
serialization for stages 2–4.
