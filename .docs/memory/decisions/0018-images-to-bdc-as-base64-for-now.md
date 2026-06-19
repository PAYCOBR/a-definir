# ADR 0018 — Deliver images to BigDataCorp as base64 (for now)

- **Status**: accepted
- **Date**: 2026-06-14
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain, 4-infrastructure

## Context

BigDataCorp accepts images as base64 OR as a URL. Two delivery strategies:
- base64: encode in-memory, send in the request body. Local CPU, ~33% size
  inflation, no extra network round-trips.
- temporary (pre-signed) URL: upload to S3, send the URL; BDC fetches it. Adds
  network round-trips (upload + BDC fetch) and re-introduces exposure (a leaked
  pre-signed URL exposes a document image during its validity).

Concern raised: under HIGH VOLUME / async sending, base64 memory/CPU could
become a bottleneck. But current volumetry and resource usage are UNKNOWN.

## Decision

Use base64 NOW. It is simpler, has no extra round-trips, lowest exposure, and
reuses the existing "resolve source → bytes → base64" machine (ADR 0006) without
adding responsibility to an already-busy service.

Optimizing for an UNMEASURED scale problem would be premature. To keep the door
open, the BDC image-delivery is a strategy behind a boundary (like the
TokenStore in ADR 0017): if measured volume shows memory pressure, swap to the
temporary-URL (or streaming) strategy WITHOUT rewriting the flow.

## Consequences

- Simplest path now; no new responsibility; lowest exposure.
- Trade-off consciously DEFERRED, not ignored: the trigger to revisit is
  measured memory pressure under real volume; the documented alternative is the
  temporary-URL strategy, swappable behind the boundary.
- The pre-flight already produces base64, so this is a natural fit.

## Technical note — why not "streaming to BigDataCorp"? (for the future reader)

If someone reads the code and wonders why images aren't streamed to save memory
at high volume, here is the reasoning:

- **Two meanings of "streaming"**:
  - *Processing streaming* — the receiver processes data as it arrives.
    BigDataCorp's REST API does NOT do this; like most REST APIs, it needs the
    COMPLETE request body before it processes (it won't analyze a document from
    10% of the bytes). So "stream to BDC" is not a thing.
  - *Transmission streaming* — bytes travel in chunks over the network anyway.
    The real question is whether OUR service holds the whole file in memory.

- **The high-volume pattern is "stream to S3", not "stream to BDC"**: let an
  intermediate store (S3) absorb the file's weight. The client upload flows
  straight to S3 (service doesn't buffer the whole file), then BDC fetches it
  via a temporary URL (service doesn't buffer it again). The service moves
  references and coordinates; S3 carries the bytes. Memory per request stays
  small and roughly constant regardless of file size or concurrency.

- **Why it's NOT trivial for THIS service**: our flow is ANALYTIC, not a mere
  relay. The pre-flight must inspect the full image (resolution, integrity,
  containsFace to resolve front/back — ADR 0011). Analysis needs the decoded
  content, so something must read the whole image somewhere. With the S3 path
  you either (a) re-read the image from S3 for the pre-flight (trades memory for
  network I/O) or (b) analyze in-flight (hard for face detection). Streaming
  shines for RELAY flows; ours is analytic, so streaming is a future
  optimization, not the opening move.

- **Trigger to revisit**: measured memory pressure under real volume. The
  swap path is: stream upload → S3, send BDC a temporary URL, pre-flight reads
  from S3. All behind the strategy boundary, so it's a non-breaking change.

## Alternatives considered

- Temporary URL now: rejected — premature; adds round-trips, exposure, and a new
  responsibility against unmeasured benefit.
- Hybrid (base64 default, URL above a size threshold): deferred — viable later if
  volumetry justifies; the boundary makes it a non-breaking change.
