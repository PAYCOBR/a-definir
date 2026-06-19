# Incident 0002 — ForensicValidations unhandled non-numeric keys

**Date:** 2026-06-19
**Layer:** 1-domain (usecase parsing)

## What happened
During the QA audit phase, it was identified that `strconv.Atoi(codeStr)` was used to parse the keys of `docRes.ForensicValidations` while silencing the error `code, _ := strconv.Atoi(codeStr)`. 

## Root cause
The BigDataCorp `ForensicValidations` object returns codes as string keys (e.g., `"-924"`), but we assumed all keys would strictly be parsable integers. If BigDataCorp returns a non-numeric key (e.g., a metadata field), `strconv.Atoi` would fail silently and return `0`, which might unexpectedly map to a validation bucket or bypass rules incorrectly. Silencing errors with `_` is against the strict Go practices defined in the project.

## Fix applied
Updated `verify_pf_usecase.go` to explicitly handle the parsing error:
```go
code, err := strconv.Atoi(codeStr)
if err != nil {
    continue // ignore non-numeric keys in forensics
}
```

## How to avoid
Never silence errors with `_`, especially when parsing dynamic external JSON payloads where keys are not strongly typed by a struct. Always handle `strconv.Atoi` or similar conversions safely.
