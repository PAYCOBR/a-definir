# Incident 0004 — Boolean flag with zero-value=false silently inverted the intended default

**Date:** 2026-06-21
**Layer:** 1-domain (entities) / usecase / tests

## What happened

`VerificationRequest.CheckImages bool` was added to gate BDC image quality calls.
The spec says the default is `true` (run stages). Go's zero value for `bool` is
`false`. All existing tests that constructed `VerificationRequest{}` without
setting `CheckImages` silently took the bypass path — skipping BDC image quality
calls — while appearing to pass, because the mocks allowed any downstream call
to succeed.

The most dangerous consequence: `TestVerifyPFUsecase_Execute/Inverted_Document_Sides_-_Back_has_Face`
was no longer testing ADR 0011 (containsFace front/back resolution). It was
testing the bypass path (front always used as base) with the same expected result,
masking the real coverage gap.

## Root cause

Go zero values for bool default to `false`. A flag whose safe/default state is
`true` must always be set explicitly in every test case and cannot be left to the
struct default.

## Fix applied

1. Added `CheckImages: true` to every existing test case in `verify_pf_usecase_test.go`.
2. Added `wantCheckImagesSkipped bool` assertion field to the test struct and runner.
3. Added a new explicit test case `"Bypass check_images=false - Overall OK, image quality SKIPPED"` that:
   - Sets `CheckImages: false`
   - Installs an `ImageQualityFunc` mock that returns an error if called (enforces non-invocation)
   - Asserts `result.CheckImagesSkipped == true` and `overall == OK`

## How to avoid

When adding a boolean flag whose intended default is `true` to a domain struct:
- Document the zero-value inversion risk in a comment on the field.
- Immediately audit every test that constructs the struct and add the explicit `true`.
- Add a test case that specifically triggers `false` and asserts the bypass contract.
Alternatively, flip the semantics: `SkipImages bool` (zero value = false = run stages)
avoids the inversion. Consider this naming when the safe default is the "run" path.
