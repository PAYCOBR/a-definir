# Learning 0002 — Validate Provider Payload Integrity

- **Date**: 2026-06-19
- **Context**: Integrations with external data providers (e.g., BigDataCorp) often rely on HTTP status codes to determine success (e.g., `HTTP 200 OK`).
- **Observation**: A provider might return a `200 OK` response but omit critical mandatory data blocks (like `BasicData` or `TaxIdStatus`) due to unannounced schema changes, partial degradation, or lack of data for a specific document.
- **Consequence**: If the internal pipeline blindly assumes that a `200 OK` guarantees the presence of core fields, it will either trigger a nil-pointer panic (if unhandled) or silently skip essential validation rules (e.g., failing to flag an inactive company).
- **Learning & Rule**: Never trust the HTTP status alone. Always validate the structural integrity of the provider's payload before routing it to the business logic. If a core dependency (like `BasicData`) is missing, explicitly abort the pipeline and return a mapped Integration Error (e.g., HTTP 502 with `DA-0035`), alerting the client that the provider's data contract was violated.
