# apps/server — profile `service`

Stack: Go 1.26.2, chi v5, `modernc.org/sqlite`, goose embedded migrations.

## Deviations

- **arch-bnd-01 / arch-nam-04 / arch-bnd-05 (Go packages instead of TS barrels and aliases):**
  layers live as Go packages under `internal/{domain,application,infrastructure,composition}`;
  Go import graph and package boundaries replace the TS barrel/alias rules. There are no
  `index.ts` barrels because Go packages are the public surface. Composition builds
  infra → application → presentation in `internal/composition`. Reason: Go project, not TS.
  Date: 2026-12-21. Removal condition: an architecture lint/profile for Go exists.
- **arch-nam-01 / arch-nam-02 (file naming and tests):** source files use kebab-case with role
  suffixes (`*.use-case.go`, `*.repository.go`, `*.adapter.go`, `*.handler.go`); unit tests sit
  next to code, integration tests live in `tests/` and SQLite repository tests next to the
  adapter. Reason: Go testing conventions; no checker for Go names. Date: 2026-12-21.
  Removal condition: Go naming lint / playbook Go profile exists.
- **arch-tst-01 (lint gate):** there is no `@iwwwanow/eslint-config` profile for Go; the lint gate
  is `go vet ./...` together with `go test ./...`. Date: 2026-12-21. Removal condition: Go lint
  rule/config exists.
- **arch-uc-01 / arch-uc-04 (use cases and ports):** each use case is a Go struct in
  `internal/application/use-cases/` with a single `Execute` method; ports and repository
  contracts are interfaces in `internal/application/{ports,repositories}`; implementations live in
  `internal/infrastructure/{adapters,repositories}`. Reason: Go idiom matching the playbook form.
  Date: 2026-12-21. Removal condition: playbook Go profile specifies a different form.
- **arch-txt-01 (localization):** no `application/localization` layer yet: the API returns
  machine-readable errors and JSON keys; user-facing Russian texts live in the web client.
  Date: 2026-12-21. Removal condition: server needs localized user-facing texts.
- **Booking of assets:** flower PNG assets are embedded from `assets/flowers/` (top-level
  package `assets`) and served at `/flowers/*`; the embedded migrations live in
  `internal/infrastructure/db/migrations/`. Reason: `go:embed` requires files inside the package
  module tree. Date: 2026-12-21. Removal condition: assets/migrations served by another component.
- **Temporary storage:** SQLite instead of Postgres on `ru-timeweb` due to host memory limits;
  SQL is isolated in `internal/infrastructure/repositories`; Postgres move is a backlog item.
  Date: 2026-12-21. Removal condition: Postgres host/resource is available.
