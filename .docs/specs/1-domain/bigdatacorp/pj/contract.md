# External API Contract — BigDataCorp (PJ flow)

Company (Pessoa Jurídica / CNPJ) verification. This document is FACT — it
describes what BigDataCorp provides. Business decisions (score rules, weights,
eliminatory thresholds) live in 1-domain/pj/rules.md and ADRs.

## Endpoint
- `POST https://plataforma.bigdatacorp.com.br/empresas`
- Same authentication headers as PF: `AccessToken` + `TokenId`.
- Same request envelope: `{ "Datasets": "...", "q": "doc{CNPJ}", "Limit": 1 }`.
- Same response envelope pattern: `QueryId`, `Status.<dataset>[].Code`
  (Code 0 = processed OK — ADR 0008/0009), `Evidences {}` empty.

---

## Dataset: basic_data

Core company registration data from Receita Federal.

### Fields used by the PJ flow

**Eliminatory:**
- `BasicData.TaxIdStatus` — company status at Receita Federal. Values include
  "ATIVA", "INAPTA", "SUSPENSA", "BAIXADA", etc. Only "ATIVA" is accepted;
  any other value → REFUSE immediately (ADR 0023).

**Extracted for the output record:**
- `BasicData.OfficialName` — official company name → `legal_name`
- `BasicData.TradeName` — trade name → `company_name`
- `BasicData.LegalNature.Code` + `.Activity` — legal nature (e.g. "2054 /
  SOCIEDADE ANONIMA FECHADA")
- `BasicData.FoundedDate` — incorporation date
- `BasicData.Age` — company age in years

**Score signals (current version):**
- *(none from basic_data in this version — CNAE and CapitalRS excluded)*

**Score signals — Age:**
Company age generates risk signals based on the incorporation date (`BasicData.FoundedDate`):
- `< 1` month old: **CRITICAL** risk signal.
- `< 6` months old: **HIGH** risk signal.
*(Note: Because `BasicData.Age` is provided in years, the system must calculate the exact age in months using `BasicData.FoundedDate` against the current date).*

**Informational (not used in scoring or rules, but available):**
- `BasicData.TaxRegimes.Simples` — whether Simples Nacional
- `BasicData.Activities[]` — CNAE codes (main + secondary). Not used in score
  this version.
- `BasicData.AdditionalOutputData.CapitalRS` — capital in BRL. Not used in
  score this version.
- `BasicData.IsHeadquarter` — whether this CNPJ is the headquarters.
- `BasicData.TaxIdStatusDate` — date of last status change.

### Response shape (confirmed payload)
```json
{
  "QueryId": "5db0780a-...",
  "Status": { "basic_data": [{ "Code": 0, "Message": "OK" }] },
  "Evidences": {},
  "Result": [{
    "BasicData": {
      "TaxIdStatus": "ATIVA",
      "OfficialName": "...",
      "TradeName": "...",
      "Age": 18,
      "FoundedDate": "2007-04-03T00:00:00Z",
      "LegalNature": { "Code": "2054", "Activity": "SOCIEDADE ANONIMA FECHADA" },
      "TaxRegimes": { "Simples": false },
      "Activities": [{ "IsMain": true, "Code": "6201501", "Activity": "..." }],
      "AdditionalOutputData": { "CapitalRS": "8385000.00" },
      "IsHeadquarter": true
    }
  }]
}
```

---

## Dataset: kyc

Company KYC & compliance data. Sanctions and PEP for the legal entity itself.

### Fields used by the PJ flow

**Eliminatory (ADR 0024):**
- `KycData.SanctionsHistory[].MatchRate` — a sanction entry counts ONLY when
  MatchRate >= 95 (ADR 0004). Any qualifying match → REFUSE immediately.
  Do NOT rely solely on `IsCurrentlySanctioned` — the BDC field reflects its
  own internal filtering, which may use a different threshold. Always evaluate
  `SanctionsHistory` directly with MatchRate >= 95.
- `KycData.IsCurrentlyPEP == true` → REFUSE immediately.

**Informational (captured, not used in scoring this version):**
- `KycData.WasPreviouslySanctioned` — historical sanctions flag.
- `KycData.Last30/90/180/365DaysSanctions` — sanction frequency counters.
- `KycData.Last1/3/5YearsPEPOccurence` — PEP frequency counters.
- `KycData.IsCurrentlyElectoralDonor` / `IsHistoricalElectoralDonor` — not
  used in score this version.

### Response shape (confirmed payload)
```json
{
  "QueryId": "f5be6f14-...",
  "Status": { "kyc": [{ "Code": 0, "Message": "OK" }] },
  "Evidences": {},
  "Result": [{
    "KycData": {
      "IsCurrentlyPEP": false,
      "IsCurrentlySanctioned": false,
      "WasPreviouslySanctioned": false,
      "SanctionsHistory": [{
        "Source": "ofac",
        "StandardizedSanctionType": "FINANCIAL CRIMES",
        "MatchRate": 4,
        "IsCurrentlyPresentOnSource": false,
        "WasRecentlyPresentOnSource": true
      }],
      "IsCurrentlyElectoralDonor": false,
      "IsHistoricalElectoralDonor": false
    }
  }]
}
```

---

## Dataset: owners_kyc

KYC data for the company's owners (partners/shareholders). Same endpoint,
same envelope pattern.

### Response structure — three levels

```
OwnersKycData (root)
├── PeopleOwnersKycData  — individual owners (CPF as key)
├── CompanyOwnersKycData — corporate owners (CNPJ as key, may be empty)
└── Aggregate fields:
    TotalCurrentlyPEP, TotalCurrentlySanctioned,
    PEPPercentage, OwnerMaxSanctions,
    ActiveOwners: [CPF list],
    InactiveOwners: [CPF list]
```

Each owner entry (person or company) has the same structure as the `kyc`
dataset: `IsCurrentlyPEP`, `SanctionsHistory[]`, `IsCurrentlySanctioned`,
`PEPHistory[]`, temporal counters.

### Fields used by the PJ flow

**Scope — ActiveOwners only (ADR 0025):**
Only the CPFs/CNPJs listed in `ActiveOwners` are evaluated. Owners in
`InactiveOwners` (former partners) do NOT affect the analysis.

**Eliminatory — evaluated per active owner (ADR 0025):**
- Any active owner with `IsCurrentlyPEP == true` → REFUSE immediately.
  The `analysis_result` MUST identify WHICH owners triggered the refusal
  (name/CPF), not just "refused" — this is a regulatory transparency
  requirement.
- Any active owner with `SanctionsHistory[].MatchRate >= 95` → REFUSE
  immediately. Same MatchRate threshold as the company-level check (ADR 0004).
  Do NOT rely on `IsCurrentlySanctioned` — evaluate `SanctionsHistory`
  directly (same reason as dataset `kyc` — ADR 0024).

**Aggregate fields — informational only (not used in score this version):**
`TotalCurrentlyPEP`, `PEPPercentage`, `OwnerMaxSanctions`, temporal counters.
Captured but not scored.

### Response shape (confirmed payload — key fields)
```json
{
  "QueryId": "17e5d26a-...",
  "Status": { "owners_kyc": [{ "Code": 0, "Message": "OK" }] },
  "Evidences": {},
  "Result": [{
    "OwnersKycData": {
      "PeopleOwnersKycData": {
        "CPF": {
          "IsCurrentlyPEP": true,
          "SanctionsHistory": [{ "MatchRate": 56, "Source": "ofac", ... }],
          "IsCurrentlySanctioned": false,
          "PEPHistory": [{ "Level": "2", "Motive": "BROTHER", ... }]
        }
      },
      "CompanyOwnersKycData": {},
      "ActiveOwners": ["05008806890", "10785161627"],
      "InactiveOwners": ["00456942653"],
      "TotalCurrentlyPEP": 3,
      "PEPPercentage": 1,
      "OwnerMaxSanctions": 26
    }
  }]
}
```

### Parsing note — duplicated owner data
The payload contains owner KYC data in BOTH `PeopleOwnersKycData` AND
`OwnersKycData` (a nested object with the same structure). The authoritative
source for individual evaluation is `PeopleOwnersKycData` keyed by CPF.
`ActiveOwners`/`InactiveOwners` lists are at the root of `OwnersKycData`.

---

## Dataset: economic_group_kyc

KYC data for all members of the company's economic group — broader than direct
owners; includes related companies and individuals across the group structure.

### Response structure — three arrays

```
EconomicGroupKycData (root)
├── EconomicGroupCompaniesKycData[] — CNPJ members of the group
├── EconomicGroupPeopleKycData[]    — CPF members of the group
└── EconomicGroupKycData[]          — consolidated view (same data, repeated)
    Aggregate fields: TotalCurrentlyPEP, TotalCurrentlySanctioned,
    PEPPercentage, EconomicGroupMaxSanctions, LastSanctionDate, etc.
```

Each member entry carries: `DocNumber`, `DocType` (CNPJ or CPF), and `KycData`
with the same structure as the `kyc` and `owners_kyc` datasets:
`IsCurrentlyPEP`, `SanctionsHistory[]`, `IsCurrentlySanctioned`, temporal
counters.

### Fields used by the PJ flow

**Eliminatory (ADR 0027):**
Evaluated across ALL members in BOTH `EconomicGroupCompaniesKycData` and
`EconomicGroupPeopleKycData`:
- Any member with `IsCurrentlyPEP == true` → CRITICAL signal [DA-0021/DA-0022
  equivalent at group level — new codes TBD in rules].
- Any member with `SanctionsHistory[].MatchRate >= 95` → CRITICAL signal.
  As always, evaluate `SanctionsHistory` directly — do NOT rely on
  `IsCurrentlySanctioned` (same BDC filtering caveat — ADR 0024).

**Aggregate fields — informational only:**
`TotalCurrentlyPEP`, `PEPPercentage`, `EconomicGroupMaxSanctions`, temporal
counters. Not scored independently — individual evaluation takes precedence.

**Authoritative arrays:** `EconomicGroupCompaniesKycData` and
`EconomicGroupPeopleKycData`. The `EconomicGroupKycData` array appears to be a
consolidated repeat — use the split arrays for per-member evaluation.

### Response shape (confirmed payload — key fields)
```json
{
  "QueryId": "3b02366a-...",
  "Status": { "economic_group_kyc": [{ "Code": 0, "Message": "OK" }] },
  "Evidences": {},
  "Result": [{
    "EconomicGroupKycData": {
      "TotalCurrentlyPEP": 5,
      "TotalCurrentlySanctioned": 1,
      "EconomicGroupCompaniesKycData": [{
        "DocNumber": "33923798000100", "DocType": "CNPJ",
        "KycData": { "IsCurrentlyPEP": true, "SanctionsHistory": [...] }
      }],
      "EconomicGroupPeopleKycData": [{
        "DocNumber": "94069050515", "DocType": "CPF",
        "KycData": { "IsCurrentlyPEP": false, "SanctionsHistory": [...] }
      }]
    }
  }]
}
```

---

## Dataset: CNAE risk classification

CNAEs are returned in `BasicData.Activities[]` from the `basic_data` dataset.
Each entry has `IsMain` (bool), `Code` (7-digit string, no formatting), and
`Activity` (description).

### Format normalization (CRITICAL for matching)
The BDC payload uses **7 raw digits** (e.g. `"6492100"`).
The COAF/regulatory lists use **formatted codes** (e.g. `"6492-1/00"`).
Before any comparison, normalize both sides: strip `-` and `/` from the
reference list, compare as plain digit strings.
`"6492-1/00"` → `"6492100"` → matches `Code: "6492100"` ✅

### Scope: ALL activities, not just IsMain
Check BOTH primary (`IsMain: true`) AND secondary (`IsMain: false`) CNAEs.
Fraudsters commonly register a benign primary CNAE (e.g. `6201501` — software
development) and hide the high-risk CNAE in secondary activities (e.g.
`6619399` — crypto/exchange). Any match in any activity triggers the signal.

### Risk signal: HIGH (ADR 0028)
Any CNAE matching the risk list → signal HIGH [DA-0028].
Storage: the risk list is managed via a repository interface (database-backed),
isolating the volatile list from the rule logic — same "isolate the volatile
behind a stable boundary" principle (ADR 0028).

### COAF/BACEN/CVM risk CNAE list (initial version)
Normalized codes (digits only) for runtime comparison:

```
# Luxury goods / high-value assets (COAF-obligated)
4783101   # Joias e relógios (varejo)
4783102   # Artigos souvenir/bijuterias/pedras preciosas
4649406   # Joias, relógios, pedras preciosas (atacado)
4763605   # Embarcações e veículos recreativos (iates/lanchas)
4511101   # Automóveis/utilitários novos (premium)
4774100   # Artigos de óptica (fachada comum)
4789003   # Objetos de arte (varejo)

# Financial, crypto, gambling (parabancário)
6492100   # Securitização / Factoring / Fomento mercantil
6619399   # Serviços financeiros auxiliares (cripto/exchange/câmbio)
6499999   # Serviços financeiros n.e. (penhor/precatórios/créditos)
9200301   # Casas de apostas / iGaming / cassinos online
9200399   # Jogos de azar e apostas n.e.

# Logistics, transport, import/export (cross-border risk)
4611700   # Representantes comerciais de matérias-primas agrícolas
4930202   # Transporte rodoviário de carga (intermunicipal/internacional)
5250801   # Agenciamento de carga internacional
5250802   # Despachantes aduaneiros

# Real estate and construction
6810201   # Compra e venda de imóveis próprios
6821801   # Corretagem imobiliária
4120400   # Construção de edifícios / incorporadoras

# Cash-intensive businesses
5611201   # Restaurantes e similares
5611203   # Lanchonetes, casas de suco e similares
4731800   # Postos de combustível
9329801   # Discotecas, danceterias, casas noturnas
9601701   # Lavanderias
```

---

## Dataset: relationships

Corporate relationship history — all current and former QSA members,
legal representatives, and other related parties sourced from Receita Federal.

### Response structure

```
Relationships (root)
├── CurrentRelationships[]    — active relationships (EndDate = 9999-12-31)
├── HistoricalRelationships[] — ended relationships (EndDate in the past)
├── Relationships[]           — all combined (current + historical)
└── Aggregate fields:
    TotalRelationships, TotalOwners, TotalEmployees, TotalOwned,
    IsFamilyCompany, IsFamilyOperated
```

Each relationship entry:
- `RelatedEntityTaxIdNumber` — CPF or CNPJ
- `RelatedEntityTaxIdType` — "CPF" or "CNPJ"
- `RelatedEntityName` — person/company name
- `RelationshipType` — "QSA", "REPRESENTANTELEGAL", others
- `RelationshipName` — role (e.g. "DIRETOR", "PRESIDENTE")
- `RelationshipLevel` — "Direct" (or indirect for group members)
- `RelationshipStartDate` — when the relationship began
- `RelationshipEndDate` — 9999-12-31 = active; past date = ended
- `RelationshipDataOrigin` — "RECEITA FEDERAL"

### Fields used by the PJ flow

**Signal source — QSA recent changes (ADR 0029):**
Use `CurrentRelationships[]` filtered by `RelationshipType == "QSA"`.
For each active QSA member, check if `RelationshipStartDate` is within the
last 90 days from the request date. Any match → MEDIUM signal [DA-0033].

Note: `CurrentRelationships` is the authoritative source for active members —
it already filters out ended relationships. No need to parse `Relationships[]`
and manually filter by EndDate.

**Not used in this version:**
- `HistoricalRelationships` — captured for future QSA turnover analysis
- `REPRESENTANTELEGAL` type — informational only this version
- `TotalOwners`, `TotalEmployees`, `TotalOwned` — informational
- Cross-referencing with `owners_kyc` — deferred

### Response shape (confirmed payload — key fields)
```json
{
  "QueryId": "8cfac958-...",
  "Status": { "relationships": [{ "Code": 0, "Message": "OK" }] },
  "Evidences": {},
  "Result": [{
    "Relationships": {
      "CurrentRelationships": [{
        "RelatedEntityTaxIdNumber": "01352980754",
        "RelatedEntityTaxIdType": "CPF",
        "RelatedEntityName": "ANGELO ANTONIO RIBEIRO DA SILVA",
        "RelationshipType": "QSA",
        "RelationshipName": "DIRETOR",
        "RelationshipLevel": "Direct",
        "RelationshipStartDate": "2017-01-01T00:00:00Z",
        "RelationshipEndDate": "9999-12-31T23:59:59.9999999"
      }],
      "HistoricalRelationships": [{ "..." : "..." }],
      "TotalRelationships": 80,
      "TotalOwners": 8
    }
  }]
}
```
