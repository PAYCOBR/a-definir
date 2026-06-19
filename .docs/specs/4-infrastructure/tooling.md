# Infrastructure — Tooling, Docs, Tests

## OpenAPI / Swagger documentation
- Handlers carry Swagger annotations (godoc-style comments) describing each
  endpoint, request/response, and status codes.
- A generator/updater command produces and refreshes the OpenAPI spec from the
  annotations (e.g. swag init or equivalent), wired into the Makefile.
- The generated spec lives in the repo; regenerated when handlers change.

## Makefile targets (required)
- `build` — dev build of the binary.
- `swagger` — generate/update the OpenAPI/Swagger docs from handler annotations.
- `run` — run the application locally.
- `lint` — run the linter.
- `test` — run the test suite.
(Names indicative; keep them conventional and documented in the README.)

## Pre-commit hooks
- Run `lint`.
- Run `test`.
- Run `make swagger`.
A commit is blocked if either fails. Keep hooks fast enough to not discourage
committing; heavier checks belong in CI.

## Tests
- **Unit tests** — idiomatic Go (table-driven where natural; `_test.go`
  alongside the code; test the domain rules and the analysis/aggregation logic
  directly, since those carry the business decisions).
- **Integration tests** — exercise the flow with MOCKS for the external
  entities (BigDataCorp endpoints, omniauth, S3). The mocks return canned
  responses, including the corner cases the spec documents (e.g. inverted
  document sides, sanction MatchRate below 95, omniauth 401/400, ForensicValidations
  precedence). This lets the pipeline be tested end-to-end without real paid
  calls — and protects the cost constraint.
- The four-bucket aggregation (ADR 0009) and the pipeline order/short-circuits
  (ADR 0010) are prime targets for tests: they encode the decisions most likely
  to regress.

## Notes
- No database to set up for tests (ADR 0007); state is in-memory.
- Mocks should cover the documented error codes from the reference tables
  (verifyid-result-codes.md, facematch-result-codes.md) so bucket mapping is
  verified against the real catalog.
