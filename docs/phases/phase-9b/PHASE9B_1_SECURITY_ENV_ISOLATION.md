# PHASE 9B.1 — SECURITY & ENVIRONMENT ISOLATION (EVIDENCE)

**Date:** 12 December 2026 · **Branch:** `abashyaka-dev-16-production`
**Scope:** founder decisions D2/D3/D4 first slice (audit R2 headers, R9 CORS, D4 fail-closed).
**Verdict:** PASS for development stack. No migrations, no financial logic, production untouched.

## Changes

1. **Security headers (nginx, all faces)** — enforced CSP, `X-Frame-Options: DENY`,
   `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`,
   `Strict-Transport-Security: max-age=31536000; includeSubDomains` (all `always`),
   applied at http level plus repeated in the `/healthz` location (add_header inheritance rule).
   CSP method: deployed **report-only first**, collected violations with headless Chromium
   (Playwright) on customer/merchant/admin entry pages, then enforced:
   - Allowlisted after collection: `https://static.cloudflareinsights.com` (Cloudflare RUM beacon,
     edge-injected) and `https://images.unsplash.com` (seeded demo imagery — production content
     should migrate to MinIO hosting; noted below).
   - `'unsafe-eval'` removed with zero violations; enforced policy then re-collected **0 messages**
     on all three portals.
2. **CORS middleware (Go, `backend/cmd/api/cors.go`)** — explicit allowlist from `CORS_ORIGINS`
   (parsed in `pkg/config.Load`, wildcards dropped). Empty allowlist = previous behavior
   (same-origin only, no headers). No wildcard reflection, no credentialed mode (bearer API;
   cookie sessions revisit in 9B.3). Compose now passes `${CORS_ORIGINS}` (replacing a dead
   hardcoded admin origin); dev env file sets the four founder origins (D3).
3. **Production fail-closed guards (D4)** — `Config.ValidateProductionGuards()` wired in
   `main.go` after `ValidateAuth()`, before DB connect: in `APP_ENV=production` the API refuses
   to start if QA OTP is requested/enabled, FCM test OTP is on, sandbox COD or payment sandbox
   is requested, synthetic rider earnings are requested, or the OTP provider is `stub`/empty.
   Requested flags retained in `Load()` for this purpose. Non-production unaffected.

## Tests executed

- `go vet ./pkg/config/ ./cmd/api/` — clean
- `go test ./pkg/config/` — PASS (incl. new `TestValidateProductionGuardsFailClosed`,
  `TestLoadParsesCORSOriginsAllowlist`)
- `go test ./cmd/api/ -run TestCORS` — PASS (5 tests: allow, preflight, unknown-origin silent,
  empty allowlist, no-Origin passthrough)

## Live dev-stack smoke (post-deploy)

- Headers present on `api.abashyaka.com/healthz`, `abashyaka.com/customer/`,
  `merchant.abashyaka.com/merchant/`, `admin.abashyaka.com/admin/login` (CSP on HTML faces).
- CORS live: `Origin: https://admin.abashyaka.com` → `access-control-allow-origin` echoed;
  unknown origin → no ACAO header.
- Unauthenticated protected endpoint → 401 (unchanged).
- Scoped QA OTP round-trip on dev (APP_ENV=qa): request 202 → single-use read → verify 200 →
  authenticated customer endpoints 200 (production guard does not affect qa).
- Fail-closed proof: one-off container with `APP_ENV=production` + QA OTP requested dies at
  startup (`unsafe authentication configuration` / QA-OTP-outside-qa) before DB connect;
  guard-specific cases (sandbox/stub) covered by unit tests.

## Known limitations / follow-ups

- CSP evidence covers portal entry/login pages + customer home; deeper authenticated flows share
  the same bundles but were not separately violation-collected (9B.3 cookie migration will revisit).
- Unsplash allowlist = seeded demo images only; replace with MinIO-hosted media before launch.
- HSTS relies on edge TLS (tunnel); origin is HTTP by design — re-verify at 9B.8 provisioning.
- 9B.1 does **not** include HttpOnly cookie sessions (9B.3), MFA (pre-launch), or offsite backups (9B.4).

**Next gate:** founder review → 9B.2 (observability + load evidence).
