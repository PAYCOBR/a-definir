# ADR 0014 — Input is multipart/form-data, not JSON+base64

- **Status**: accepted
- **Date**: 2026-06-14
- **Deciders**: human (payco), @pm
- **Layer**: 2-api

## Context

The service receives up to three images (front, back, selfie), each as an
uploaded file OR an internal S3 URL. The input could be JSON (images as base64)
or multipart/form-data (files as binary parts).

## Decision

Use multipart/form-data. Each image is sent as either `<name>_file` (binary) or
`<name>_url` (internal S3 URL); `document` (CPF) is a text field. Exactly one of
file/url per image.

## Consequences

- The client (often a web app) uploads files natively and is NOT burdened with
  base64 encoding — responsibility stays in the service, which already resolves
  every image to bytes→base64 for BigDataCorp (ADR 0006).
- Avoids the ~33% base64 bloat and extra memory on a synchronous, image-heavy
  path.
- Cost: documenting multipart in Swagger is slightly more work — a one-time cost.

## Alternatives considered
- JSON + base64: rejected — pushes encoding cost to the client and bloats the
  payload/latency on a synchronous path.
- Mixed (JSON for URLs, multipart for files): rejected — two input contracts to
  maintain, document, and test; doubles the error surface.
