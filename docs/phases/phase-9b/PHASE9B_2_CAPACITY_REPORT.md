# PHASE 9B.2 — CAPACITY REPORT (PARTIAL — baseline + 50/100 VU executed)

**Date:** 12 December 2026 · **Verdict: PARTIAL.** 25/50 VU clean; 100 VU crossed the
error threshold (see below). 250+ VU, write/SSE capacity **not** executed.
**No production capacity is claimed** beyond what is measured here.

## What was run

Isolated stack (see LOAD_TEST_PLAN), k6 `read_mix`, 25 VU (15s ramp / 105s hold / 10s down),
9 read endpoints per iteration with 0.2–1.0s think time.

> Disclosure: the first attempt was invalidated by an isolated-env setup defect
> (app-role grants applied before restore → permission-denied 500s on some endpoints).
> Fixed by re-granting post-restore; script params corrected (doctors lat/lng, retail
> `vertical=shops`). The clean rerun below is the evidence of record. Dev stack was
> unaffected throughout (dev api/postgres ≤~0.8% CPU while isolated stack was loaded).

## Measurements (clean baseline)

| Metric | Value |
|---|---|
| Requests | 34,597 in ~122s ≈ **283 req/s** |
| Iterations | 3,844 (≈31.5/s) |
| Errors | **0** (checks 34,596/34,596) |
| Duration p50 / p95 / p99* | 7.1ms / 96ms / ~180ms (k6 client-side, loopback)* |
| Throughput | ~737 kB/s received |
| Mid-run CPU (single samples) | lt-api ~72% of 1 core, lt-postgres ~38%, lt-nginx spike ~204% (noisy sample) |
| Memory | lt-api ~15MiB/768MiB, lt-postgres ~234MiB/1.5GiB |
| DB connections | 10–11 backends mid/post-run (pool max 25) |
| Cache hit ratio | 100% (fixture-sized dataset) |
| EXPLAIN ANALYZE (replica queries) | businesses list 0.24ms exec; products-by-business 0.07ms exec (18/48-row fixtures) |

\* k6 summary p(99) not printed in console tail; p95/max from the same run: p95 96ms, max 354ms.

Per-route `/metrics` counts corroborate: ~3,844 hits per endpoint (×2 including the discarded run).

## Interpretation (evidence-bounded)

- **Demonstrated:** ≥25 concurrent VUs of read traffic at ~283 rps with zero errors and
  single-digit-ms median latency on a 1-core-effective api + shared-host postgres at
  fixture scale. No bottleneck saturated at 25 VU (pool ≤11/25, memory ≤16% of limits).
- **Not demonstrated:** order-write throughput, SSE beyond 10 held connections (below did 10),
  behavior on prod-like data volume, cloud-instance parity (16-core workstation ≠ pilot instance).
- **VU ≠ DAU ≠ registered users:** 25 VUs = 25 simultaneously active sessions (a busy
  pilot lunch-peak moment for one city), which typically corresponds to hundreds–thousands
  of daily actives depending on session frequency — conversion requires product analytics, not load tests.
- **First bottleneck:** unknown yet — candidates when scaling: nginx proxy CPU (spike observed),
  api CPU (single-process Go + SSE ties), then DB pool (25). The 50/100 VU steps exist to find it.

## SSE-hold smoke (executed 12 Dec 2026, founder-approved)

Isolated stack with a real merchant session (owner of fixture business, session row +
HS256 JWT minted in the disposable DB only). k6 `sse_hold`: 10 VUs × 90s streams to
`GET /api/v1/events?business_id=<fixture>` (plus 1-VU read_mix bycatch).
Mid-run `/metrics`: `sse_active_connections 10`, `http_requests_in_flight 11`, lt-api CPU 3.2%.
After: active back to 0, `sse_connections_total 11`. The 10 k6 "failed" requests are the
client-side 95s timeouts closing held streams (expected artifact, zero server errors).
Conclusion: SSE connection holding is cheap at 10; capacity beyond that (100s–1000s of
streams, reconnect storms) remains unmeasured and belongs to a future approved run.

## Progressive runs (founder-approved, executed 12 Dec 2026)

Same isolated stack rebuilt from the verified backup (grants applied post-restore), same
`read_mix` script/stages, fresh k6 summary per run. Abort thresholds (LOAD_TEST_PLAN)
were monitored mid-run via `docker stats` + `/metrics`.

| Run | Requests | Rate | Errors | p50 | p95 | Max | Mid-run CPU (lt-api / lt-pg / lt-nginx) | Pool evidence |
|---|---|---|---|---|---|---|---|---|
| 25 VU | 34,597 | 283 rps | 0% | 7.1ms | 96ms | 354ms | ~72% / ~38% / spike 204% | ≤11 conns, no waits |
| 50 VU | 48,475 | 397 rps | **0%** | 15.9ms | 217ms | 886ms | 185% / 135% / 223% | 25 open (max), 16 waits, 0.007s total wait |
| 100 VU | 64,000 | 522 rps | **9.72%** ✗ | 79.9ms | 317ms | 1.22s | 317% / 273% / 138% | 14,225 waits, 50.8s cumulative wait |

Failure analysis at 100 VU: failures spread evenly across all 9 endpoints (9–12% each) with
**zero 5xx recorded in the API access logs** — i.e. saturation timeouts/resets between
nginx and clients while queued behind the DB pool (25) and CPU saturation, not application
errors. Dev stack remained healthy throughout (healthz 200; dev containers ≈0% api CPU).

**Knee finding:** sustainable read capacity on this host/shape is between 50 and 100 VU;
50 VU is clean with pool just touching its ceiling, 100 VU breaches the 5% error threshold.
First bottleneck = DB pool ceiling (25) interacting with api/nginx CPU. Production sizing
must not extrapolate linearly from the 16-core workstation; 9B.6 tuning candidates
(pool sizing vs pg max_connections, nginx worker tuning) require their own measured runs,
and 250+ VU execution remains **not approved/executed**.

## Infrastructure estimate (updated with 50/100 VU evidence)

- Config A remains plausible for pilot **entry** (≈50 VU read-clean on workstation-class CPU),
  but api consumed ~3.2 cores at 100 VU: a 2-vCPU pilot instance would saturate earlier.
  Recommend 4 vCPU-class app host (or AWS t3.large/m6a.xlarge tier) OR measure the exact
  purchased instance shape at 9B.8 rehearsal before committing. Managed PG micro/small
  adequate until write volume proves otherwise; pool sizing must match PG `max_connections`.
- Monitoring stack adds ~1.3GB RAM (template limits) — see CLOUD_MONITORING_PLAN options.

## Approval needed next

250+ VU, SSE-hold, and write-scenario execution remain **unapproved** (knee already found
at 100 VU; higher steps measure tuning headroom, not pilot necessity). Options:
(a) proceed to 9B.3 (cookie sessions) with capacity evidence as-is;
(b) approve a tuning+retest cycle (9B.6 pool/nginx) then re-run 100 VU;
(c) approve SSE-hold execution with a real isolated-stack merchant session.
