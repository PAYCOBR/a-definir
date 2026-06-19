# ADR 0031 — Dynamic Risk Levels for CNAEs

- **Status**: accepted
- **Date**: 2026-06-19
- **Deciders**: human (payco), @engineer
- **Layer**: 1-domain, 4-infrastructure

## Context

The initial PJ flow implementation hardcoded all flagged CNAEs (from COAF/BACEN/CVM) as `HIGH` risk. The `CNAERepository` only returned a boolean indicating presence (`IsRiskCNAE`) or a description string (`GetRiskCNAE`).

As the risk list expands, some CNAEs will inevitably represent different degrees of threat. Hardcoding a single severity level limits the system's ability to accurately reflect the nuances of various business activities, and coupling the severity to the Go evaluation logic creates unnecessary maintenance overhead.

## Decision

We will change the internal memory representation of the CNAE risk map to hold a composite struct (`domain.CNAERisk`) containing both the **Description** and the **RiskLevel**. 

The `DA-0028` signal logic will no longer hardcode the severity as `HIGH`. Instead, it will dynamically inherit the severity weight directly from the `CNAERisk` struct returned by the repository.

## Consequences

- **Flexibility**: When new CNAEs are added or the list expands, business operations can easily assign specific severity weights (`CRITICAL`, `HIGH`, `MEDIUM`) per activity in the dictionary, without modifying the Go evaluation logic (`pj_rules.go`).
- **Database Readiness**: This structure (`cnae`, `description`, `level`) perfectly mirrors the columns of a relational database table, paving the way for a seamless migration if the DB-less constraint (ADR 0007) is ever lifted.
- **Documentation Updates**: The `DA-0028` signal is reclassified as "Dynamic" in `message-codes.md` and `rules.md` to reflect that its severity varies by CNAE.
