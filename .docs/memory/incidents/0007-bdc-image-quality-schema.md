# Incident 0007: BigDataCorp ImageQuality Schema Mismatch

**Date**: 2026-06-24
**Context**: BigDataCorp Integration (Image PF Flow)
**Author**: @qa

## Problem
The `ImageQuality` API returned the error `BDC empty Result array`. The client implementation (`internal/client/bigdatacorp.go`) expected the payload to be wrapped in a `Result` array like `{ "Result": [ { "ImageQuality": { ... } } ] }`, because the BigDataCorp documentation specified this exact structure. 

## Root Cause
BigDataCorp's official API documentation is severely inaccurate for the `ImageQuality` payload. In reality, the endpoint returns the flat JSON object directly at the root, completely omitting the `Result` array wrapper. Because the Go struct used a nested array wrapper, `json.Unmarshal` silently failed to map anything, leaving the length of `Result` as 0.

## Fix Applied
- `client.bigdatacorp.go`: Replaced `bdcImageQualityWrapper` with a flat `bdcImageQualityResponse` struct that maps the root JSON elements (`ticketId`, `resultCode`, `imageIsBig`, etc.) directly.
- The artificial check for `len(wrapper.Result) == 0` was removed, preventing the false positive error.

## Learnings Applied
This validates the recent learning rule added in `generating-go-code/SKILL.md`: "DO NOT blindly trust documentation for complex JSON nodes. Write a scratch script to capture the raw JSON."
A scratch script was successfully used to dump the root `RAW BDC ImageQuality JSON` and prove the documentation's inaccuracy.
