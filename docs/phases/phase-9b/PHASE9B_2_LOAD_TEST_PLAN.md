# PHASE 9B.2 — LOAD TEST PLAN (ISOLATED EXECUTION DESIGN)

**Date:** 12 December 2026 · **Scripts:** `load-tests/scenarios.js`, `load-tests/README.md`
**Status:** baseline executed (25 VU, see CAPACITY_REPORT); progressive matrix prepared,
**not executed** — founder approval required before any run above 25 VU.

## Environment (as executed)

- Separate compose project `abashyaka-loadtest` (`lt-*` containers), loopback-only ports
  (pg 15433, minio 19002/03, nginx 18089), fresh volumes, torn down with `down -v` after.
- Dataset: restored from the verified dev backup `20261212T061247Z` (18 businesses,
  48 products, 39 users) via `pg_restore --no-owner --no-privileges` + app-role grants.
  **Scale caveat:** fixture-sized data — absolute latencies flatter production; knees must be
  re-measured on prod-like volume (audit §5/9B.3 territory).
- Providers neutralized: `SMS_PROVIDER=stub`, QA OTP + FCM test OTP disabled, `APP_ENV=test`,
  all seven financial gates off (compose defaults). Migration 108 not present (baseline ≤107).
- k6 executed as one-off `grafana/k6:0.54.0` container on the host network against
  `127.0.0.1:18089` with `Host: api.abashyaka.com` (real nginx routing path).
- Fresh-provisioning defects (005/008 prerequisites, 091 missing table) were **not** repaired;
  the sanctioned dump-restore path was used. Recorded in the carry-forward register.

## Scenarios

| Scenario | Status | Coverage |
|---|---|---|
| `read_mix` | **Executed @25 VU** | experience/home, search, suggestions, business detail, business products, categories, explore, nearby doctors (lat/lng), retail products (vertical) — weighted, 0.2–1.0s think time |
| `sseHold` | Prepared, gated (`SSE_VUS>0`, needs session JWT + business scope) | stream hold; evidence via `sse_active_connections` |
| `quoteWrite` | Prepared, gated (`ALLOW_WRITES=true`) | POST platform/orders/quote (needs saved address + variant fixtures) |
| `merchantOrdersRead` / `riderOffersRead` | Prepared, gated | authenticated owner/rider surfaces |
| Service booking write | Prepared-not-automated | needs seeded service+slot fixture (8B payload) |

## Progressive matrix (prepared for founder approval)

25 VU (executed) → 50 → 100 → 250 → 500 → 1000 → 2000, ramps/holds in `load-tests/README.md`.
Estimated durations 2–9 minutes each; isolated-project resource envelope ≈ api 768m +
postgres 1536m + portals (host shares CPU with dev stack — watch dev containers throughout).

**Abort thresholds (any stage):** sustained error rate >5% for 1m; p95 >2s sustained;
DB pool in-use >20/25 sustained; host available memory <15%; disk >85%;
any cross-user authorization anomaly; any financial-record mutation outside gated write fixtures.

## Measurement set per run

k6 summary (rps, tx/s, p50/p95/p99, error rate) · `docker stats` mid-run (lt + dev) ·
in-isolation `/metrics` before/after (per-route counts, pool, workers, SSE) ·
`pg_stat_activity` + cache-hit ratio · targeted `EXPLAIN ANALYZE` replicas.
