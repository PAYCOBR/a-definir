# ADR 0020 — OfficialInfo absent: fallback via /pessoas + RG comparison

- **Status**: accepted
- **Date**: 2026-06-16
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain

## Context

Documentoscopy returns `OfficialInfo` (OFFICIALNAME, OFFICIALBIRTHDATE, etc.)
only for certain document types. For others — not precisely specified by BDC —
this field is absent. Without OfficialInfo, the eliminatory match checks
(BIRTHDATEMATCH, NAMEMATCHPERCENTAGE, MOTHERNAMEMATCHPERCENTAGE) cannot run,
and the extracted record fields (name, birth_date, age, mothers_name) are empty.
The document was processed, but identity verification is incomplete.

However, `DocInfo.IDENTIFICATIONNUMBER` is always present even when OfficialInfo
is absent — it contains the document's identification number (e.g., the RG
number). And the `/pessoas` endpoint (already used for KYC) returns
`BasicData.ExtendedDocumentInformation.RG.DocumentLast4Digits`.

## Decision

When documentoscopy returns NO OfficialInfo, apply a CONDITIONAL FALLBACK:

1. Call `/pessoas` with BOTH datasets in a single request:
   `basic_data` (for RG comparison) + `kyc` (for PEP/sanctions — reused later).
   This is ONE paid call, not two. The KYC result is cached and reused when
   the pipeline reaches the KYC stage — no duplication.

2. Compare `BasicData.ExtendedDocumentInformation.RG.DocumentLast4Digits` (from /pessoas) with the
   LAST 3 DIGITS of `DocInfo.IDENTIFICATIONNUMBER` (from documentoscopy).
   IMPORTANT: despite the field name "Last4Digits", empirical testing shows only
   the last 3 digits are reliable (the 4th varies). Always compare last 3 only.
   - They match → document belongs to the CPF; identity partially validated;
     proceed to biometrics.
   - They don't match → REFUSE: CPF does not match the RG collected.
   - Either field absent → REFUSE: cannot validate (safer than approving).

3. The pipeline order remains consistent with ADR 0010 (identity-first, KYC
   last): the /pessoas call is CONDITIONAL (only when OfficialInfo absent) and
   the KYC result it returns is REUSED, not duplicated. In the normal path
   (OfficialInfo present), /pessoas still runs last.

## Consequences

- Handles more document types gracefully instead of outright refusing.
- Zero extra paid calls: the /pessoas result is reused for KYC. Cost = same as
  the normal path; structure = slightly more complex (conditional branch).
- The extracted record (name, birth_date, etc.) remains EMPTY when OfficialInfo
  is absent — the fallback only validates identity via RG, it does not populate
  the record fields (those come from OfficialInfo only).
- New failure code needed: "CPF does not match the collected RG" → DA-0016
  (to be added to message-codes.md).
- "Field absent" case (either DocumentLast4Digits or IDENTIFICATIONNUMBER
  missing) → treated as inconclusive → REFUSE with DA-0016.

## Alternatives considered

- Refuse whenever OfficialInfo is absent: rejected — penalizes valid subjects
  whose document type BDC doesn't process fully; the RG fallback is low-cost.
- Always call /pessoas before biometrics (not conditional): rejected — would
  change the pipeline order for ALL cases and revisit ADR 0010 without need.
