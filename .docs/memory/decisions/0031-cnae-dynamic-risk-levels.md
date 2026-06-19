# ADR 0031: Dynamic Risk Levels for CNAEs

- **Date:** 2026-06-19
- **Status:** Accepted
- **Context:**
  The initial PJ flow implementation hardcoded all flagged CNAEs (from COAF/BACEN/CVM) as `HIGH` risk. The `CNAERepository` only returned a boolean indicating presence (`IsRiskCNAE`) or a description string (`GetRiskCNAE`).
- **Decision:**
  We decided to change the internal memory representation of the CNAE risk map to hold a composite struct (`domain.CNAERisk`) containing both the **Description** and the **RiskLevel**. 
  The `DA-0028` signal is no longer hardcoded as `HIGH`. It now dynamically inherits the severity directly from the dictionary.
- **Consequences:**
  1. **Flexibility:** When new CNAEs are added or the list expands, business operations can easily assign specific severity weights (`CRITICAL`, `HIGH`, `MEDIUM`) per activity, without changing the Go evaluation logic (`pj_rules.go`).
  2. **Database Readiness:** This structure (`cnae`, `description`, `level`) perfectly mirrors the columns of a relational database table, paving the way for a smooth migration if/when the DB-less constraint (ADR 0007) is lifted.
  3. **Documentation:** The `DA-0028` signal is now classified as "Dynamic" in `message-codes.md` and `rules.md`.
