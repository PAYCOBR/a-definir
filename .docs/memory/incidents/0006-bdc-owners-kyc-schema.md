# Incident 0006: BigDataCorp OwnersKyc Schema Mismatch

**Date**: 2026-06-24
**Context**: BigDataCorp Integration (Empresas PJ Flow)
**Author**: @qa

## Problem
The API was returning unmarshal errors or `null` for `OwnersKyc` in the BigDataCorp PJ pipeline (`data-api/internal/client/bigdatacorp.go`). 
The domain objects expected an array (`[]EconomicGroupItem`) inside `CompanyOwnersKycData` and `PeopleOwnersKycData`, similar to the structure returned by `EconomicGroupKycData`. 
This caused a `json: cannot unmarshal object into Go struct field ... of type []domain.EconomicGroupItem` because the BDC API does not return an array.

## Root Cause
BigDataCorp's `owners_kyc` dataset has a highly irregular JSON schema:
1. It is nested inside an array called `Result`.
2. The key is `"OwnersKycData"`, not `"OwnersKyc"`.
3. The individual owners are NOT an array. They are nested maps/objects. `CompanyOwnersKycData` and `PeopleOwnersKycData` are both `map[string]any` where the dynamic **key is the CNPJ or CPF** and the value is the `EmpresasKycData` object containing `IsCurrentlyPEP` and `SanctionsHistory`.

## Fix Applied
- `domain.EmpresasOwnersKyc`: Refactored to use `map[string]EmpresasKycData` instead of arrays.
- `client.bigdatacorp.go`: Re-introduced a custom parsing loop that explicitly traverses `CompanyOwnersKycData` and `PeopleOwnersKycData`, iterating over the dynamic CNPJ/CPF keys and doing manual `json.Unmarshal` onto the Go struct.
- `domain/pj_rules.go`: Updated the Business Rules engine to iterate over the dynamic maps properly instead of array structs.

## How to avoid in the future
When mapping complex payloads from external data aggregators (especially BigDataCorp), **never assume symmetry** between seemingly similar nodes (e.g. `EconomicGroupKycData` uses arrays, but `OwnersKycData` uses maps). Always capture raw HTTP responses using isolated scripts (`scripts/bdc_verify/main.go`) to print out the real JSON schema before writing Go structs.
