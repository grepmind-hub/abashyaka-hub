# PHASE 9B.4 — BACKUP & DISASTER RECOVERY (EVIDENCE)

**Date:** 12 December 2026 · **Branch:** `abashyaka-dev-16-production` (local commit, no push)
**Scope:** strengthen existing engine; offsite adapter prepared; **no cloud upload, no purchase,
no live DB config change.** Actual offsite acceptance remains pending founder-approved destination.

## Stage 1–2 — Audit & coverage (existing engine, reused)

Engine: `/opt/abashyaka/scripts/abashyaka-backup.sh` (now versioned at
`deploy/backup/abashyaka-backup.sh`, installed copy updated), systemd timer daily 20:30 UTC,
flock, tmp-dir staging → atomic publish, `sha256sum -c` verification before publish,
root-owned 0700/0600, status JSON, 7-day flat prune (keeps ≥1 by count guard).

Set contents (verified in fresh run `20261212T181536Z`, 87MB, 11s):
`postgres_globals.sql`, `abashyaka.dump` (custom format), `minio_data.tar.gz`
(entire MinIO `/data` incl. private billing bucket invoice PDFs ✓), `manifest.json`,
`SHA256SUMS`, plus **new in 9B.4**: `config/` snapshot (compose/nginx, non-secret),
detected migration marker (was hardcoded stale "091" → now probed, reads **107**),
running image digests. Secrets are deliberately **excluded** — they live in
`/opt/abashyaka/secrets/deployment.env` + password manager process (runbook §secrets).

## Stage 3 — Authenticated encryption (implemented + proven)

- Gap found: status claimed "AES-256-CBC supported" but the script **never encrypted**.
  Fixed: optional age (X25519, ChaCha20-Poly1305 AEAD) encryption via `BACKUP_AGE_RECIPIENT`.
  Plaintext SHA-256s recorded in manifest for post-decrypt verification; status now honest
  (`age-X25519` or `none-local-plaintext`). `age` 1.1.1 installed via apt on the dev host.
- Proven on real sets: correct-key decrypt → SHA-256 match; wrong key → rejected;
  1-byte tamper → AEAD rejection. Keys: public recipient in env only; private key is
  generated/stored **offline** (ceremony in DR runbook) — never on the server, never
  beside backups. Rotation = new recipient → new sets use new key; old sets keep old key
  (documented in runbook). Timer activation with a real recipient awaits founder key ceremony.

## Stage 4–5 — Offsite adapter + retention (prepared, locally validated)

- `deploy/backup/offsite_upload.py` (boto3): S3-compatible for R2/S3/MinIO;
  `ensure-bucket`, `upload-set` (sha256 metadata, head-verify, retries, **idempotent skip**),
  `list-sets`, `download-set` (sha-verified), `prune-gfs` (dry-run default).
  Validated against an isolated local MinIO with the real encrypted test set:
  upload+verify 5/5, rerun skipped 5/5, download SHA OK, prune dry-run kept the only set.
- `deploy/backup/retention.py`: D5 policy (30 daily / 12 weekly / 12 monthly, newest-always-kept),
  unit-tested incl. synthetic apply (deleted only the 500-day set). Not wired into the live
  7-day prune yet — activation with the first offsite destination (deleting local sets beyond
  policy happens only after offsite verification exists; see OFFSITE plan).

## Stage 6 — WAL/PITR evaluation

Dev PostgreSQL: no WAL archiving today → RPO is dump-bound (24h). Templates prepared at
`deploy/backup/postgresql-pitr/` (self-managed fallback: wal_level/archive_command + physical
PITR restore steps; note logical dumps alone cannot PITR). **Recommended production path:**
managed PostgreSQL provider-native backup+PITR (D1) — pilot RPO ≤1h per the D5 amendment,
15-min PITR deferred to higher tiers. No live DB config changed in 9B.4.

## Stage 7 — Full isolated recovery rehearsal (PASS with 2 defects found+fixed)

Fresh verified backup `20261212T181536Z` (11s creation; all SHA-256 OK) restored into isolated
compose project `dr-rehearsal` (independent volumes/networks/loopback ports, providers stubbed,
gates off). DB restore 9s. Verification on the restored system:

- Schema at migration **107** (`price_alerts`, `customer_saved_items`, `dedup_key` present).
- Records: businesses 18, users 39, products 48, orders 19; FK orphans 0 (products, postings).
- **Journal balance: 49 journals, 0 unbalanced** (debits=credits per journal+currency).
- Merchant payable snapshots 10, rider earning entries 15 present.
- **Invoice PDFs:** 3 objects restored in private billing bucket; customer-owner download
  **200 application/pdf (%PDF verified)**, stranger **403**, merchant-owner **200**.
- Connectivity: healthz/categories/customer/admin-login all 200 via restored nginx.
- Financial gates: all disabled on restored api (env-verified); no payments configured.

Defects found by the rehearsal (both fixed):
1. **Billing PDF env gap (pre-existing):** compose never set `MINIO_ENDPOINT/ACCESS_KEY/
   SECRET_KEY` for api, so invoice PDF download 404'd even with objects present. Wired in
   compose (dev api redeployed + verified env presence). Root-key scoping for billing
   remains a least-privilege follow-up (dedicated MinIO user) noted for 9B.8.
2. **Restore-order lesson:** MinIO must be **stopped** while its volume is restored
   (copying under a running server yields 500s on object reads). Runbook encodes stop→copy→start.

## Stage 8 — Monitoring integration (verified)

`/metrics` on the restored api (status file mounted read-only) rendered
`backup_last_success_timestamp_seconds` + `backup_age_seconds` (~170s at rehearsal time)
from the fresh backup's status file. Alert rules prepared in 9B.2 (`BackupStale >26h`,
`WorkerStale`) — delivery deferred to 9B.8 as approved. No monitoring stack deployed.

## Acceptance register (Stage 10)

| Item | Status |
|---|---|
| Local backup completeness | **PASS** (coverage above, fresh set verified) |
| Backup encryption | **PASS (mechanism)** — age AEAD proven; NOT yet enabled on timer (awaits founder key ceremony) |
| Backup integrity | **PASS** (SHA-256 pre-publish + manifest plaintext hashes for encrypted sets) |
| Isolated full recovery | **PASS** (this rehearsal, incl. invoice access control) |
| Offsite adapter preparation | **PASS** (validated vs isolated MinIO) |
| Actual independent offsite upload + restore | **PENDING** founder-approved destination (no cloud created/uploaded) |
| WAL/PITR recovery | **NOT DONE** — templates only; target = managed-PG PITR at 9B.8; RPO today = 24h (daily dump) |
| Measured RPO/RTO | RPO ≤24h demonstrated (daily) · rehearsal restore-to-healthy ≈ 4 min (DB 9s + stack start); full-host RTO unmeasured |
| External backup alert delivery | **PENDING** 9B.8 (rules prepared + syntax-validated in 9B.2) |

Carry-forward unchanged: 005/008/091 provisioning defects (9B.6), migration 108 (9B.9),
HSN/SAC + GST/invoice functional acceptance, cookie-session/MFA follow-ups (9B.3/launch),
merchant/admin browser-login proof (R11). **Production remains NO-GO.**
