# Incident 0008: BDC Returns Empty Body 200 OK on Invalid Endpoints

**Date**: 2026-06-24
**Context**: BigDataCorp Integration (Documentoscopy and FaceMatch)
**Author**: @qa

## Problem
The `VerifyPFUsecase` pipeline crashed completely at the very first step of `Documentoscopy` with the error `unexpected end of JSON input`.

## Root Cause
The client implementation in `internal/client/bigdatacorp.go` had incorrect, hardcoded paths for the BigID endpoints:
- Documentoscopy was pointing to `/verifyid` instead of `/bigid/documentoscopia/checar`.
- FaceMatch was pointing to `/facematch` instead of `/bigid/biometria/facial/checar`.

Critically, when the BigDataCorp IIS server (`app.bigdatacorp.com.br`) receives a request on an invalid path, it does not reliably return a `404 Not Found`. Instead, it returns an `HTTP 200 OK` with an entirely empty body (`Content-Length: 0`).
Because `doRequest` ignores json unmarshalling errors on its standard Error struct fallback, the empty payload was passed to the endpoints logic which crashed upon executing `json.Unmarshal` against the expected model.

In addition, the payload model for these identity endpoints was incorrect. The endpoints expect a `Parameters` key that contains a `C#` style generic list of strings (`["DOC_IMG=...", "DOC_IMG_BACK=..."]`), rather than a dynamic map or distinct keys.

## Fix Applied
- `client.bigdatacorp.go`: Corrected the Documentoscopy and FaceMatch endpoints to match the exact paths defined in `contract.md`.
- Refactored `bdcDocoscopyRequest` and `bdcFaceMatchRequest` to use `Parameters []string`.
- Added defensive `if len(resBytes) == 0` checks before `json.Unmarshal` for both endpoints, throwing a clear `fmt.Errorf("empty JSON response from BigDataCorp")` instead of letting `json` crash.

## Learnings Applied
- **Never trust BDC HTTP Status Codes**: An HTTP 200 OK can still be a complete failure or an invalid endpoint.
- **Empty Body handling**: Any parsing logic against BDC must explicitly guard against 0-byte responses to prevent Go pipeline panics.
