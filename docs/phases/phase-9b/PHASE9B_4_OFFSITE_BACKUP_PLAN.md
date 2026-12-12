# PHASE 9B.4 — OFFSITE BACKUP PLAN (ACTIVATION-READY, NOT ACTIVATED)

**Date:** 12 December 2026 · **Status:** adapter + policy prepared and locally validated.
**No cloud account created, nothing purchased, no production data uploaded.**

## Destination decision (founder D5)

First candidate: **Cloudflare R2** (S3-compatible, egress-free economics suit
offsite copies). Alternative: AWS S3 (same account/region as D1 compute if consolidated).
Either way: **private bucket, restricted key, encrypted-before-upload sets.**

## Activation checklist (founder-gated, execute at 9B.8 or earlier by approval)

1. Create destination bucket (private; block public access; versioning ON recommended).
2. Create restricted credentials scoped to that bucket only (R2 token / IAM user):
   `PutObject, GetObject, ListBucket, DeleteObject` on the backup prefix only.
3. Key ceremony (offline): generate age X25519 keypair on an offline machine;
   store private key in founder password manager + one offline copy (sealed envelope/USB
   in separate location). Put ONLY the public recipient into the host env file
   (`BACKUP_AGE_RECIPIENT=age1...` in the backup service environment).
4. Set adapter env on the backup host: `OFFSITE_ENDPOINT_URL` (R2:
   `https://<account-id>.r2.cloudflarestorage.com`), `OFFSITE_BUCKET`, `OFFSITE_PREFIX`,
   restricted keys, `OFFSITE_REGION=auto`.
5. `offsite_upload.py ensure-bucket` → upload current set → `download-set` to a scratch
   dir → decrypt with offline key → SHA-256 vs manifest → **restore drill into isolated
   stack** (same checks as 9B.4 rehearsal). Only then wire the daily timer chain:
   backup → verify → encrypt → upload → remote verify → retention prune (local GFS after
   offsite success; keep ≥1 verified **offsite** set before any local deletion).
6. Enable bucket lifecycle expiration as backstop (e.g. 400d on prefix) — primary
   retention remains `retention.py` GFS (30d/12w/12m) applied remotely via
   `offsite_upload.py prune-gfs --apply` after each verified upload.
7. Alerting: BackupStale rule (9B.2) fires when `backup_age_seconds > 93600`;
   failure status also lands in status.json (`offsite_status`) for the 9B.8 dashboards.

## Cost shape (planning estimates, verify at activation)

R2 standard storage ~US$0.015/GB-month, no egress fees: a ~90MB daily set ≈ 2.7GB/mo
new data; 12-month GFS footprint ≈ 15–25GB → **< US$1/mo** at pilot scale. S3 alternative:
~US$0.023/GB-month + request/egress charges — still small at pilot scale, decisive factor
is egress-in-restore and account consolidation, not headline storage.

## WAL/PITR position (with D5 amendment A)

- Pilot target: **RPO ≤1h** via managed-PG provider PITR (D1 managed PostgreSQL),
  RTO <2h demonstrated by rehearsal at 9B.8. Daily dumps/age-encrypted offsite copies
  remain the independent-domain fallback (provider outage scenario).
- Self-managed fallback templates: `deploy/backup/postgresql-pitr/`
  (archive_command to a WAL volume shipped by the same adapter; physical PITR restore).
  Logical dumps cannot PITR — stated plainly in PITR_RESTORE.md.
- 15-minute RPO remains deferred to higher tiers per amendment A (cost honesty).

## Restore-from-offsite procedure (summary; full runbook in DR_RUNBOOK.md)

Download set → verify SHA256SUMS → age decrypt (offline key) → verify manifest
plaintext hashes → restore DB (pg_restore + grants) → restore MinIO volume with
server **stopped** → start stack → run rehearsal verification checklist.

## Open items before activation

- Founder key ceremony + recipient provisioning (step 3) — the only hard prerequisite.
- Timer/service env wiring for `BACKUP_AGE_RECIPIENT` + `BACKUP_CONFIG_FILES`.
- Dedicated least-privilege MinIO user for billing bucket reads (replaces root-key wiring
  added in 9B.4 compose) — recommended at 9B.8 hardening.
