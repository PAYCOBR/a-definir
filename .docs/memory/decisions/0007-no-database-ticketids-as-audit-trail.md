# ADR 0007 — No database; BigDataCorp TicketIds are the audit trail

- **Status**: accepted
- **Date**: 2026-06-13
- **Deciders**: human (payco), @pm
- **Layer**: 1-domain, 4-infrastructure

## Context

A KYC/compliance service needs traceability: the ability to prove later what
was checked and why a subject passed or failed. The classic approach is a
database storing each verification. At this stage we see no need to own a
database (cost and operational overhead).

Every BigDataCorp endpoint returns a transaction identifier (TicketId / QueryId
/ Evidences Id). These already point to a record BigDataCorp keeps.

## Decision

data-api has NO database for now. The BigDataCorp transaction identifiers ARE
the audit trail: the service returns them to the client, who can reconstruct
any query with BigDataCorp later. Returned fields:
biometry_id, kyc_id, kyc_evidence_id, documentscopy_id, face_image_id,
document_image_id.

## Consequences

- No DB to run, secure, or pay for at this stage.
- Traceability is outsourced to BigDataCorp via the returned ids. The client
  is responsible for persisting them if it needs its own record.
- If regulators or the business later require local retention, this decision is
  revisited (a DB is added; this ADR is superseded).
- The ids must always be returned, even on partial failure, so the trail is
  never lost.

## Alternatives considered

- Add a database now: rejected — no current need, adds cost/ops the project
  cannot justify yet.
- Return nothing and rely on logs: rejected — logs are not a reliable,
  client-accessible audit trail.
