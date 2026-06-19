# Learning 0002 — Validate provider payload integrity

- **Type**: integration pattern (reusable)
- **Date**: 2026-06-19
- **Layer**: 1-domain, 3-client
- **Applies to**: usecase, client, domain

## The pattern

Integrations with external data providers (e.g., BigDataCorp) often rely on HTTP status codes to determine success. However, a `200 OK` response does not guarantee the presence of critical mandatory data blocks (like `BasicData` or `TaxIdStatus`). Provider schemas may change unannounced, or partial system degradation might lead to incomplete data.

The pattern is: **Never trust the HTTP status alone**. Always validate the structural integrity of the provider's payload before routing it to the core business logic.

## The decision rule (automatic)

Before executing business rules, explicitly verify if the core dependency fields returned by the provider exist:

1. If the payload is intact, proceed normally.
2. If a core dependency (like `BasicData` or `TaxIdStatus`) is `nil` or empty, abort the pipeline immediately. Do not attempt to process partial data.
3. Return a mapped Integration Error (e.g., HTTP `502 Bad Gateway` with a specific application code like `DA-0035`), clearly alerting the client that the provider's data contract was violated.

## The danger to avoid

- **Silent skips**: Assuming a `200 OK` is structurally valid without checking could cause the business logic to silently skip essential validation rules (e.g., failing to flag an inactive company because the status field simply wasn't returned).
- **Nil-pointer panics**: Routing unvalidated, incomplete structures to the domain layer will inevitably trigger runtime panics when accessing deeply nested fields.

## Idiomatic tool

Implement these integrity checks at the boundary between the external payload and the domain logic (typically at the start of the `Evaluate` layer or `Usecase`). Use explicit Go error types (e.g., `var ErrMissingBasicData = errors.New(...)`) so the HTTP Handler can properly intercept them via `errors.Is(err, ...)` and translate them into `502 Bad Gateway` rather than masking them as a generic `500 System Error`.
