# data-api Message Codes (DA-xxxx)

The service's own result/message codes, returned in `analysis_result[].code`
and surfaced in the response `message`. These are OUR codes (not BigDataCorp's).
Distinct from BDC codes, which are mapped to buckets in the bigdatacorp/*.md
reference tables.

## Outcome codes
- `DA-0000` Analyzed (Used when the pipeline completes but does not make an approval/refusal decision, e.g., PJ flow)
- `DA-0001` Approved
- `DA-0002` Rejected
- `DA-0003` Internal System Error

## Face image quality (/qualidadedeimagem/face)
- `DA-0004` Face image is too large            (overSizedImage == true)
- `DA-0005` Face image is too small            (downSizedImage == true)
- `DA-0006` Face image is in low resolution or sharpness  (poorImage == true;
            also return validation_Feedback messages, WITHOUT a code field)
- `DA-0007` Face image does not contain a face  (containsFace == false)
- `DA-0008` Face image validation did not pass  (resultCode != 62)

## Document image quality (/qualidadedeimagem/documento)
- `DA-0009` Document image is too large         (overSizedImage == true)
- `DA-0010` Document image is too small         (downSizedImage == true)
- `DA-0011` Document image is in low resolution or sharpness  (poorImage == true;
            also return validation_Feedback messages, WITHOUT a code field)
- `DA-0012` Document image validation did not pass  (resultCode != 61)

## Document side consistency (two document images analyzed)
- `DA-0013` No front document image provided    (both containsFace == false)
- `DA-0014` No back document image provided      (both containsFace == true)

## OfficialInfo fallback (RG comparison via /pessoas)
- `DA-0016` CPF does not match the collected RG  (DocumentLast4Digits vs
            IDENTIFICATIONNUMBER mismatch, or either field absent — ADR 0020)

## KYC / political exposure (/pessoas datasets kyc + political_involvement)
- `DA-0017` Political exposure detected — IsPep or WasFormerlyElected (ADR 0021)

## Notes
- `validation_Feedback` messages (from poorImage cases) are returned in
  analysis_result WITHOUT a `code` field — BDC provides the message but no code.
- New codes are appended sequentially; never renumber an existing code.
- The mapping from each BDC field/flag to these codes is implemented in the
  analysis layer per 1-domain/rules.md.

---

## PJ flow signals (DA-0018+)

### CRITICAL signals
- `DA-0018` Company inactive — TaxIdStatus is not ATIVA              (basic_data)
- `DA-0019` Company is PEP                                            (kyc)
- `DA-0020` Company has active sanction (MatchRate >= 95)             (kyc)
- `DA-0021` Active owner is PEP — [owner CPF/name in description]    (owners_kyc)
- `DA-0022` Active owner has active sanction (MatchRate >= 95)        (owners_kyc)
  — [owner CPF/name in description]

### HIGH signals
- `DA-0023` Company age <= 1 month                                    (basic_data)

### MEDIUM signals
- `DA-0024` Company age > 1 month and < 6 months                     (basic_data)

### HIGH signals (continued)
- `DA-0027` Economic group member is PEP or sanctioned (MatchRate >= 95)     (economic_group_kyc)
  — [member DocNumber/DocType in description]

### Dynamic signals (level varies)
- `DA-0028` Company has CNAE classified as risk (level defined by CNAE map)  (basic_data)
  — applies to primary AND secondary CNAEs

### MEDIUM signals (continued)
- `DA-0033` Recent QSA change — new member joined in the last 90 days          (relationships)
  — [member name + start date in description]

### Deferred signals (codes reserved, not yet implemented)
- `DA-0029` RESERVED — MTE Lista Suja (slave labor) → CRITICAL
- `DA-0030` RESERVED — Criminal proceedings / arrest warrants → CRITICAL
- `DA-0031` RESERVED — UBO / tax haven ownership → HIGH
- `DA-0032` RESERVED — Virtual/shared address → HIGH
- `DA-0034` RESERVED — Capital incompatibility com CNAE → MEDIUM

### Integration Errors
These errors are returned when an external integration fails. The raw provider error (e.g., HTTP code, raw message) MUST NOT be exposed to the client. The exact user-facing message below MUST be returned in the `message` field, and the detailed error must be restricted to internal logs.

- `DA-0035` Provider data missing (basic_data or TaxIdStatus not returned by provider)
- `DA-0041` Provider Authentication Error (BDC codes -111, -401, -1000, -1200)
- `DA-0042` Provider Configuration Error (BDC code -120)
- `DA-0043` Provider Request Limit Reached (BDC code -320)
- `DA-0044` Provider Invalid Request (BDC codes -321, -1701)

## Image Validation Fallbacks
These codes are used when the provider flags an image issue but `validation_Feedback` is empty:
- `DA-0036` Image size is too big                (imageIsBig == true)
- `DA-0037` Image dimensions are too big         (overSizedImage == true)
- `DA-0038` Image dimensions are too short       (downSizedImage == true)
- `DA-0039` Image quality is too low             (poorImage == true)
- `DA-0040` (Deprecated) Inadequated subject distance (imageDistanceOk == false)
- `DA-0045` Local image validation failed        (Local pre-flight checks)
