# Use sqlc with pgx and RepeatableRead transactions for survey reads

We generate typed data-access code with `sqlc` on top of `pgx/v5` rather than using an ORM, and we wrap survey exports (`ExportSurvey`) and results aggregation (`GetSurveyResults`) in `pgx.RepeatableRead` transactions. Explicit SQL keeps complex queries, partial projections, and row-level locking predictable, while snapshot isolation ensures survey definitions, participants, and events are read from a single consistent point in time even while respondents submit concurrently.

## Considered Options

- **GORM or another ORM**: faster for basic CRUD, but obscures locking, partial column projections, and transaction isolation semantics needed for research-grade survey integrity.
- **Default `ReadCommitted` transactions**: simpler, but allows concurrent submissions or template republishes to produce mismatched participant counts, definitions, and events within a single export or aggregation.

## Consequences

- Every schema change requires writing SQL migrations and regenerating `internal/db` via `sqlc`, plus maintaining explicit mappers in `internal/handlers/db_mappers.go`.
- Survey read endpoints must execute through `database.WithTxOptions` with `pgx.RepeatableRead` rather than standalone pool queries.
