# ADR 0030 — PJ In-Memory CNAE Repository (No-DB compliance)

- **Status**: accepted
- **Date**: 2026-06-19
- **Deciders**: human (payco), @pm
- **Layer**: 4-infrastructure

## Context

ADR 0028 defines that the CNAE risk list must be abstracted behind a `CNAERepository` interface in the domain layer, keeping volatile regulatory lists out of the core business logic. ADR 0028 suggested a "database-backed implementation".

However, ADR 0007 strictly dictates that "The service owns NO database". Introducing a database solely for a CNAE risk list violates the stateless and DB-less microservice architecture defined in ADR 0007.

## Decision

We will adhere to the **hexagonal architecture** principle. The domain will still define the `CNAERepository` interface to decouple the business logic from the storage mechanism. 

However, the infrastructure layer will implement this interface using **in-memory maps hardcoded in the Go code** (simulating a database). 

This approach:
1. Satisfies ADR 0007 by avoiding an external database connection.
2. Satisfies the architectural decoupling of ADR 0028, leaving the domain completely clean and unaware of the storage mechanism.
3. Leaves a clear, isolated path (`internal/infrastructure/repository/cnae_memory_repo.go`) for a future database implementation if the requirements change and a real database is introduced later.

## Consequences

- The `data-api` remains stateless and free of database connections (fast startup, simple deployment).
- The risk list is embedded in the binary via the in-memory map. Updates to the risk list will require a code commit and redeployment (which is acceptable for the current phase).
- The domain logic (`usecase`, `rules`) remains identical and isolated.
