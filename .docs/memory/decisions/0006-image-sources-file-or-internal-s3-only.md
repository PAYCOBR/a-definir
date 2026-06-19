# ADR 0006 — Image sources: uploaded file or internal S3 URL only

- **Status**: accepted
- **Date**: 2026-06-13
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain, 4-infrastructure

## Context

BigDataCorp's identity endpoints accept images as base64 or as a URL. The
data-api client therefore could, in principle, send images as: an uploaded
file, an internal S3 URL, or an arbitrary public internet URL.

Accepting an arbitrary public (or any client-controlled) URL that the server
then fetches is a classic SSRF (Server-Side Request Forgery) vector: a caller
could point the URL at internal network addresses and make the service fetch
them. It also adds unbounded latency and size risk to the synchronous flow.

## Decision

data-api accepts images ONLY as:
1. An uploaded FILE (bytes), or
2. A URL pointing to the INTERNAL S3 bucket (validated to be that bucket).

Public internet URLs are NOT accepted. For S3 URLs, the service validates the
host/bucket before downloading, and downloads with a size limit and timeout.

## Consequences

- SSRF risk is largely removed: the service only fetches from a known internal
  bucket it controls, never an arbitrary client-supplied address.
- The service needs S3 credentials and a bucket-validation rule (4-infra).
- The pre-flight gains a "resolve source" step: download from S3 when needed,
  before the local quality check and base64 encoding.
- Bounded latency/size: downloads are limited and time-boxed within the
  synchronous request.

## Alternatives considered

- Accept arbitrary public URLs: rejected — SSRF risk, unbounded latency/size.
- Files only (no S3): rejected — the internal S3 path is a legitimate, safe
  source for images already stored in our infrastructure.
