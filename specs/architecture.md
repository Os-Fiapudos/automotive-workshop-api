# Current architecture — automotive-workshop-api

This document describes the architecture **actually present in the code** of this
repository as of this date. It does not describe the desired/planned architecture beyond
what is already implemented or explicitly declared as a convention in the code/README
itself. Where the code does not allow something to be determined, it is marked as
**"To be defined"** instead of assumed.

This document must be updated whenever a new feature (via `specs/<feature>/`) changes the
real architecture of the system.

## 1. Architecture overview

The system is a single Go binary (`cmd/api`) that starts an HTTP server using only the
standard library's `net/http` (Go 1.22+'s method-aware `http.ServeMux` patterns), with no
third-party web framework/router. It exposes `GET /health` plus the implemented business
features:
- **auth** (`internal/features/auth/`, [specs/auth/](auth/)) — `POST /api/v1/auth/login`
  and the protected `GET /api/v1/auth/me`.
- **customer** (`internal/features/customer/`, [specs/customer-management/](customer-management/))
  — the six Customer Management endpoints under `/api/v1/customers`.
- **vehicle** (`internal/features/vehicle/`, [specs/vehicle-management/](vehicle-management/))
  — the seven Vehicle Management endpoints under `/api/v1/vehicles`, every one of them
  JWT-protected (unlike `customer`'s routes).
- **service-catalog** (`internal/features/service-catalog/`, Go package `servicecatalog`,
  [specs/service-catalog/](service-catalog/design.md))
  — the five protected service catalog endpoints: `POST|GET /api/v1/services` and
  `GET|PATCH|DELETE /api/v1/services/{id}`.

`internal/features/product/`, `internal/features/service-order/` and
`internal/features/service-order-tracking/` are described by the addenda that follow (stock
usage, tracking, the Clean Architecture refactor) and by decision 22; the numbered sections
below were written for `auth`, `customer`, `vehicle`, and `servicecatalog` and have not been
rewritten for them.

> **Addendum (Phase 3)**: the binary also serves `GET /ready` (readiness, DB ping),
> `GET /docs` (Swagger UI) and the customer self-service routes `/api/v1/customer/me*`
> (`role=customer`), and every pre-existing JWT route now requires `role=admin`. The
> customer login runs outside this binary (`automotive-workshop-lambda-auth`). See
> decision 23 in §10.

> **Addendum (`specs/service-order-tracking/`)**: a fifth implemented feature exists beyond
> the four described below — `service-order-tracking`
> (`internal/features/service-order-tracking/`, Go package `servicetracking`), the
> customer-facing `GET /api/v1/acompanhamento/{codigo}` (RF12). Unlike every feature
> described in this document, it is deliberately **not** wrapped in `middleware.RequireAuth`
> — it validates its own high-entropy tracking token (`internal/shared/trackingtoken`,
> sent via the `X-Tracking-Token` header) instead of the administrative JWT. It reuses
> `shared/apierror` (the envelope its closest sibling, `service-order`, uses) and reads
> `service_orders`/`vehicles`/`service_order_history` directly via SQL, the same
> cross-feature-table-read-without-a-Go-import pattern `service-order` already established
> for `vehicles`/`customers`. `service-order` itself gained one change for this: its
> `POST /api/v1/service-orders` now also auto-generates the tracking token in the same
> creation transaction, returned once as `trackingToken` in that response. See
> `specs/service-order-tracking/design.md` for the full design — not folded into §1/§2 below
> since, like `product`/`service-order`, this document's per-feature sections were not kept
> current for every implemented feature.

> **Addendum (`specs/service-order-query/`)**: `service-order` (the same package/feature
> `service-order-opening` and `service-order-diagnosis-quote` extend, not a new one) gained
> two read-only, `requireAuth`-wrapped routes: `GET /api/v1/service-orders` (paginated,
> filterable listing) and `GET /api/v1/service-orders/{id}` (full detail — `{id}` accepts
> either the order's UUID or its sequential code, since Go 1.22's `http.ServeMux` cannot
> host a separate literal `.../code/{code}` route alongside the pre-existing `{id}/quote`/
> `{id}/diagnosis` routes at the same path depth; discovered the same way decision 18 below
> was, by actually registering the routes, not just `go build`/`go vet`/`go test`). See
> `specs/service-order-query/design.md` for the full design, including why the ticket's
> two-route suggestion had to become one.

> **Addendum (`specs/service-order-execution/`)**: `service-order` gained four more
> `requireAuth`-wrapped routes: `POST /api/v1/service-orders/{id}/executions` (start a
> service execution), `POST /api/v1/service-orders/{id}/executions/{executionId}/finish`
> (finish one), `POST /api/v1/service-orders/{id}/finalize` (`IN_PROGRESS` →
> `COMPLETED`), and `POST /api/v1/service-orders/{id}/deliver` (`COMPLETED` →
> `DELIVERED`). It also implements `ServiceExecution` — the Go name for the
> `AuditServices` entity `docs/data-model/entities.md` already documented but no feature had built
> yet — restructuring its table from a start/end event log to one row per execution with
> its own `started_at`/`ended_at` columns (`docs/data-model/schema.sql`), needed to give the finish
> endpoint a stable execution id to act on. One caveat carried over from planning: no code
> anywhere implements the `AWAITING_APPROVAL` → `IN_PROGRESS` transition (quote
> approval) — this feature treats an order already being `IN_PROGRESS` as an external
> precondition, so its endpoints cannot be exercised end-to-end from a freshly opened order
> through the public API alone yet. See `specs/service-order-execution/design.md` for the
> full design.

> **Addendum (`specs/service-order-quote-decision/`)**: `service-order` gained three more
> routes: `POST /api/v1/service-orders/{id}/quote/send` (`requireAuth`-wrapped, an attendant
> action — `IN_DIAGNOSIS` → `AWAITING_APPROVAL`), and the customer-facing
> `POST /api/v1/acompanhamento/{codigo}/orcamento/aprovar` /`.../reprovar` (never
> `requireAuth`-wrapped, authenticated via the same `X-Tracking-Token` mechanism
> `service-order-tracking` established — reusing `internal/shared/trackingtoken` and reading
> `service_order_tracking_tokens` directly via SQL, the same no-cross-feature-Go-import
> pattern that table's owning feature already set). This is the feature that finally fills
> the `AWAITING_APPROVAL → IN_PROGRESS` gap `specs/service-order-execution/` flagged as an
> external precondition (approval), and adds a matching `AWAITING_APPROVAL → CANCELED`
> branch for rejection — a seventh `ServiceOrder.status` value beyond the six
> `docs/data-model/entities.md` originally documented, added by explicit decision (not the source
> ticket's own, which only recommended it) since a rejected quote can never be altered and
> the order would otherwise have no way to leave `AWAITING_APPROVAL`. It also changes
> already-shipped behavior: composing a quote (`PUT /api/v1/service-orders/{id}/quote`) no
> longer transitions the order by itself — only the new send step does — see
> `specs/service-order-quote-decision/design.md` §1.2 for the erratum this introduces into
> `specs/service-order-diagnosis-quote/design.md` §1.6. See
> `specs/service-order-quote-decision/design.md` for the full design.

> **Addendum (`specs/service-order-quote-decision/` §9, Fase 2)**: one more `service-order`
> route, `POST /api/v1/service-orders/{id}/quote/decision`, for an external system relaying
> the customer's decision (`{"decision":"approved"|"rejected"}`). It is registered without
> `requireAuth` and authenticates instead with the `X-External-Notification-Secret` header,
> compared in constant time against `EXTERNAL_NOTIFICATION_SECRET` (read in `cmd/api/main.go`,
> which fails fast if it is unset). After resolving the order by id it calls the same private
> `decideQuote` core and `DecideQuote` transaction as the tracking-token routes, so the rules
> and the conflict behavior are shared rather than duplicated.

> **Addendum (`specs/service-order-status-update/`, Fase 2)**: `POST /api/v1/service-orders/{id}/status`,
> also registered without `requireAuth`, authenticates with `X-External-Status-Secret`
> against `EXTERNAL_STATUS_UPDATE_SECRET` (required, and must differ from
> `EXTERNAL_NOTIFICATION_SECRET` — `cmd/api/main.go` fails fast otherwise). It dispatches
> `IN_DIAGNOSIS`/`COMPLETED`/`DELIVERED` to the same private cores behind
> `StartDiagnosis`/`FinalizeOrder`/`DeliverOrder`; the repository transition methods now take
> a `notes` argument appended to the history description (always `""` from the
> administrative routes). The calling tool is an n8n service in `docker-compose.yml` whose
> workflow is versioned in `tools/n8n/` and imported on startup.

> **Addendum (`specs/service-order-metrics/`)**: `service-order` gained one more
> `requireAuth`-wrapped route, `GET /api/v1/service-orders/metrics/average-execution-time`,
> a read-only aggregate over `specs/service-order-execution/`'s `audit_services`/
> `ServiceExecution` data — average duration in minutes, grouped by service, over completed
> executions only (`ended_at IS NOT NULL`; an in-progress execution is excluded, not
> counted as zero). Optional `serviceId`/`startDate`/`endDate` filters, no pagination (the
> result is bounded by the number of distinct services with a qualifying execution, not by
> execution volume). See `specs/service-order-metrics/design.md` for the full design.

> **Addendum (`specs/service-order-stock-usage/`)**: `service-order` gained three more
> `requireAuth`-wrapped routes: `POST /api/v1/service-orders/{id}/stock-movements` (deduct
> one or more parts/supplies from stock against an `IN_PROGRESS` order, all-or-nothing per
> request), `GET /api/v1/service-orders/{id}/stock-movements` (list the movements recorded
> against an order), and `POST .../stock-movements/{movementId}/reversal` (undo a previously
> registered deduction, restoring the quantity and linking back to the original movement).
> This is the first feature to persist to `docs/data-model/schema.sql`'s new `stock_movements` table —
> a ledger **shared** with `internal/features/product/`'s own manual stock adjustments
> (`POST /api/v1/products/{id}/stock/adjustments`), distinguished by a nullable
> `service_order_id`, rather than two separate "stock movement" concepts in the same domain.
> That product feature's `StockMovement` domain type and `POST .../stock/adjustments` endpoint
> already existed but were a stub before this change — `AdjustStock` only updated
> `products.current_stock`, and `GET /produtos/{id}/movements` always returned an empty
> array; this feature's schema work fixed that as a small, explicitly-scoped byproduct (its
> `AdjustStock` now writes to `stock_movements` too, and `listMovements` reads it back), not
> a broader refactor of `product`. As with every other cross-feature table read/write in this
> codebase, `service-order` and `product` each write to `stock_movements` through their own
> SQL — neither imports the other's Go package (CLAUDE.md §9.2). See
> `specs/service-order-stock-usage/design.md` for the full design.

> **Addendum (`specs/service-order-architecture-refactor/`, Fase 2, F2-US01)**: `service-order`
> is no longer one flat package. It keeps its single slice folder but is organized in Clean
> Architecture layers whose dependencies only point inward:
> `domain/` (the `ServiceOrder` aggregate, its exported transitions, quotes, executions,
> stock movements, history and every sentinel error; standard library + `uuid` only) <-
> `usecase/` (`Opening`, `Lifecycle`, `Quotes`, `Executions`, `Queries`, `StockUsage`,
> `Metrics`, plus the 17 narrow ports they declare in `ports.go`, replacing the 20-method
> `serviceOrderLookups`) <- `adapter/postgres` (`postgres.Repository`, every SQL statement
> unchanged, `assertions.go` proving it satisfies each port), `adapter/httpapi`
> (`RegisterRoutes`, one handler file per use case, DTOs, the single error -> status mapping)
> and `adapter/notifier` (no-op and Resend). `cmd/api/wiring.go` composes them
> (`buildServiceOrderUseCases`). Routes, status codes and bodies are unchanged.
> `internal/features/service-order/architecture_test.go` enforces the rule over the
> transitive import graph on every `go test ./...`, and `scripts/coverage.sh` gates
> `service-order/...` as one aggregate. The other features keep the flat layout described
> below: their packages mixing HTTP, SQL and rules is recorded technical debt (decision 22),
> not the target shape. See `docs/architecture/architecture-dependency-map.md` for the before/after
> dependency map and the inventory of the other modules.

The folder organization follows the **cmd/ + internal/** pattern, with **vertical slice
(organization by feature)** as the adopted convention: each business feature gathers
handler, service, repository, and model in a single package under
`internal/features/<feature>/`. `internal/features/auth/`, `internal/features/customer/`,
`internal/features/vehicle/`, and `internal/features/service-catalog/` all implement this end
to end (`customer` and `vehicle` organized internally by responsibility file — `model.go`,
`dto.go`, `repository.go`, `service.go`, `handler.go`, `errors.go`, plus `vehicle`'s own
`plate.go` and both features' `httpsupport.go` — rather than by use case; see
`specs/customer-management/design.md` §1.1 for the rationale, reused as-is by
`specs/vehicle-management/design.md` §1.1).
`internal/features/user/` remains an empty placeholder (`doc.go` only) — note this is
unrelated to auth's `users` database table; it's a distinct, not-yet-specified future
feature.

`internal/shared/` holds cross-cutting code from all four features: a single shared
Postgres connection pool (`shared/database`, first introduced by auth, now used by every
feature's repository), JWT issuing/verification (`shared/token`) and the authentication
middleware (`shared/middleware`) from auth — reused unchanged by `vehicle` and
`servicecatalog` for their own JWT-protected routes — and CPF/CNPJ validation
(`shared/document`) and the environment config loader (`shared/config`) from Customer
Management. `vehicle` deliberately does **not** add a third shared package for its own
license-plate validation (`vehicle/plate.go` stays feature-local — see
`specs/vehicle-management/design.md` §1.2): unlike CPF/CNPJ, a license plate isn't a
cross-feature concept, so it doesn't meet the "genuinely generic" bar `CLAUDE.md` §9.3 sets
for `shared/`. **Both `auth` and `customer` each introduced their own JSON error-envelope
package** (`shared/httpx` from auth, `shared/apierror` from Customer Management) — this is
flagged, not resolved, in §8 below; it is a real duplication surfaced by merging the two
branches, not a design decision to imitate. `vehicle` and `servicecatalog` both reuse
`shared/apierror` (the feature each most resembles structurally), not a third envelope;
`servicecatalog` also reuses `httpx.JSON` as its success-response writer.

Communication is real across all four features: `main.go` builds the shared pool and JWT
manager, then wires `auth.NewHandler(...)` (routes: login public, `/me` behind
`middleware.RequireAuth`), `customer.RegisterRoutes(...)` (all six routes still public — see
§10, decision 16), `vehicle.RegisterRoutes(...)` (all seven routes wrapped in the same
`requireAuth` middleware auth already built — see §10, decision 17), and the five
`servicecatalog` routes (also wrapped in `requireAuth`) onto one `*http.ServeMux`. `vehicle`
needs to check, at vehicle creation, that a referenced customer exists and is `ACTIVE` — it
does this through a small `CustomerLookup` interface it declares itself (mirroring how
`auth.Service` depends on `UserFinder`), implemented by an adapter `main.go` builds around
the already-constructed `*customer.CustomerService` — so `vehicle` never imports
`internal/features/customer` directly, preserving "no feature imports another feature" (§5
below) even though this is the first case where one feature's business logic genuinely
depends on another's current state.

## 2. Main components

| Component | Path | State |
| --- | --- | --- |
| HTTP entrypoint | `cmd/api/main.go` | Implemented — loads config (`DATABASE_URL`, `JWT_SECRET`, `JWT_TTL`, `PORT`), opens the shared Postgres pool, wires `auth`, `customer`, `vehicle`, and `servicecatalog`, registers `/health`, the public/protected auth routes, the customer routes, the vehicle routes, and the five catalog routes, starts the server. |
| Admin bootstrap command | `cmd/bootstrap-admin/` | Implemented (FP-33): a second entrypoint, shipped in the API image as `/bootstrap-admin`. Loads `config.LoadAdminBootstrap` (`DATABASE_URL`, `ADMIN_EMAIL`, `ADMIN_PASSWORD`, optional `ADMIN_NAME`), opens the shared pool, calls `auth.BootstrapAdmin` (`internal/features/auth/bootstrap.go`: validation + in-process bcrypt + `Repository.CreateIfAbsent`, idempotent), logs only the outcome. See `specs/database-migrations/` design 7. |
| `auth` feature | `internal/features/auth/` | Implemented — `handler.go` (HTTP), `service.go` (login/lookup logic), `repository.go` (pgx queries), `model.go` (`User`). Unit-tested (`handler_test.go`, `service_test.go`). See `specs/auth/`. |
| `customer` feature | `internal/features/customer/` | Implemented — model, DTOs, Postgres repository, service, HTTP handlers for all 6 endpoints. See `specs/customer-management/`. |
| `vehicle` feature | `internal/features/vehicle/` | Implemented — model, plate validation, DTOs, Postgres repository, service, HTTP handlers for all 7 endpoints, every route JWT-protected. See `specs/vehicle-management/`. |
| `servicecatalog` feature | `internal/features/service-catalog/` | Implemented — `handler.go` (five REST endpoints), `service.go` (`Catalog`: catalog business rules), `repository.go` (pgx queries over `services`), `model.go` (`Service`). Unit-tested (`handler_test.go`, `service_test.go`). See `specs/service-catalog/`. |
| `user` feature | `internal/features/user/` | Not implemented — only `doc.go` declaring the package (placeholder for a future feature; unrelated to auth's `users` table). |
| `features` package (root) | `internal/features/doc.go` | Not implemented — only a package comment. |
| Shared: `database` | `internal/shared/database/` | Implemented — `NewPool` builds and pings a `pgxpool.Pool` from a `postgres://` URL. Used by every feature's repositories. Also the Postgres adapter for money (2026-10-20): `NumericFromCents`/`CentsFromNumeric`/`ScanCents` convert `money.Cents` to and from NUMERIC(12,2) without float64. (Consolidated from two independent implementations, `NewPool` and `Connect`, that each branch introduced — see §10.) |
| Shared: `token` | `internal/shared/token/` | Implemented — `Manager` issues and verifies HS256 JWTs (`golang-jwt/jwt/v5`). Since Phase 3 (ADR-001, `specs/cpf-authentication/`) every token carries `role` (`admin` \| `customer`); `Verify` requires `exp` and a known role and returns `Claims{Subject, Role}`. The API only issues `admin` tokens; `customer` tokens come from the `automotive-workshop-lambda-auth` repository with the same `JWT_SECRET`. Unit-tested (`token_test.go`), including alg-confusion regression coverage. |
| Shared: `middleware` | `internal/shared/middleware/` | Implemented — `RequireAuth` extracts and verifies the `Authorization: Bearer` header, injects the subject and role into the request context, or responds 401; `RequireRole`/`RequireAuthWithRole` answer 403 (`httpx`, code `FORBIDDEN`) for a valid token with the wrong role. `cmd/api` wraps admin routes with `RequireAuthWithRole(tokens, RoleAdmin)` and `/api/v1/customer/me*` with `RoleCustomer`. Unit-tested (`auth_test.go`). |
| Shared: `observability` | `internal/shared/observability/` | Implemented (Phase 3, `specs/observability/`) — JSON `slog` logger whose records carry `service`, `environment`, `correlation_id`, `trace_id`, `span_id`; `HTTPMiddleware` (correlation id in/out, one `http.request` log per request with route/status/duration, span renamed to `METHOD /route`); OpenTelemetry tracing over OTLP/HTTP (`SetupTracing`, off without `OTEL_EXPORTER_OTLP_ENDPOINT`; `WrapHandler` = `otelhttp`); `ReadinessHandler` for `GET /ready` (DB ping, 200/503). |
| Shared: `apidocs` | `internal/shared/apidocs/` | Implemented (Phase 3, D17) — serves Swagger UI 5.33.1 at `GET /docs` (assets from jsDelivr with SRI, strict CSP, no inline script) and the spec at `GET /docs/openapi.yaml`, read once from `OPENAPI_SPEC_PATH` (the image ships `docs/api/openapi.yaml`). |
| Shared: `httpx` | `internal/shared/httpx/` | Implemented — `JSON`/`Error` helpers producing `{"error":{"code","message"}}`. `Error` is used by `auth` and `middleware`; `JSON` is also the success-response writer of `servicecatalog`. Unit-tested (`respond_test.go`). See §8 re: overlap with `apierror`. |
| Shared: `apierror` | `internal/shared/apierror/` | Implemented — the JSON error envelope and HTTP status mapping used by `customer`, `vehicle`, and `servicecatalog` (`{"error":{"code","message","details"?}}`). See §8 re: overlap with `httpx`. |
| Shared: `document` | `internal/shared/document/` | Implemented — CPF/CNPJ normalize/detect-type/validate (check-digit algorithm, no third-party library), including the alphanumeric CNPJ format. |
| Shared: `money` | `internal/shared/money/` | Implemented (2026-10-20, `specs/monetary-value-precision/`) - `Cents` (int64 cents), the type of every price and total in `servicecatalog`, `product` and `service-order`: exact JSON parse/format (same wire text as the old float64 fields; more than two decimal places or beyond NUMERIC(12,2) rejected, never rounded) and bounded `MulQuantity`/`Add`/`Sum`. Standard library only, so domain types holding it do not depend on pgx. Unit-tested (`money_test.go`). |
| Shared: `config` | `internal/shared/config/` | Implemented — reads `DATABASE_URL`, `JWT_SECRET`, `JWT_TTL`, `PORT` from the environment; `LoadLogging` reads `APP_ENV`/`LOG_LEVEL` before anything else, so even a configuration error is logged as JSON. |
| Handler/integration tests | `internal/handlers_test/` | Implemented — `auth_test.go`, `customer_test.go`, `vehicle_test.go`, and `service_catalog_test.go`, each driving real HTTP against a real Postgres, each independently skipping (not failing) without `DATABASE_URL`/a reachable database. |
| Database schema | `docs/data-model/schema.sql` | Implemented as plain SQL; consumed by every feature's repository (`users` table for auth, `customers` table — with its `document_type`/`status` columns/enums — for Customer Management, `vehicles` table — with its new `status` column/enum — for Vehicle Management, `services` — with the `active` flag and `GENERATED BY DEFAULT` code added by the catalog — for the service catalog). |
| Schema migrations | `migrations/`, `scripts/migrate.sh` | Implemented (FP-33): `golang-migrate` `v4.20.1` run from its container image (not a Go dependency). `0001_init` is the Fase 1 baseline with a guard against existing schemas; later files are incremental. Applied by the Compose `migrate` service, CI (`coverage` job), and the Kubernetes migration Job (FP-34); `scripts/migrate.sh baseline` adopts an existing database after a backup and a schema-equivalence proof. See `specs/database-migrations/`. |
| Sample data | `docs/data-model/seed.sql` | Implemented as plain SQL; applied by the Compose `seed` service after the migrations (local and CI test databases only, never a deployed environment). Includes one seeded administrative user (bcrypt-hashed via pgcrypto `crypt()`), four sample customers, five sample vehicles (one `INACTIVE`, owned by the one `INACTIVE` customer), and six sample services (one deliberately inactive). |
| Domain model | `docs/data-model/entities.md` | Domain documentation for all entities, now including `User` and the `Service.active` field. `Customer`, `Vehicle`, `User`, and `Service` are the only entities with a corresponding Go implementation. |
| API documentation | `docs/api/openapi.yaml` | Implemented for the Customer Management and Vehicle Management endpoints (schemas, pagination, error envelope, `bearerAuth` security scheme for Vehicle Management). The auth and service catalog endpoints are not documented here — `specs/auth/requirements.md` and `specs/service-catalog/requirements.md` both scoped RNF10 out as a separate future feature. |
| Local environment | `docker-compose.yml`, `Dockerfile`, `.dockerignore`, `scripts/smoke.sh` | Implemented — orchestrates `db` (Postgres), the one-shot `migrate` and `seed` (FP-33), `api`, `adminer`, `swagger-ui` and `n8n` (FP-30); `api` requires `JWT_SECRET`, `EXTERNAL_NOTIFICATION_SECRET` and `EXTERNAL_STATUS_UPDATE_SECRET` (fails fast via compose variable substitution if unset). Since FP-32 (2026-10-19, `specs/containerization/`) the image runs on `alpine:3.24` as non-root UID/GID `10001` with a `HEALTHCHECK` on `/health`, built from an allowlist `.dockerignore`; helper images are pinned; `make smoke` checks health, login and an authenticated service-order opening/query. |
| Infrastructure as code | — (removed in Phase 3, D14) | **Removed** from this repository (history at `4a76d16`); the cloud infrastructure lives in `automotive-workshop-infra-k8s` (VPC, EKS, namespaces, metrics-server, app secrets, API Gateway/NLB, New Relic) and `automotive-workshop-infra-db` (RDS PostgreSQL 16) — `specs/cloud-deployment/`. What it was: implemented (FP-35, 2026-10-25, `specs/infrastructure-provisioning/`): one Terraform root, local backend, creating a single-node `kind` cluster, `metrics-server` (Helm) and the `automotive-workshop` namespace (Pod Security `restricted`), plus Postgres 16 as a `StatefulSet` `postgres` with a PVC and a headless `Service`. Outputs `kubeconfig_path` and `postgres_database_url_template` feed the deploy (FP-36 contract). Tooling only - Terraform, `kind` and `kubectl` are not Go dependencies. |
| Kubernetes manifests | `k8s/`, `scripts/k8s-evidence.sh` | Implemented (FP-34, 2026-10-25, `specs/kubernetes-deployment/`): the API `Deployment` (no `replicas` - owned by the HPA; restricted security context; startup/liveness on `/health`, readiness on `/ready` since Phase 3), `NodePort` `Service` (Phase 3: 30080 homologação / 30081 produção, the NLB target), `ConfigMap`, `autoscaling/v2` HPA (2-8, CPU 70 % / memory 80 %), the migration and `/bootstrap-admin` `Job`s, a `Secret` key template (never applied) and an in-cluster load generator. Applied in order by the deploy, never wholesale; `scripts/k8s-evidence.sh` records HPA scaling and pod recovery (the database-persistence check left with the in-cluster Postgres in Phase 3). |
| IaC validation | `.github/workflows/iac.yml`, `scripts/iac-validate.sh` | Implemented (FP-34; Terraform part removed in Phase 3): the `homologacao` and `producao` renders of `/k8s` produced by `scripts/deploy.sh check` (kustomize image tag + digest, namespace, NodePort, `APP_ENV`, `Job` name suffix) validated with `kubeconform -strict` (Kubernetes 1.35), repository rules, and `shellcheck` on the deploy scripts. Separate from `ci.yml`. |
| CI/CD | `.github/workflows/ci.yml`, `scripts/deploy.sh`, `scripts/deploy-smoke.sh` | Implemented. Every push/PR: `build` (build/vet/test), `coverage` (Postgres built by the migrations + seed, RNF06 gate), `migrations` (`scripts/migrate.sh verify`), `security` (`govulncheck`, `gosec`) and `image` (build, no push). Since Phase 3 (`specs/cloud-deployment/`), a push to `develop` or `main` (or a manual run) adds `publish` (GHCR, `name:<sha>@<digest>`) and, only when the repository variable `CLOUD_DEPLOY_ENABLED` is `true`, `deploy` to the branch's persistent EKS environment (`develop` → `homologacao`, `main` → `producao`, GitHub Environments with the AWS Academy credentials): kubeconfig, secrets from Secrets Manager, the migration `Job` (must complete before anything is rolled out), the `/bootstrap-admin` `Job`, the `/k8s` rollout, an authenticated smoke test (`/health`, `/ready`, `/docs/openapi.yaml`, login, protected route) and sanitized evidence — no Terraform, no destroy. Until then a `deploy-skipped` job records it. See `specs/ci-cd-pipeline/` and `specs/cloud-deployment/`. |

## 3. Responsibilities

- **`cmd/api/main.go`**: the process's single entrypoint. Loads config
  (`internal/shared/config`), opens the shared Postgres pool (`internal/shared/database`),
  builds the JWT token manager and both features' repositories/services, builds one
  `*http.ServeMux`, registers `/health` inline, registers auth's public/protected routes,
  and delegates every `/api/v1/customers*` route to `customer.RegisterRoutes`. It stays
  thin — no business logic, request parsing, or data access lives in `main.go` itself, per
  `CLAUDE.md` §9.4.
- **`internal/features/auth/`**:
  - `handler.go` — decodes/validates HTTP input, translates service errors to the HTTP
    error envelope (`httpx`), never logs credentials or tokens.
  - `service.go` — `Login` (credential check + token issuance) and `UserByID` (identity
    lookup for `/me`); depends only on the `UserFinder`/`TokenIssuer` interfaces it
    declares, not on concrete `shared` types, so it stays unit-testable with fakes.
  - `repository.go` — parameterized `pgx` queries against `users`; maps "no rows" to
    `ErrUserNotFound`.
  - `model.go` — the `User` struct mirroring the `users` table / `docs/data-model/entities.md`.
- **`internal/features/customer/`**: (see `specs/customer-management/design.md` §1.1 for
  the full rationale for this file layout)
  - `handler.go` — HTTP layer: request parsing/validation, DTO ⇄ domain conversion, status
    code mapping (`apierror`). Depends on `service.go`.
  - `service.go` — one method per use case, orchestrates domain + repository. Depends on
    the `CustomerRepository` interface (not the concrete Postgres type).
  - `repository.go` — the `CustomerRepository` interface and its `pgx`-backed
    implementation. Depends on `model.go` and `internal/shared/document`.
  - `model.go` — the `Customer` aggregate and its invariants (always starts `ACTIVE`,
    document only settable through validated construction, no `Activate` method).
  - `dto.go` — HTTP request/response shapes, independent of the domain type.
- **`internal/features/vehicle/`**: (see `specs/vehicle-management/design.md` §1.1 for the
  full rationale — same file layout as `customer`, plus `plate.go`)
  - `handler.go`/`httpsupport.go` — HTTP layer: request parsing/validation, DTO ⇄ domain
    conversion, status code mapping (`apierror`, reused from `customer`, not a third
    envelope). Every route is wrapped in the `requireAuth` middleware `main.go` passes in
    (RNF02). Depends on `service.go`.
  - `service.go` — one method per use case, orchestrates domain + repository +
    `CustomerLookup`. Depends on the `VehicleRepository` interface (not the concrete
    Postgres type) and the `CustomerLookup` interface it declares itself (satisfied by an
    adapter `main.go` builds around `*customer.CustomerService` — see §1 above).
  - `repository.go` — the `VehicleRepository` interface and its `pgx`-backed implementation.
    Depends only on `model.go` — no dependency on `internal/shared/document` or any
    `customer` type.
  - `model.go` — the `Vehicle` aggregate and its invariants (always starts `ACTIVE`, plate
    only settable through validated construction, year re-validated on every update, no
    `Activate` method).
  - `plate.go` — license-plate `Normalize`/`Validate` (legacy + Mercosul formats), feature-
    local rather than `internal/shared/` (§1 above).
  - `dto.go` — HTTP request/response shapes, independent of the domain type; the update
    request type has no field for license plate or customer id — both are immutable after
    creation, enforced by the type itself, not just handler logic.
- **`internal/features/service-catalog/`**: same layer split as `auth`.
  - `handler.go` — decodes/validates HTTP input (JSON body, `{id}` UUID, `active` query
    param), maps business errors to 400/404/409/500 through `httpx`, never returns an
    internal error text.
  - `service.go` — `Catalog`, the catalog's business rules (required name, non-negative
    price, positive estimated time and code, non-empty update); depends only on the `Store`
    interface it declares, so it is unit-testable with a fake.
  - `repository.go` — parameterized `pgx` queries against `services`, including the
    caller-supplied-or-generated `code` on insert and the `23505` → `ErrCodeAlreadyExists`
    mapping.
  - `model.go` — the `Service` struct mirroring the `services` table / `docs/data-model/entities.md`.
- **`internal/features/user/`**: intended responsibility unchanged (folder convention +
  package comment) — still no concrete implementation.
- **`internal/shared/`**: genuinely cross-cutting code only (`CLAUDE.md` §9.3), each
  subpackage imported only by the feature(s) that need it and by `main.go`: `database`
  (every feature), `token`/`middleware` (auth, plus `middleware` for the vehicle and catalog
  routes), `httpx` (auth's error envelope, plus its `JSON` writer used by the service
  catalog's success responses),
  `document`/`config`/`apierror` (customer's CPF/CNPJ validation, config loading, and error
  envelope respectively — `apierror` also reused by `vehicle` and `servicecatalog`).
- Responsibility split within a feature (handler = HTTP concerns and error mapping, service
  = business rules against interfaces/repository, repository = SQL, model = data shape) is
  now observable in the implemented features and is expected of future ones too.

## 4. Flow of the main operations

```
GET /health → inline handler in main.go → json.Encode({"status":"ok"}) → HTTP response

POST /api/v1/auth/login
  → auth.Handler.Login: decode/validate JSON body (400 on malformed/missing fields)
  → auth.Service.Login(email, password)
      → Repository.FindByEmail (pgx, parameterized query on users)
      → bcrypt.CompareHashAndPassword (unknown email OR wrong password → single
        ErrInvalidCredentials, so the client cannot distinguish them — BR4)
      → token.Manager.Generate (HS256 JWT, sub=user id, exp=now+TTL)
  → 200 {"access_token", "token_type", "expires_in"}  |  401 generic envelope on
    ErrInvalidCredentials  |  500 on unexpected error (DB/signing failure)

GET /api/v1/auth/me
  → middleware.RequireAuth: extract "Authorization: Bearer <token>", token.Manager.Verify
    (rejects missing header, bad signature, wrong alg, and expired tokens) → 401 on failure,
    otherwise injects the user id into the request context
  → auth.Handler.Me → auth.Service.UserByID → Repository.FindByID
  → 200 {"id","code","name","email"} (no password hash)  |  401 if the user no longer
    exists  |  500 on unexpected error

POST/GET/PATCH/DELETE /api/v1/customers... (currently unauthenticated — see §10 decision 16)
  → customer.handler (parses/validates request, maps errors to apierror's envelope)
  → customer.CustomerService (business rules: starts ACTIVE, no reactivation, partial update, ...)
  → customer.CustomerRepository → pgx → Postgres `customers` table
  → customer.handler (DTO response) → HTTP response

POST/GET/PATCH/DELETE /api/v1/vehicles... (every route requires a valid JWT — §10 decision 17)
  → middleware.RequireAuth (same check as GET /api/v1/auth/me) → 401 on missing/invalid/
    expired token, otherwise proceeds
  → vehicle.handler (parses/validates request, maps errors to apierror's envelope)
  → vehicle.VehicleService
      → on Create: CustomerLookup.IsActiveCustomer (→ 404 CUSTOMER_NOT_FOUND if the
        customer doesn't exist, 409 CUSTOMER_INACTIVE if it exists but isn't ACTIVE) →
        NewVehicle (normalizes/validates the plate, validates the year range) →
        ExistsByPlate pre-check (→ 409 DUPLICATE_LICENSE_PLATE) → Create
      → other use cases: business rules (starts ACTIVE, no reactivation, PATCH limited to
        brand/model/year/color, plate/customerId immutable, ...)
  → vehicle.VehicleRepository → pgx → Postgres `vehicles` table (unique-violation on
    `ux_vehicles_license_plate` also mapped to DUPLICATE_LICENSE_PLATE, catching a
    concurrent-request race the pre-check alone can't)
  → vehicle.handler (DTO response) → HTTP response

POST /api/v1/services  (and GET/PATCH/DELETE on the same prefix)
  → middleware.RequireAuth (401 when the token is missing/invalid/expired)
  → servicecatalog.Handler: decode body / validate {id} as UUID / parse ?active
  → servicecatalog.Catalog: business rules (name required, price >= 0, estimated time > 0,
    code > 0 when supplied, at least one field on update)
  → Repository: parameterized SQL on services; unique violation (23505) →
    ErrCodeAlreadyExists, no rows → ErrServiceNotFound
  → 201/200/204 on success  |  400 INVALID_REQUEST  |  404 SERVICE_NOT_FOUND  |
    409 CODE_ALREADY_EXISTS  |  500 generic envelope
```

DELETE on the catalog is a **logical deletion**: it sets `services.active = false` and never
removes the row, so history stays intact.

The flows of product, service orders and quotes are not detailed in this section. They are
implemented: the service order status flow
(`RECEIVED → IN_DIAGNOSIS → AWAITING_APPROVAL → IN_PROGRESS → COMPLETED → DELIVERED`)
lives in `internal/features/service-order/domain/`, its use cases in `usecase/`, and each
flow is specified in its own folder (`specs/service-order-opening/`,
`specs/service-order-quote-decision/`, `specs/service-order-status-update/`,
`specs/service-order-stock-usage/`, `specs/product-management/`, …). The invariants this
section used to list as future (opening a service order rejects an `INACTIVE` customer —
`specs/customer-management/requirements.md` §7.1 — or an `INACTIVE` vehicle —
`specs/vehicle-management/requirements.md` §7.1) are enforced by service order opening.

## 5. Communication between components

Both implemented features follow the convention declared in [CLAUDE.md](../CLAUDE.md) §9:

- **Within a feature**: `handler.go` → `service.go` → `repository.go`. `auth`'s `Service`
  depends on the `UserFinder`/`TokenIssuer` interfaces it defines itself (not on
  `*Repository`/`*token.Manager` directly), which is what lets its tests use fakes instead
  of a real database/signer. `customer`'s `service.go` similarly depends only on the
  `CustomerRepository` interface, not the concrete Postgres type. `vehicle`'s `service.go`
  depends on both the `VehicleRepository` interface and the `CustomerLookup` interface (see
  below), never a concrete type, and `servicecatalog`'s `Catalog` depends only on the
  `Store` interface it declares.
- **Between a feature and shared code**: `auth` imports
  `internal/shared/{database,token,httpx,middleware}`; `customer` imports
  `internal/shared/{database,document,config,apierror}`; `vehicle` imports
  `internal/shared/{database,apierror}` only — no `middleware` import (the `requireAuth`
  middleware value is passed into `vehicle.RegisterRoutes` by `main.go` instead, so
  `vehicle` never needs to import `internal/shared/middleware` or hold a `token.Manager`
  itself) and no new shared package for plate validation (§1 above); `servicecatalog`
  imports `internal/shared/httpx` (and is likewise wrapped in `middleware` from `main.go`
  rather than importing it directly). `cmd/api/main.go` is the only place that imports every
  feature and wires their concrete dependencies together.
- **Between features**: no feature imports another feature's package directly — `auth`,
  `customer`, `vehicle`, and `servicecatalog` are fully independent Go packages of each
  other. `auth`, `customer`, and `servicecatalog` share nothing but
  `internal/shared/database`'s pool. `vehicle` is the first feature whose business logic
  genuinely depends on another feature's current state (BR1: a vehicle's customer must
  exist and be `ACTIVE`) — it resolves this via a `CustomerLookup` interface it declares
  itself (mirroring `auth.Service`'s `UserFinder` pattern), satisfied by a small adapter
  `main.go` builds around the already-constructed `*customer.CustomerService`.
  `internal/features/vehicle/` itself never imports `internal/features/customer/` — only
  `main.go`, which already imports every feature as the composition root, does.

## 6. Persistence

Implemented via `github.com/jackc/pgx/v5` (`pgxpool.Pool`), no ORM/query builder, one shared
pool for the whole process:

- **Driver**: `pgx/v5`, pinned in `go.mod` at `v5.7.4` (the newest release whose own `go`
  directive still allows Go 1.22 — see `specs/customer-management/design.md` §0). Plain
  parameterized SQL throughout.
- **Connection**: `internal/shared/database.NewPool(ctx, url)` opens a `pgxpool.Pool` and
  validates it with a `Ping`. Called once from `cmd/api/main.go` with `DATABASE_URL`; the
  pool is closed via `defer` on shutdown and shared by both features' repositories.
- **Schema**: created and evolved only by the versioned migrations in
  [migrations/](../migrations/) (golang-migrate, run outside the application: Compose
  `migrate` service, CI, Kubernetes Job), never by application code or by
  `docker-entrypoint-initdb.d`. [docs/data-model/schema.sql](../docs/data-model/schema.sql) is the human-readable
  reference of the resulting schema, checked against the migration chain in CI
  (`scripts/migrate.sh verify`). See `CLAUDE.md` section 14 and `specs/database-migrations/`.
  - `users` (auth): `id UUID`, `code BIGINT IDENTITY`, `name`, `email UNIQUE`,
    `password_hash`, `created_at`/`updated_at`.
  - `customers` (Customer Management): the pre-existing table plus two columns added by
    this feature, `document_type customer_document_type` and `status customer_status`
    (two new enums), directly in the `CREATE TABLE` — see
    `specs/customer-management/design.md` §3.1.
  - `vehicles` (Vehicle Management): the pre-existing table plus one column added by this
    feature, `status vehicle_status` (one new enum, mirroring `customer_status`), directly
    in the `CREATE TABLE` — see `specs/vehicle-management/design.md` §3.1. The pre-existing
    `customer_id UUID NOT NULL REFERENCES customers (id) ON DELETE RESTRICT` foreign key
    (present before this feature) guarantees the referenced customer *exists*; it cannot
    express "and is `ACTIVE`" (Postgres FKs don't see other columns) — that half of BR1 is
    the application-level `CustomerLookup` check (§1 above).
  - `services` (service catalog): the pre-existing table plus the `active BOOLEAN NOT NULL
    DEFAULT TRUE` column and `code` switched to `GENERATED BY DEFAULT AS IDENTITY`, so a
    registration may supply its own code — see `specs/service-catalog/design.md` §2.
- **Repository pattern**: one interface + implementation per feature (not a generic
  repository). `auth`'s `Repository` maps `pgx.ErrNoRows` to `ErrUserNotFound`.
  `customer`'s `CustomerRepository` maps `pgx.ErrNoRows` to `ErrNotFound`, and inspects
  `pgconn.PgError.ConstraintName` on a `23505` unique-violation to distinguish a duplicate
  `document` (`ux_customers_document`) from a duplicate `email`
  (`ux_customers_email` — a pre-existing invariant predating the feature, see
  `specs/customer-management/requirements.md` §3.4.1) rather than assuming it's always the
  document. `vehicle`'s `VehicleRepository` maps `pgx.ErrNoRows` to `ErrNotFound` and a
  `23505` violation on `ux_vehicles_license_plate` (a pre-existing index, predating this
  feature) to `ErrDuplicatePlate`, same two-layer defense (application pre-check +
  database-constraint mapping) as `customer`'s document uniqueness. `servicecatalog`'s
  `Repository` maps `pgx.ErrNoRows` to `ErrServiceNotFound` and a `23505` unique-violation to
  `ErrCodeAlreadyExists`.
- **Seed**: [docs/data-model/seed.sql](../docs/data-model/seed.sql) populates sample data (Compose `seed` service, local only): one
  administrative user (`admin@workshop.local`) with a bcrypt hash produced by pgcrypto's
  `crypt()` at insert time (plaintext dev-only password documented only in the seed file's
  SQL comment, never in Go code or logs), four sample customers with normalized CPF/CNPJ
  documents, five sample vehicles with normalized Mercosul-format plates (one `INACTIVE`,
  owned by the one `INACTIVE` sample customer — illustrating that inactivating a customer
  doesn't retroactively touch its pre-existing vehicles' own status), and six sample
  services (one deliberately inactive, so the catalog listing has both states).
- **Other entities** (`products`, `service_orders`, `quotes`,
  `service_order_history`, `audit_services`): schema exists in
  [docs/data-model/schema.sql](../docs/data-model/schema.sql) but still has no Go repository.

## 7. External integrations

One outbound integration exists: the quote-sent e-mail notification
([specs/service-order-email-notification/](service-order-email-notification/)).
`serviceorder.ResendQuoteNotifier` implements the `QuoteNotifier` port with a single HTTP call
to Resend's API (stdlib `net/http`, injected client with a 5s timeout, no SDK and no `go.mod`
entry). `cmd/api/wiring.go` (`buildQuoteNotifier`) picks it when `RESEND_API_KEY` is set and
falls back to `NoOpQuoteNotifier` otherwise. It runs synchronously after `SendQuote` commits,
is best-effort (failures are logged without PII and never affect the response) and has no
retry or outbox. Nothing else (message queues, SMS, payment gateways) is integrated.
**To be defined** should any other external integration be specified in the future.

## 8. Error handling

**Two error-envelope implementations currently coexist** — this is the most significant
open item this document surfaces, not a design decision to preserve:

- `internal/shared/httpx` (`JSON`/`Error`), used by `auth` and `middleware.RequireAuth`:
  `{"error": {"code", "message"}}`. Decided in `specs/auth/design.md` §4 ("Future features
  must reuse these helpers").
- `internal/shared/apierror` (`Write` + typed constructors), used by `customer` and
  `servicecatalog`: `{"error": {"code", "message", "details"?}}`. Decided in
  `specs/customer-management/design.md` §1.5 ("Future features should reuse
  `internal/shared/apierror`"); the service catalog adopted it on 2026-08-19 instead of
  keeping a second exception (`specs/service-catalog/design.md` §2).

Both specs independently claimed to set "the" project-wide convention, written in parallel
without either branch aware of the other. Both packages compile and work correctly today —
this is a documentation/consistency problem, not a build error — but it means a further
feature had no unambiguous shared error helper to reach for. `auth` is now the only feature
still on `httpx`; whether it migrates too is an explicit open decision (see §10 and
`CLAUDE.md` §17) — its 401/500 response bodies, and `middleware.RequireAuth`'s, would change
with it, so it was not done while merging the branches.

Per-feature error handling, as implemented today:
- `auth.Handler` maps `ErrInvalidCredentials` → 401, `ErrUserNotFound` → 401 (so a token
  for a deleted user behaves like "unauthenticated," not "not found" — avoids leaking
  account existence), any other error → 500 with a generic body (the underlying error is
  logged server-side only, checked to never contain a password/token/hash — BR5).
  `shared/middleware.RequireAuth` responds 401 via the same `httpx.Error` envelope for a
  missing/malformed `Authorization` header and for any token verification failure (bad
  signature, wrong algorithm, expired — all folded into one generic `ErrInvalidToken`
  before reaching the HTTP layer).
- `customer/handler.go`'s `writeServiceError` maps the feature's sentinel errors
  (`ErrNotFound`, `ErrDuplicateDocument`, `ErrDuplicateEmail`, `ErrInvalidDocument`) to
  `apierror`'s envelope; anything else becomes a generic `500` via `apierror.Internal`,
  never leaking internal error text to the client. HTTP status mapping: `400` for a
  malformed body or any validation failure (structural or business — **400 was chosen over
  422** for simplicity), `404` not found, `409` duplicate document/email.
- `vehicle/httpsupport.go`'s `writeServiceError` follows the identical pattern, mapping
  `ErrNotFound` → `404 NOT_FOUND`, `ErrCustomerNotFound` → `404 CUSTOMER_NOT_FOUND` (a
  distinct code from the vehicle's own not-found, same reasoning as splitting
  `DUPLICATE_DOCUMENT`/`DUPLICATE_EMAIL`), `ErrCustomerInactive` → `409 CUSTOMER_INACTIVE`
  (a state conflict, not a malformed request — kept `409`, not `400`, on purpose),
  `ErrDuplicatePlate` → `409 DUPLICATE_LICENSE_PLATE`, `ErrInvalidPlate`/`ErrInvalidYear` →
  `400 VALIDATION_ERROR`. `CUSTOMER_NOT_FOUND` is built from `apierror.Error`'s exported
  fields directly rather than `apierror.NotFound(...)`, since that constructor hardcodes its
  code to `"NOT_FOUND"` — this required no change to the shared `apierror` package itself.
- `servicecatalog.Handler`'s `fail` helper maps `ValidationError` (via `errors.As`) to
  `apierror.Validation` (400 `VALIDATION_ERROR`, naming the offending field in `details`),
  `ErrServiceNotFound` → `apierror.NotFound` (404), `ErrCodeAlreadyExists` →
  `apierror.Conflict` (409 `CODE_ALREADY_EXISTS`), a body that is not JSON or a non-UUID
  `{id}` → `apierror.BadRequest` (400 `INVALID_BODY`), anything else →
  `apierror.Internal` (500) with the cause logged only.
- There is no centralized error-handling middleware in any feature; each handler performs
  its own `errors.Is`/`errors.As` mapping. Whether a shared error-mapping helper is worth
  extracting (on top of resolving the envelope duplication above) is **to be defined**.
- **Startup fatal errors**: `main.go` uses `log.Fatal`/`log.Fatalf` for missing required
  configuration (`DATABASE_URL`, `JWT_SECRET`, malformed `JWT_TTL`), database connection
  failure, and `http.ListenAndServe` failure.

## 9. Testing strategy

All four implemented features follow the convention in [CLAUDE.md](../CLAUDE.md) §11 —
tests alongside the code, integration tests in `internal/handlers_test/`, each independently
skipping without `DATABASE_URL` — but differ, deliberately, on test library choice:

- **auth**: stdlib `testing` only (no test library adopted — considered and explicitly
  declined, `specs/auth/design.md` §9). Hand-written fakes satisfy the service's own small
  interfaces (`UserFinder`, `TokenIssuer`, `TokenVerifier`) — no mocking library.
  - Unit: `internal/features/auth/service_test.go` (login logic against fakes),
    `internal/features/auth/handler_test.go` (HTTP layer via `httptest`, including 500 and
    400 paths), `internal/shared/token/token_test.go` (generate/verify round trip, expired/
    wrong-secret/wrong-algorithm rejection — alg-confusion regression coverage),
    `internal/shared/middleware/auth_test.go`, `internal/shared/httpx/respond_test.go`.
  - Integration: `internal/handlers_test/auth_test.go` — login success/failure (AC1, AC2,
    BR4), `/me` without/with invalid/with valid token (AC3, AC4).
- **customer**: stdlib `testing` + `testify` (`require`/`assert`), adopted deliberately
  (`specs/customer-management/requirements.md` §8).
  - Unit: `internal/shared/document/*_test.go` (CPF/CNPJ table-driven cases, including the
    alphanumeric CNPJ format), `internal/features/customer/{model,service}_test.go` against
    a hand-written in-memory `fakeRepository` — no mocking framework either.
  - Integration: `internal/handlers_test/customer_test.go` — full CRUD flow, invalid CPF/
    CNPJ, duplicate document/email (create and update), pagination, logical-deactivation-
    not-physical-delete, and a test proving the database unique constraint (not just the
    application pre-check) catches a simulated race condition.
- **vehicle**: stdlib `testing` + `testify`, following `customer`'s choice (the feature it
  most resembles, per `specs/vehicle-management/requirements.md` §8's application of
  `customer-management`'s "reuse what the closest feature already uses" logic).
  - Unit: `internal/features/vehicle/plate_test.go` (legacy/Mercosul table-driven cases),
    `internal/features/vehicle/{model,service}_test.go` against a hand-written in-memory
    `fakeRepository` and `fakeCustomerLookup` — no mocking framework.
  - Integration: `internal/handlers_test/vehicle_test.go` — every route asserted `401`
    without a bearer token, full CRUD flow, invalid plate (both formats rejected), year out
    of range, duplicate plate (create), customer not found (404)/inactive (409) on create,
    pagination on both list endpoints, logical-deactivation-not-physical-delete, and the
    same database-unique-constraint-catches-a-race test `customer_test.go` has for its own
    uniqueness rule.
- **servicecatalog**: stdlib `testing` only, with a hand-written in-memory fake satisfying
  the `Store` interface the business layer declares — no test library, following the auth
  slice it extends.
  - Unit: `internal/features/service-catalog/service_test.go` (required name, negative
    price, invalid estimated time/code, empty update, duplicate code, logical deletion),
    `internal/features/service-catalog/handler_test.go` (the five endpoints via `httptest`
    on the same route patterns as `main.go`, including the 400/404/409 paths and a 500 path
    asserted not to leak the underlying error text).
  - Integration: `internal/handlers_test/service_catalog_test.go` — creation with and
    without a caller-supplied code (AC1), duplicate code (AC2), invalid price/estimated
    time (AC3/AC4), active vs. inactive listing (AC5), update persistence (AC6), logical
    deletion asserted at the row level (AC7), and 401 on every route without a valid token
    (AC8). Rows created by the tests are removed in `t.Cleanup`, since a logical deletion
    would otherwise leave them behind.
- **Coverage targets**: none set numerically for any feature — "every new feature needs
  tests" (`CLAUDE.md` §11), not a percentage gate.
- CI ([.github/workflows/ci.yml](../.github/workflows/ci.yml)) runs `go build/vet/test
  ./...` in the `build` job, and the integration tests against a real Postgres (built by the
  migrations + seed) in the `coverage` job; the deploy pipeline's own checks are operational
  (`specs/ci-cd-pipeline/design.md` §12).

## 10. Identified architectural decisions

Decisions that **are actually observable** in the repository's code/configuration, with
their source:

1. **Organization by feature (vertical slice)**, not by global technical layer — declared
   in [README.md](../README.md) ("Vertical Slice (Feature-based)") and implemented in
   `internal/features/auth/`, `internal/features/customer/`, and
   `internal/features/service-catalog/`.
2. **Plain Go stdlib for HTTP**, no framework/router — Go 1.22+'s method-aware
   `http.ServeMux` patterns are used directly by every feature; confirmed sufficient at the
   current route count.
3. **PostgreSQL as the database**, with a schema-first design in plain SQL
   ([docs/data-model/schema.sql](../docs/data-model/schema.sql)), accessed via `pgx v5` (no ORM), one shared
   connection pool for the whole process.
4. **UUID technical key + `code` sequential identifier** as the pattern on every registry
   table (`users`, `customers`, and every other table) — documented in the header of
   `docs/data-model/schema.sql`.
5. **Status/type enums as native Postgres `ENUM`**, not `CHECK` — rationale recorded in
   `docs/data-model/schema.sql` itself; `customer_document_type` and `customer_status` follow the same
   pattern.
6. **Containerized local environment** via Docker Compose with three services (`db`,
   `adminer`, `api`) — [docker-compose.yml](../docker-compose.yml); `api` now requires
   `JWT_SECRET` to start.
7. **Minimum CI gate**: every change goes through `go build ./...`, `go vet ./...`, and
   `go test ./...` on GitHub Actions on every push/PR.
8. **Domain identifiers in English**, consistently between `docs/data-model/entities.md` and
   `docs/data-model/schema.sql` — with no exception since 2026-08-26, when `ServiceOrder.status`'s
   enum values were renamed from Portuguese to English (`RECEBIDA` -> `RECEIVED`,
   `EM_DIAGNOSTICO` -> `IN_DIAGNOSIS`, `AGUARDANDO_APROVACAO` -> `AWAITING_APPROVAL`,
   `EM_EXECUCAO` -> `IN_PROGRESS`, `FINALIZADA` -> `COMPLETED`, `ENTREGUE` ->
   `DELIVERED`, `CANCELADA` -> `CANCELED`); until then they were the one deliberate
   carve-out. Customer Management's own new fields (`documentType`, `status`) and its routes (`/customers`, not
   `/clientes`) deliberately follow this English convention even though the task that
   originated the feature was written in Portuguese — see
   `specs/customer-management/requirements.md` §5.
9. **`pgx/v5` (pgxpool) as the PostgreSQL driver**, plain parameterized SQL, no ORM/query
   builder — decided independently by both `specs/auth/design.md` §2 and
   `specs/customer-management/requirements.md` §8; versions reconciled to `v5.7.4` when the
   branches merged (Go 1.22 compatibility constraint — see `specs/customer-management/design.md` §0).
10. **JWT (HS256) via `golang-jwt/jwt/v5` for authentication** (RNF02), secret from
    `JWT_SECRET` (never versioned, BR2), every token carries an expiration (BR3) — decided
    in `specs/auth/design.md` §5, implemented in `internal/shared/token`.
11. **Password hashing with bcrypt** (`golang.org/x/crypto/bcrypt`), passwords never stored
    or logged in plain text (BR1, BR5) — implemented in `internal/features/auth/service.go`
    and `docs/data-model/seed.sql`.
12. **`testify` as the Customer Management feature's test assertion library**, added
    deliberately after explicit alignment (`specs/customer-management/requirements.md` §8);
    the auth feature deliberately did not adopt a test library (`specs/auth/design.md` §9).
    Both stand as valid per-feature choices — see `CLAUDE.md` §11.
13. **Explicit public-route allowlist** (FR6, from auth): routes not listed as public in
    `cmd/api/main.go` should be registered wrapped in `middleware.RequireAuth`. Today only
    `/health` and `POST /api/v1/auth/login` are public by that rule's original intent; the
    six Customer Management routes are, in practice, also currently unwrapped/public — see
    decision 16 below for why that's flagged rather than silently corrected.
14. **No role/permission model in the MVP** — a valid token is sufficient to reach any
    protected route; there is no 403 path, by explicit scope cut recorded in
    `specs/auth/requirements.md`.
15. **Two JSON error envelopes still coexist** (`shared/httpx` and `shared/apierror`) —
    see §8. Not a decision so much as an unresolved merge outcome; recorded here so it
    isn't mistaken for an intentional dual-envelope design. Narrowed on 2026-08-19: the
    service catalog adopted `apierror`, so `auth` (and `middleware.RequireAuth`) is the
    only remaining `httpx` user.
16. **The Customer Management routes are not wrapped in `middleware.RequireAuth`.** This
    technically diverges from decision 13's stated convention. It is left this way
    deliberately for now — `specs/customer-management/requirements.md` was written and
    approved before the auth feature existed, explicitly scoped JWT out
    ("implemented unauthenticated... a dedicated Security feature... will add JWT
    authentication/authorization... applied on top of the existing routes"), and wrapping
    the routes now would be a behavioral change (breaking any unauthenticated client/test
    already exercising them) made silently during a branch merge, which `CLAUDE.md` §17
    explicitly prohibits. Whether/when to wrap them is an open decision, not a bug.
17. **All seven Vehicle Management routes are wrapped in `middleware.RequireAuth`**, unlike
    Customer Management. This is not an inconsistency to reconcile: Vehicle Management's own
    requirements (RNF02, "todas as rotas administrativas exigem JWT") explicitly demand it,
    unlike Customer Management's requirements, which explicitly deferred JWT to a future
    Security feature (decision 16). `vehicle.RegisterRoutes` takes the same
    `middleware.RequireAuth(tokens)` value already built for auth's `/me` route as a plain
    `func(http.Handler) http.Handler` parameter — no new middleware/JWT code, and `vehicle`
    itself never imports `internal/shared/middleware`. This does not retroactively wrap the
    Customer Management routes; decision 16 remains open on its own.
18. **The customer-scoped vehicle listing lives at `GET /api/v1/vehicles/customer/{customerId}`,
    not the originally-specified `GET /api/v1/customers/{customerId}/vehicles`.** Discovered
    during implementation (the process panics at startup, not caught by `go build`/`go vet`/
    `go test`): Go 1.22's `http.ServeMux` requires that any two patterns matching an
    overlapping path set have one strictly more specific than the other, and
    `/api/v1/customers/{customerId}/vehicles` is genuinely ambiguous against customer's own
    pre-existing `GET /api/v1/customers/document/{document}` — both would match
    `/api/v1/customers/document/vehicles`. The fix keeps the route inside `vehicle`'s own
    `/api/v1/vehicles/` path prefix (mirroring the already-working
    `GET /api/v1/vehicles/plate/{plate}`), so it can never collide with a route any other
    feature registers, without touching customer's already-shipped route. See
    `specs/vehicle-management/design.md` §1.5 for the full account. This is a reusable
    lesson for any future feature that considers nesting a route under another feature's URL
    prefix: verify the actual `*http.ServeMux` registration succeeds (a real process start,
    not just `go build`/`go vet`/`go test`), don't assume path-string composition is
    automatically conflict-free.

19. **Caller-supplied but optional `code` on the service catalog**: `services.code` is
    `GENERATED BY DEFAULT AS IDENTITY`, so a registration may carry its own code (rejected
    with 409 on collision) or omit it and let the database generate one — decided in
    `specs/service-catalog/design.md` §2 (D1). Every other table keeps
    `GENERATED ALWAYS`.
20. **Logical deletion in the service catalog**: `DELETE /api/v1/services/{id}` sets
    `active = false` and never removes the row, so quotes/service orders referencing it keep
    their history (D2). Customer Management reached the same conclusion independently for
    `customers.status`; whether it becomes a project-wide convention is **to be defined**.
21. **List responses use an `{"items": [...]}` envelope** in the service catalog (its
    listing has no pagination), while Customer Management's listing carries its own
    pagination shape — another consistency item for whoever unifies the response
    conventions.
22. **Clean Architecture inside the `service-order` slice; flat layout elsewhere is debt**
    (F2-US01, 2026-10-21, `specs/service-order-architecture-refactor/`). `service-order`
    is split into `domain/`, `usecase/` and `adapter/{postgres,httpapi,notifier}/`
    sub-packages inside its one feature folder, with ports declared by their consumer
    (`usecase/ports.go`) and the dependency rule enforced by `architecture_test.go`. The
    inventory of `auth`, `customer`, `vehicle`, `product`, `service-catalog` and
    `service-order-tracking` found no business-rule file importing infrastructure; the one
    file-level violation (the repository port of `customer`, `vehicle` and `product`
    declared in `repository.go`) was fixed by moving it to `service.go`. At package level
    those six modules still mix HTTP, SQL and rules, and the team explicitly scoped their
    layering out of F2-US01: it is technical debt, to be paid with the same recipe.
    **Rationale (recorded 2026-11-02):** vertical slices stay the top-level organization
    because they ease the planned migration of the API to microservices in the next phases
    of the course — each slice already owns its routes, rules and repository and imports no
    other feature, and cross-slice dependencies go through adapters in `cmd/api`, the exact
    seam where an in-process call becomes an HTTP call or a message. Full layering is
    applied where it pays off now (`service-order`, the core domain and owner of every
    Fase 2 API); each other module gets it when it is extracted. Known obstacle to
    extraction: slices share the database — `service-order` reads `customers`, `vehicles`,
    `products` and `services` and writes `stock_movements` through its own SQL.

23. **Phase 3: roles, observability and deployment to an existing cloud cluster**
    (2026-12, decisions D1–D21 in `docs/project/fase-3/plano.md` §6.4, RFC-001..004 and
    ADR-001..004 in `docs/architecture/`).
    - *Roles in the JWT* (ADR-001, `specs/cpf-authentication/`): `admin` for every
      pre-existing protected route, `customer` for `/api/v1/customer/me*`; 403 on the wrong
      role. Customer routes take the customer id from the token subject only — the profile is
      served by `customer.RegisterSelfRoutes`, the orders and quote decision by
      `service-order/adapter/httpapi.RegisterCustomerRoutes` through
      `usecase.Queries.ListForCustomer`/`GetDetailForCustomer`/`GetDetailByCodeForCustomer`
      and `Quotes.DecideQuoteForCustomer`, which answer "not found" for another customer's
      order. The customer login itself is a separate deployable (`automotive-workshop-lambda-auth`,
      D19) that shares only `JWT_SECRET` and the `customers` table with the API; it keeps
      its own copy of the CPF/CNPJ validation because `internal/` cannot be imported across
      modules.
    - *Observability* (RFC-004, `specs/observability/`): business signals are a usecase port
      (`usecase.Signals`, `signals.go`) implemented by `adapter/telemetry` (structured `slog`
      events), so `domain`/`usecase` stay free of logging/OTel imports
      (`architecture_test.go` lists `telemetry` as an adapter). HTTP-level failures on the
      external integration routes (quote decision webhook, n8n status update) and every 409/5xx
      are emitted by `adapter/httpapi/observe.go`, which reads the error envelope's `code`
      instead of changing `writeServiceError`. Dashboards and alerts are Terraform in
      `automotive-workshop-infra-k8s`.
    - *Deployment* (`specs/cloud-deployment/`, D7/D14): one EKS cluster and one RDS instance,
      environments separated by namespace, database, database user and secret prefix;
      `scripts/deploy.sh` deploys to an existing cluster and never provisions or destroys.
    - `cmd/api/main.go` handles `SIGINT`/`SIGTERM` with a 20 s graceful shutdown and flushes
      pending spans before exiting.

Any architectural decision outside this list (linter beyond `gofmt`/`go vet`, refresh
tokens, finer-grained permissions among administrators, a single error envelope) **has not
been made yet in code** and should be treated as **"To be defined"** until resolved by a
specification in `specs/<feature>/design.md`.
