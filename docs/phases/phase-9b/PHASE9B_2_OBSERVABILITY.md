# PHASE 9B.2 — OBSERVABILITY (IMPLEMENTATION EVIDENCE)

**Date:** 12 December 2026 · **Branch:** `abashyaka-dev-16-production` (baseline `4a53345`)
**Scope:** application instrumentation only. Prometheus/Grafana/exporters/Alertmanager are
**prepared as templates, NOT deployed** (founder decision; deployment deferred to 9B.8).
Commits are local (no push in this stage).

## Stage 1 — Baseline audit (pre-9B.2 state)

| Area | Found |
|---|---|
| Logging | zerolog global JSON (`pkg/logger`, stdout, timestamp+caller). No request correlation; several workers still use stdlib `log.Printf` |
| Health | `GET /healthz` only; no `/readyz`, no metrics endpoint (audit S10) |
| HTTP metrics | none (no duration/status/in-flight recording) |
| DB pool | `database.Open(..., 25, 25, 5m)` — maxOpen 25 / maxIdle 25 / lifetime 5m; stats never exposed |
| Workers | delivery dispatch sweeper (2s tick), QA accounting worker (2s, qa/test only), engagement reminder scan (5m tick) — errors logged, never counted |
| SSE | notifications hub: register/unregister channels, in-memory clients map; connection counts only in log lines |
| Backup freshness | status JSON at `/opt/abashyaka/backup-status/status.json` (daily script), not surfaced as a metric |
| Resources (dev host, WSL VM) | 16 cores, 21.9GB RAM (workstation-class — not cloud-representative); disk 764G avail. Compose limits: postgres 1536m, api 768m, portals 128–768m, nginx 128m. Idle: api ~10MiB, postgres ~135MiB |

## Stage 2 — Implemented (zero new dependencies)

All in `backend/cmd/api/metrics.go` (+ minimal hooks):

- **Request correlation:** `X-Request-ID` propagated when valid (≤64 printable chars), else
  generated (16-byte hex). Stored in request context, echoed on response, and stamped on the
  structured access log (`event=http_request`, route template, status, `duration_ms`).
  Health/metrics paths excluded from access logs. No payloads/tokens/PII logged.
- **HTTP metrics:** `http_requests_total{route,status}`, `http_request_duration_seconds`
  histogram `{route}` (standard buckets), `http_requests_in_flight` gauge. Route label is
  `Request.Pattern` (bounded templates only — verified by test: concrete IDs never appear).
- **DB pool:** scrape-time snapshot from `sql.DB.Stats()` — open/in-use/idle gauges,
  wait count + duration counters.
- **Workers:** `worker_cycles_total{worker,outcome}` + `worker_last_success_timestamp_seconds{worker}`
  for `dispatch` (observer hook in deliverydispatch), `accounting` (merchantfinance CycleObserver),
  `engagement_reminders` (scan completion).
- **SSE/notifications:** hub counters — `sse_active_connections`, `sse_connections_total`,
  `notification_deliveries_total{outcome=ok|failed|no_devices}` (FCM path in notifications hub).
- **Backup freshness:** `backup_last_success_timestamp_seconds` + `backup_age_seconds` parsed
  from the enforced backup status file (`BACKUP_STATUS_FILE` env, default host path;
  omitted when unreadable — inside the dev api container the path is absent by design).
- **Go runtime:** `go_goroutines`, `go_heap_alloc_bytes` at scrape time.
- **Exposition:** hand-rolled Prometheus text format 0.0.4 (no client library added).
  `GET /metrics` additionally rejects non-private callers (loopback/RFC1918/link-local only);
  the public nginx edge does not proxy `/metrics` (verified live: edge → 404, in-container → 200).

Tests: `TestObservabilityMiddlewareMetricsAndRequestID`, `TestMetricsHandlerPrivateOnly`,
`TestWorkerCycleMetrics` (+ existing notifications/dispatch suites) — PASS. `go vet` clean.

Live verification: dev api rebuilt/redeployed; access logs show `request_id` correlation;
`/metrics` shows worker cycles ticking within seconds of boot; SSE path unaffected
(wrapper implements `http.Flusher`/`Unwrap`; 403 smoke result was handler scope authz, pre-stream).

## Stages 3–4 — Prepared templates (`deploy/monitoring/`, not deployed)

Compose profile (loopback-only ports, internal network, resource limits, pinned-tag
placeholders), Prometheus scrape config, 9 alert rules (API down, 5xx rate, p95 latency,
DB pool, dispatch staleness, backup >26h, host CPU/mem/disk), Alertmanager placeholder
receiver, Grafana provisioning + API-overview dashboard (10 panels), restricted
`pg_monitor`-role monitoring user recipe. Validation: YAML/JSON parsed;
`promtool check config` + `check rules` SUCCESS (9 rules); `amtool check-config` SUCCESS —
all via one-off `--rm` containers, nothing left running.

## Limitations

- Engagement-reminder "success" = scan completed (internal per-item failures are logged by the
  scanner, not counted separately).
- Backup-age metric needs the status file mounted at 9B.8 (or node-exporter textfile).
- Access-log volume at info level is one line/request — revisit sampling at cloud scale (9B.8).
- Postgres-exporter series names must be re-verified at deploy (rules avoid exporter-specific
  series except `up`-family/host metrics for this reason).

**Status:** application observability implemented + dev-verified. Monitoring **deployment**
remains deferred to 9B.8 (`PHASE9B_2_CLOUD_MONITORING_PLAN.md`).
