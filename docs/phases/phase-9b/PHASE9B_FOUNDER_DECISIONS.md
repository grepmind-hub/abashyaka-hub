# PHASE 9B — FOUNDER DECISIONS RECORD (D1–D6 APPROVED WITH AMENDMENTS)

**Date:** 12 December 2026 · **Branch:** `abashyaka-dev-16-production` from hub baseline `c5685c9`
**Authority:** Founder approval, recorded after verification against
`PHASE9B_PRODUCTION_ARCHITECTURE_AUDIT.md` §6/§8/§10/§12–§14.
**Status:** Decisions approved. **No infrastructure purchased, no production change, no push.**
Production remains **NO-GO**. All seven live financial gates remain disabled.

## Decisions as approved

### D1 — Infrastructure & budget → AWS Mumbai pilot candidate, ₹7,000–₹12,000/mo planning allowance
- Existing Go monolith + managed PostgreSQL/PostGIS + S3-compatible storage + Cloudflare edge,
  Docker-based. Matches audit Config A (~$70–110/mo verified pricing, §8) plus tax/egress headroom.
- **No purchase yet.** Load evidence (9B.2) precedes provisioning (9B.8, its own spend gate with
  fresh quotation). Evidence-based vertical/horizontal scaling thereafter (SSE caveat §8 applies).

### D2 — Security headers & browser authentication
- CSP report-only → enforcement; HTTPS/HSTS after compatibility verification; clickjacking +
  MIME-sniffing protection enabled (audit S1/R2, P0).
- Browser sessions move from `sessionStorage` to HttpOnly+Secure cookies with CSRF protection
  and rotation/revocation (audit S2/S3/R3, P0); mobile retains secure JWT architecture.
- Admin MFA required **before commercial launch** (not a 9B.1 deliverable).

### D3 — CORS & API security: same-origin preference, explicit allowlists where needed
- `abashyaka.com`, `customer.`, `merchant.`, `admin.` approved where required; unknown external
  origins denied; Flutter keeps existing authenticated API access.
- Audit basis: `CORS_ORIGINS` is dead config today (S4/R9) — any middleware must be explicit,
  environment-specific, never wildcard-with-credentials, and never a substitute for backend authZ.

### D4 — QA/production isolation; production fail-closed startup
- Dev/QA only: scoped QA OTP, synthetic merchants, sandbox payments, test orders, debug APK.
- Production: no QA bypass of any kind, signed release APK.
- **Strengthening beyond audit:** production mode must **fail to start** if incompatible QA/sandbox
  settings are enabled (explicit environment guard, tested — 9B.1 scope).

### D5 — Offsite backup & DR → Cloudflare R2 first candidate (S3 alternative)
- Daily encrypted PostgreSQL + MinIO backups to independent offsite storage **mandatory**;
  backup-failure alerts mandatory; retention 30 daily / 12 weekly / 12 monthly (cheap on R2).
- **AMENDMENT A (budget honesty):** pilot RPO target is **≤1h** (WAL archiving to offsite storage
  once cloud-provisioned), RTO <2h demonstrated by rehearsal — per audit §10/§15. The 15-minute
  PITR RPO is **deferred to Config B/C**; it is not a pilot commitment.
- Full recovery rehearsal required before commercial launch; object-storage recovery tested separately.

### D6 — Payments deferred
- Phase 7C on hold; PhonePe live awaits provider approval; migration 108 deferred to the
  outstanding-enhancements stage (9B.9); sandbox isolated-QA only; live UPI/COD, merchant
  settlement, real payouts disabled; all seven gates remain disabled (R17 external dependency).

## Roadmap reconciliation (AMENDMENT B)

Adopts the founder sequence with audit scope merged. Superseded audit numbers noted.

| Stage | Scope | Audit predecessor |
|---|---|---|
| 9B.1 | Security & environment isolation (headers, CORS, prod fail-closed guards) | old 9B.4 (split) |
| 9B.2 | Observability & load testing (`/metrics`, request IDs, k6 evidence) | old 9B.1 + 9B.2 |
| 9B.3 | Secure browser sessions (HttpOnly cookies, CSRF, rotation/revocation) | old 9B.4 (split) |
| 9B.4 | Backup & disaster recovery (R2 offsite, retention, drills, alerts) | old 9B.6 |
| 9B.5 | CI/CD automation (branch CI, govulncheck, secret scanning, immutable images) | old 9B.8 |
| 9B.6 | Backend/DB optimization **+ database provisioning repair** (091 forward fix; replay-from-zero verified) | old 9B.3 + hub-cutover defect |
| 9B.7 | Mobile & web optimization (release APK, images, CWV, noindex/sitemap) | old 9B.5 |
| 9B.8 | Production cloud infrastructure (AWS Mumbai Config A; purchase gate) | old 9B.7 |
| 9B.9 | Outstanding functional enhancements (migration 108 revival decision, R10 8B gaps) | new |
| 9B.10 | Pilot hardening (rate limits from load data, alerts live) | old 9B.10 |
| 9B.11 | Complete acceptance **+ promotion rehearsal** (restored gate: migrations + rollback dress rehearsal on staging clone, per audit §15) | old 9B.9 + 9B.11 |
| 9B.12 | Production readiness freeze / go-live gate (founder decision; no auto-deploy) | old 9B.12 |

Provisioning repair was pulled ahead of cloud provisioning (must precede 9B.8). The rehearsal
gate was restored before the freeze.

## Branch basis (AMENDMENT C)

`abashyaka-dev-16-production` proceeds from hub HEAD `c5685c9` (dev-14 cutover + Edit Profile
dark fix), superseding the audit §16 suggestion of dev-13 from `4007384`.

## 9B.1 execution plan (NEXT — founder review before implementation)

**Goal:** close audit R2 (headers) + R9 (CORS decision) and D4's fail-closed guard — the cheapest
P0 hardening, no behavior change to APIs/flows.

1. **Security headers** (nginx edge + verify on API):
   - CSP in **report-only** first (`Content-Security-Policy-Report-Only`) for all three portals;
     collect violations via Playwright browser-console checks across login/browse/checkout flows;
     then enforce. `frame-ancestors`/`X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`,
     `Referrer-Policy`, HSTS only after HTTPS-compat verification (all faces are HTTPS today).
   - Acceptance: header dumps scanner-clean on apex/api/admin/merchant/customer; zero CSP
     violations in enforced mode during smoke; webs fully functional.
2. **CORS middleware (Go):** replace dead `CORS_ORIGINS` with an explicit allowlist parsed at
   startup; same-origin deployments unaffected; no wildcard+credentials; unit tests (allowed,
   denied, preflight, no-Origin passthrough). Backend authZ unchanged.
3. **Production fail-closed guards:** explicit `APP_ENV` (development|qa|production);
   production startup **refuses** QA_OTP delivery (any mode), FCM test OTP, sandbox payment/COD
   flags, and missing required secrets — with tests. Development/QA behavior byte-identical.
4. **Regression:** existing Go tests (4 known pre-existing failures unchanged), focused new tests,
   web typecheck/build, live header/auth smoke on dev stack. No migrations. No financial logic.

**Stop gate:** 9B.1 evidence report + founder review before 9B.2. No push, no purchase,
no production/Cloudflare change under this stage.
