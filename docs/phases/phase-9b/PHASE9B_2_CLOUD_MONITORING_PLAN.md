# PHASE 9B.2 — CLOUD MONITORING DEPLOYMENT PLAN (FOR 9B.8; NOT DEPLOYED)

**Date:** 12 December 2026 · **Status: PLAN ONLY.** Nothing in `deploy/monitoring/` is running.
Deployment, purchase, and alert delivery are deferred to Phase 9B.8 (founder decision D1).

## Placement options (decide at 9B.8 with fresh quotes)

| Option | Shape | Est. cost | Trade-off |
|---|---|---|---|
| A. Co-located pilot | Monitoring profile on the app host, template limits (~512m Prometheus + 512m Grafana + 128m×3 exporters/alertmanager ≈ 1.4GB RAM ceiling) | ₹0 marginal | Simplest; noisy-neighbor + host-loss blinds monitoring exactly when needed most |
| B. Separate small instance (recommended at first growth step) | Dedicated 2GB-class instance, private network/VPC-peering to app+DB, same templates | ~₹1,000–1,500/mo class (within D1 ₹7–12k envelope alongside Config A) | Independent failure domain; cleaner network story; one more host to patch |

Recommendation: **Option A for the initial pilot weeks only if budget is hard-capped,
Option B as the steady state.** The compose template supports both (same files; only
network/port placement differs). Horizontal API scaling note (audit §8): SSE connections
are process-local — monitoring must scrape every api replica; sticky sessions or a
pub/sub bridge decision (9B.2 load evidence → 9B.8) applies to SSE counts.

## Deployment sequence (9B.8 checklist)

1. Provision app host(s) + managed PostgreSQL (Config A) + object storage (D1).
2. Create restricted `monitoring_exporter` DB role (`GRANT pg_monitor` — stats views only,
   no table access); set `MONITORING_PG_DSN` in prod secrets.
3. Pin all monitoring images by digest; merge `compose.monitoring.yaml` (profile `monitoring`);
   join prometheus/postgres-exporter to the app data network (scrape-only), keep
   `monitoring_net` internal; publish **no** public ports.
4. Mount backup status file (or textfile exporter) so `backup_age_seconds` renders in prod.
5. Import Grafana dashboards (provisioning path in template); set strong admin credentials
   from secrets manager; anonymous auth already disabled in template.
6. Wire Alertmanager receiver (founder email/SMTP or self-hosted webhook — no paid services);
   test-fire each alert (`ApiDown`, `BackupStale`, `HighErrorRate`, `HighLatencyP95`,
   `DbPoolSaturation`, `WorkerStale`, host CPU/mem/disk).
7. Retention: Prometheus 15d/20GB TSDB cap (template); Grafana/alertmanager volumes included
   in host backup set (9B.4); document restore (volume snapshot or redeploy + re-import).

## Access security

- Grafana/Prometheus reachable only via loopback + SSH tunnel, Tailscale/VPN, or a
  Cloudflare-Access-protected admin hostname — **never** public tunnel routes.
- `/metrics` remains private-IP-guarded in-app and unproxied by nginx.
- Secrets via prod env file/secrets manager only; templates contain placeholders exclusively.

## 9B.8 monitoring acceptance tests

- Scrape targets all `up`; app series present (http totals/duration, db pool, workers, SSE).
- Dashboard panels render non-empty; alert rules fire on synthetic fault injection
  (stop a test target / stale backup fixture) and clear on recovery.
- Backup-freshness alert proven against a deliberately aged status fixture.
- Monitoring survives app-host reboot (restart policies) and TSDB retention caps enforced.

## Carry-forward register (Stage 10 — retained, not implemented in 9B.2)

- Migration 005/008 prerequisites + **091 missing-table defect** (repair scheduled 9B.6).
- Migration 108 COD payment-summary acceptance (deferred; 9B.9).
- Product HSN / service SAC verification; GST + invoice functional acceptance.
- HttpOnly cookie sessions (9B.3) + Admin MFA (pre-launch requirement).
- Independent offsite encrypted backups + restore drills (9B.4); R2-first per D5.
- Remaining 9B.1 verification depth (deeper authenticated-flow CSP collection at 9B.3).
- Monitoring deployment + alert-delivery acceptance (this plan, executed at 9B.8).

**Verdict:** observability code DONE (dev-verified); monitoring configuration PREPARED +
syntax-validated; cloud deployment DEFERRED to 9B.8. Capacity evidence PARTIAL (25 VU).
