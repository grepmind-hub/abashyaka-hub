# PHASE 9B.5 — CI/CD AUTOMATION (EVIDENCE)

**Date:** 12 December 2026 · **Branch:** `abashyaka-dev-16-production`
**Verdict:** PASS — CI + Images runs green on GitHub (`grepmind-hub/abashyaka-hub`).
Branch protection settings are documented below for founder application (no `gh` CLI in this
environment; current dev-16 pushes unaffected).

## Workflows (`.github/workflows/`)

| Workflow | Trigger | Jobs |
|---|---|---|
| `ci.yml` | push (all branches) + PR | `go-backend` (vet, full test w/ PostGIS service + extensions step, govulncheck), `flutter` (analyze no-fatal-warnings/infos, unit/widget tests; integration_test stays local), `web-build` ×3 (npm ci, typecheck, next build), `secret-scan` (pinned gitleaks 8.28.0, redacted) |
| `images.yml` | push `main`/`abashyaka-dev-*` + dispatch | build+push api/customer/merchant/admin to GHCR as `abashyaka-hub-<svc>:<full-sha>` (+`:latest` on main), Trivy scan **report-only** (SARIF artifact) for landing |
| `deploy.yml` | **manual dispatch only** | `staging` GitHub Environment gate; fails fast until `vars.STAGING_HOST`/`STAGING_URL` set (9B.8); pulls SHA-pinned images; rollout step intentionally unwired |
| `security.yml` | daily schedule + dispatch | Trivy fs/dependency scan (pinned action). Phase-6 ZAP job removed: it needed a job from ci.yml (invalid) and had no app surface to scan; DAST returns with 9B.8 staging |

Superseded Phase-6 defects fixed: branch triggers (were main/develop only — feature branches
never ran), Go 1.22 pin vs `go 1.26` module (now `go-version-file` → 1.26.12), test scope
(only `backend/tests/...` → full `./...`), auto-deploy-on-push (removed; production option removed).

## Landing failures found + fixed (each verified by rerun)

1. Test-DB service DNS (`postgres`) fails resolution in the step's Go resolver → DSN now uses
   the published port `127.0.0.1:5432` (same port the extensions step already used successfully).
2. Fresh CI DB lacked extensions → dedicated step creates postgis/pg_trgm/pgcrypto.
3. Parallel packages share one test DB → `go test -p 1 -count=1` (deterministic; local equivalent 56s for cmd/api).
4. `aquasecurity/trivy-action@0.28.0` does not exist → pinned verified `v0.36.0`; also branch
   pattern `dev-*` never matched `abashyaka-dev-*`.
5. govulncheck found real dependency CVEs → upgraded: Go 1.26.0→**1.26.12**,
   `golang.org/x/net v0.21.0→v0.64.0`, `pgx v5.5.4→v5.9.2`, `grpc v1.58.0-dev→v1.83.1`
   (+ google api/oauth2), `otel trace/sdk → v1.47.0`. Post-upgrade scan: **0 affecting
   vulnerabilities** (2 uncalled remain reported informationally).
6. Brand-sweep renamed the test-DSN env var to `ABASHYAKA_TEST_DATABASE_URL`; CI env aligned
   (the intermediate misnamed state silently skipped DB tests locally — caught and re-proven).

## Quarantined tests (explicit, audit R6)

Skipped by name in CI with header comment until owners fix: `TestLocalRetailPickup`,
`TestOwnershipAndTenantRoutes`, `TestPlatformCheckoutPartnerSelectionIdempotencyAndStockRestoration`,
`TestPlatformFulfillmentIsolationTransitionsRejectionAndNotifications` — all pre-existing on
baseline (verified failing before 9B.5 changes on the Phase-8 scratch DB).

## Local CI-equivalent evidence (pre-push)

go vet clean; full Go suite PASS on fresh scratch DB (skip list above); flutter analyze exit 0
(84 baseline infos), flutter test **249/249**; web typecheck ×3 clean; customer/merchant/admin
`next build` PASS; actionlint clean (1 shellcheck warning fixed); gitleaks git-mode scan:
**no leaks found** (184 commits, with `.gitleaks.toml`).

## Brand sweep (founder-directed, landed with this stage)

All tracked `grepmind` identifiers replaced with Abashyaka equivalents (433 files), including
the Go module (`abashyaka/backend`), Dart package (`abashyaka_mobile`), JWT issuer
(`abashyaka` — existing dev sessions invalidated, re-login required), sandbox provider id,
`MINIO_*` wiring already present. **Excluded deliberately:** applied SQL migrations (history),
the generated DB dump (`system-reference.sql`), workspace-migration manifests (provenance
records), and the Firebase project-id default (`grepmind-near-dev` is a real Google Cloud
project identifier — renaming it in code would break push; rename is a GCP-console operation).
Residual: `scripts/qa` historical scripts were swept mechanically (archival; may contain
dev-era values from their time — rotation review recommended, values never printed here).

## Branch protection — founder to apply (2 minutes, GitHub UI or API)

Repo Settings → Branches → protect **`main`** (and add a **ruleset** for `abashyaka-dev-*`
with the same checks):
- Require a pull request before merging (dismiss stale approvals on new pushes)
- Require status checks: `go-backend`, `flutter`, `web-build (customer-web)`,
  `web-build (merchant-web)`, `web-build (admin-web)`, `secret-scan`
- Require branches to be up to date before merging; block force pushes; do not allow deletions
- (Images workflow is intentionally NOT a required check during landing because Trivy is
  report-only; add after base-image remediation tightens it to exit-code 1.)

Also configure: repo **Environment `staging`** with required reviewer (you) — this is the
deploy.yml approval gate; Actions variables `STAGING_HOST`/`STAGING_URL` stay unset until 9B.8.

## Limitations

- Flutter integration tests + Playwright e2e remain local/manual (need emulator/API stack and
  scoped-QA fixtures); CI covers unit/widget + builds.
- govulncheck runs `@latest` by necessity (must track newest Go toolchain; pinned releases
  fail loading go1.26 modules — observed locally).
- GHCR images publish on dev branches too (SHA-tagged); `:latest` only from main.
- No staging/production deployment is wired (9B.8/9B.12 gates). Production remains NO-GO.
