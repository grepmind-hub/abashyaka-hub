# PHASE 9B.3 — SECURE BROWSER SESSIONS (EVIDENCE)

**Date:** 12 December 2026 · **Branch:** `abashyaka-dev-16-production` (local commit, no push)
**Scope:** founder decision D2/R3 — move all three web portals from JS-readable token
storage to HttpOnly cookie sessions with CSRF defense. Mobile Bearer auth unchanged.

## Design (as implemented)

- **Cookies:** `ab_session` (access JWT, HttpOnly), `ab_refresh` (rotating opaque refresh,
  HttpOnly, scoped `Path=/api/v1/auth`), `ab_csrf` (double-submit, JS-readable by design),
  `ab_signed_in` (presence-only marker for UI gates; carries no credential).
  `Secure` everywhere except `local`/`test` envs; `SameSite=Lax`; Max-Age from JWT TTLs.
- **Dual auth:** `auth.AccessTokenFromRequest` prefers `Authorization: Bearer`, falls back to
  the session cookie. All extraction sites migrated (requireAuth/requireAdmin, SSE, optional-auth
  personalization in experience/search, discovery/healthcare `VerifyRequestUserID`, admin MPIN).
- **Web-only cookie issuance:** handlers (OTP verify, refresh, logout, admin password, admin
  MPIN verify, merchant-web login, Google verify) set cookies and **omit tokens from JSON**
  only when `X-Abashyaka-Client: web` is present. Mobile/API clients get the unchanged
  token-body contract (proven by smoke below).
- **Refresh:** cookie-based rotation (existing single-use rotation: lock → revoke → reissue).
  Old-refresh replay → 401 (proven). Failed refresh/logout clear all session cookies.
- **CSRF:** mutating requests carrying `ab_session` must send `X-CSRF-Token` matching the
  `ab_csrf` cookie (constant-time compare); entry-point auth routes exempt; bearer-only
  (mobile) traffic unaffected. SameSite=Lax is the first layer, this is depth.
- **Webs:** customer + admin (axios): token storage removed, `withCredentials`, client header,
  CSRF injection on mutations, singleton 401→refresh→retry interceptor. Merchant (fetch):
  central `merchantResponse` wrapper + component-local fetch helpers migrated; SSE subscribe
  uses cookies; `localStorage` token keys eliminated (non-credential session-profile cache
  `abashyaka_merchant_web_session` retained by design; restore gate now checks `ab_signed_in`).

## Tests executed

- Go: `go vet` clean; `internal/auth` (cookie attrs local-vs-prod, extraction precedence,
  refresh-cookie fallback, web-client detection), `cmd/api` CSRF suite (safe/bearer/exempt pass;
  missing/wrong token 403; matching token pass), discovery/healthcare/auth suites PASS.
- Webs: `tsc --noEmit` clean ×3; customer `next build` PASS (merchant/admin via tsc + image builds).
- **Live API cookie smoke (dev stack):** web verify → 4 cookies, **no tokens in body**;
  authenticated GET 200; PATCH without CSRF → **403**; with CSRF → 200; cookie refresh rotates
  (replay of old → 401; new session 200); logout clears all cookies → subsequent 401;
  mobile-path verify still returns tokens in body.
- **Browser E2E (customer-web):** `customer.authenticated.spec.ts` (real UI OTP login →
  address create → orders, exercising CSRF'd mutations in-browser) **PASSED**; full suite
  13 passed, same spec failed on immediate rerun only due to OTP resend-cooldown
  rate limiting (environmental; solo pass minutes earlier).

## Limitations / notes

- Merchant + admin *browser* logins not E2E-executed this pass (no QA credentials in the
  scoped-QA allowlist for merchant-web passwords / admin numbers); their cookie paths share
  the proven backend + interceptor patterns and compile/typecheck clean. Live UI proof for
  those two portals remains a follow-up (also R11).
- The compose-published `127.0.0.1:18085` reader port cannot bind because the `qaotp`
  network is `internal: true` (Docker semantics). E2E used a temporary dual-network socat
  forwarder (removed after). Fix at 9B.8: move reader publish to a non-internal access path
  or tunnel-only exposure — flagged here, not changed in 9B.3 scope.
- Multi-tab refresh races: refresh rotation is single-use; concurrent tabs share via the
  SPA's singleton interceptor per tab — a second tab's older refresh cookie will 401 and
  surface as logged-out in that tab (acceptable pilot behavior, documented).
- Admin MFA remains a pre-launch requirement (D2), not part of 9B.3.
- Customer `next build` ran from source; merchant/admin verified via `tsc` + container
  image builds in the dev deploy (all healthy).

**Next gate:** founder review → 9B.4 (offsite backup/DR) per roadmap. Production still NO-GO.
