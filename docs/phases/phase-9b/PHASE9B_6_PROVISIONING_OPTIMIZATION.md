# PHASE 9B.6 — PROVISIONING REPAIR & BACKEND/DB OPTIMIZATION (EVIDENCE)

**Date:** 12 December 2026 · **Branch:** `abashyaka-dev-16-production`
**Verdict:** PASS for repair + measured tuning. Production remains NO-GO.

## Part 1 — Migration 091 provisioning repair

**Defects found (091 could never apply cleanly anywhere):**
1. Selected from `public.commercial_commission_policies` — a relation that has never existed
   (real table: `public.commercial_policies`, migration 059; QA enrollment tables 077/081
   FK-reference `commercial_policies`, proving the intended target).
2. Omitted the NOT NULL `approval_reference` on both enrollment inserts (dev DB rows carry
   `'PHASE7A-QA-ENROLL-091'`, proving intended value).

**Fixes (founder-approved 9B.6 scope):**
- `091_*.sql` corrected in place (table name ×2 + `approval_reference` with the dev-proven value).
  It never applied verbatim on any database (enrollments in dev came from the replay candidate),
  so no applied history is rewritten in effect.
- New forward migration **`108_provisioning_repair_091.sql`**: idempotent re-enrollment +
  compatibility VIEW `commercial_commission_policies` over `commercial_policies`.
  Applied to the dev DB cleanly (view created, enrollments unchanged, INSERT 0 rows idempotent).

**Replay-from-zero verified (not just unit-tested):** the pinned replay harness
(`scripts/qa/replay_migrations_091_qa.py`) was updated to 001–108 with real-091 application
(candidate substitution retired, pins regenerated: manifest + `ORIGINAL_HASH`), its unit tests
pass (5), and a **full actual replay** into a strict isolated container (tmpfs PG, internal
network, approved image, advisory-locked) completed: **PASS, receipts recorded (091 + complete),
198 public relations, view present, enrollments 0** (policy fixture is seeded later by QA
tooling, by design). Prerequisites for 005/008 remain encoded in the harness (FASHION/BUSINESS
stubs) — naive raw-file sequential replay is still unsupported; the harness/dump-restore paths
are the sanctioned fresh-provision routes. Dev-15's draft 108 renumbers on revival (noted in 108).

## Part 2 — Measured optimization (isolated stack, 100 VU read-mix)

Safety-first code/config changes (defaults unchanged unless noted):

| Change | Evidence |
|---|---|
| DB pool env-configurable (`DB_MAX_OPEN_CONNS`/`DB_MAX_IDLE_CONNS`, default 25/25) | Enables the experiment below without rebuilds |
| `ReadHeaderTimeout: 10s` (audit §3.1) | Slow-header protection; SSE unaffected (WriteTimeout=0 + heartbeats) |
| FCM delivery semaphore (32 concurrent, shed+count beyond) (audit §3.3) | Bounded goroutines under burst; existing hub tests pass |
| **nginx upstream keepalive** (`abashyaka_api` 32 / `abashyaka_admin` 16) | **Dominant measured win — see table** |

100 VU read-mix, same script/dataset shape as 9B.2 (isolated project, backup-restored DB):

| Run | Failures | Throughput | p95 | Pool waits | nginx CPU (mid) |
|---|---|---|---|---|---|
| pool 25 (9B.6 rerun baseline) | 17.5% | 580 rps | 296ms | 19,099 (66s) | 461% spike |
| pool 50 | 10.9% | 539 rps | 322ms | 1,379 (3.7s) | 320% |
| **pool 50 + keepalive** | **0.00%** | **1,157 rps** | **50ms** | ~1.7k delta (6.4s cum.) | **77%** |

Per-request TCP setup to the API through nginx was the dominant bottleneck; pooling removes
it and doubles throughput. Pool 50 alone relieved DB queueing but not the proxy ceiling.
Dev stack updated to the measured config (keepalive conf reloaded; pool=50 via env; healthz 200).
Note run-to-run variance on the shared host is real (9B.2 pool-25 measured 9.7% fail vs 17.5%
here) — direction and magnitude of the keepalive effect (CPU 320–460% → 77%, errors → 0) exceed variance.

## Audit §3/§4 disposition

- §3.1 timeouts: ReadHeaderTimeout done. §3.2 pool observability: done in 9B.2 (+env now).
- §3.3 FCM bound: done (semaphore). §3.4 request IDs: done in 9B.2.
- §3.5 SSE at 2k: still unmeasured (10-conn smoke only) — future approved run.
- §3.6 N+1 / §4 index pruning or pre-building: **deferred** — audit itself forbids acting on
  dev-scale evidence; needs prod-like volume (9B.8 rehearsal data).
- §4 retention jobs (engagement_events/notifications): **deferred** — needs founder retention
  periods; no purge implemented blindly.
- §4 PG tuning (shared_buffers/work_mem/max_connections per host class): deferred to 9B.8
  sizing; pool<=PG `max_connections` invariant documented (dev PG default 100 vs pool 50 ✓).

## Acceptance register

| Item | Status |
|---|---|
| 091 defect repaired (file + forward migration) | **PASS** |
| Replay-from-zero (sanctioned harness, 001–108) | **PASS** (actual run, receipts verified) |
| 108 applied to dev DB | **PASS** (view + idempotent enrollments) |
| Pool/nginx tuning measured + applied to dev | **PASS** (100 VU: 17.5%→0% fail, 580→1,157 rps) |
| Index/prune/N+1 optimizations | **DEFERRED** (evidence-gated to prod-like volume, per audit) |
| Raw sequential replay without harness prerequisites | **UNSUPPORTED by design** (005/008 stubs required; documented) |

Next gate: founder review → 9B.7 (mobile/web optimization).
