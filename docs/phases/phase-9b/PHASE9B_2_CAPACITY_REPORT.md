# PHASE 9B.2 — CAPACITY REPORT (PARTIAL — baseline only)

**Date:** 12 December 2026 · **Verdict: PARTIAL.** 25-VU baseline executed and clean;
progressive/high-load execution awaits founder approval. **No production capacity is claimed**
beyond what is measured below.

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
- **Not demonstrated:** order-write throughput, SSE capacity (script prepared; session-bound
  auth not executed), behavior at 50–2000 VU, behavior on prod-like data volume, cloud-instance
  parity (16-core workstation ≠ pilot cloud instance).
- **VU ≠ DAU ≠ registered users:** 25 VUs = 25 simultaneously active sessions (a busy
  pilot lunch-peak moment for one city), which typically corresponds to hundreds–thousands
  of daily actives depending on session frequency — conversion requires product analytics, not load tests.
- **First bottleneck:** unknown yet — candidates when scaling: nginx proxy CPU (spike observed),
  api CPU (single-process Go + SSE ties), then DB pool (25). The 50/100 VU steps exist to find it.

## Infrastructure estimate (to be confirmed at 50–100 VU before 9B.8 purchase)

- Config A remains plausible for pilot: api+portals fit in ~1–2 effective cores at baseline
  load with big memory headroom; managed PG micro/small adequate until write volume proves otherwise.
- Monitoring stack adds ~1.3GB RAM (template limits) — see CLOUD_MONITORING_PLAN options.

## Approval needed next

Founder approval to execute 50 VU (~4m) then 100 VU (~4m) with the abort thresholds in
LOAD_TEST_PLAN, before any 250+ VU or SSE-hold execution. No code optimization was changed
in this phase (observability only).
