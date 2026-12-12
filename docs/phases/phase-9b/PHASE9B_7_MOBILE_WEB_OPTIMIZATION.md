# PHASE 9B.7 — MOBILE & WEB OPTIMIZATION (EVIDENCE)

**Date:** 12 December 2026 · **Branch:** `abashyaka-dev-16-production`
**Scope:** measured, low-risk optimizations only (audit §7). No behavior changes.

## Mobile (Pixel_8 emulator-5554, release build)

| Build | Size |
|---|---|
| debug universal (existing QA artifact) | 222.2 MB |
| release arm64-v8a split | 58.1 MB |
| release x86_64 split | 59.7 MB |
| release armeabi-v7a split | 56.0 MB |

Release splits are **~73% smaller** than the debug universal APK (tree-shaking + per-ABI).
Production distribution should ship per-ABI splits (Play App Bundles supersede this at launch).

**Build defect found + fixed:** a stale git-tracked `GeneratedPluginRegistrant.java` from a
debug build broke release compilation (`integration_test` plugin package missing in release).
Deleting + untracking it fixed the release build but broke subsequent `--no-pub` debug builds
(engine crash: `ClassNotFoundException: GeneratedPluginRegistrant` — the tool only regenerates
it during pub get / full builds). **Corrected:** registrant restored + re-tracked (force-added,
`.gitignore` entry removed); debug APK rebuilt, installed on all three emulators, processes
verified alive. Lesson recorded: with the authoritative `--no-pub` build command, the tracked
registrant is load-bearing — regenerate via `flutter pub get` after dependency changes.
(Release here uses the debug signing key — measurement only; production signing is a
launch-gate item with the keystore kept off-repo.)

**Startup (emulator, `am start -W` WaitTime):** cold 2881/2073/2067/1769ms (median ~2.1s),
warm 1756/2155ms — emulator variance dominates; treated as smoke-level evidence only.
**Frames (gfxinfo, emulator software rendering):** post-reset window 546 frames, 66.9% janky —
**not hardware-representative** (emulator GPU emulation); recorded for honesty, no conclusion
drawn. Real-device profiling (Pixel-class hardware, Android vitals) remains a launch item.
Image disk cache was already in place (audit §7 ✓ verified in code paths), unchanged.

## Web

**next/image migration (customer-web, the public surface):** 7 raw `<img>` sites converted to
`next/image` (`fill`+`sizes` in existing relative containers; fixed-size for doctor/cart thumbs;
`priority` for LCP banner/business cover): `components/cards.tsx` ×2, `components/ProductCard.tsx`,
`components/BannerCarousel.tsx`, `app/businesses/[id]/page.tsx` ×2, `app/cart/page.tsx`,
`app/doctors/[id]/page.tsx`. Measured through the optimizer endpoint:
unsplash sample **52,107B → 19,666B (−62%)** at w=640. Merchant/admin already used next/image
in one component each; their remaining raw `<img>` sites (5 + 3, authenticated low-traffic
surfaces) are documented follow-ups, not migrated blindly this pass.

**Optimizer host restriction:** all three `next.config` `images.remotePatterns` narrowed from
wildcard `**` (open-proxy risk) to `api.abashyaka.com`, `images.unsplash.com`, `**.abashyaka.com`.

**Indexation policy (audit §7 gap, closed):**
- `X-Robots-Tag: noindex, nofollow` on all routes of all three portals, gated by
  `NEXT_PUBLIC_INDEXABLE=true` (flip at production launch, 9B.8 builds).
- `public/robots.txt` (`Disallow: /`) in all three apps.
- Customer `app/sitemap.ts`: static core routes + business pages discovered server-side
  (fail-soft to static-only). Verified live: `/customer/robots.txt` and `/customer/sitemap.xml` serve correctly.

**Metadata:** all three root layouts already export title metadata (audit's "customer only"
note was stale) — no change needed. Dark-mode toggle remains **deferred**: customer-web dark
classes are only partially wired (audit §7) and exposing a toggle without a full visual pass
would ship a broken-looking mode; needs its own QA'd stage.

**Nginx resilience fix (found during deploy):** the 9B.6 admin keepalive upstream caused 502s
after the admin container changed IP (pooled upstreams resolve once at startup). Admin now uses
the resolver+variable pattern (same as merchant/customer); the API pool keeps the measured win,
with a conf comment mandating nginx reload after api recreation. All faces verified 200 after.

## Verification

- Webs: `tsc --noEmit` ×3 clean; `next build` ×3 PASS; dev containers rebuilt/redeployed;
  robots/sitemap/noindex/CSP live-verified; merchant/admin/customer entry pages 200.
- Mobile: `flutter analyze` exit 0 (84 baseline infos), `flutter test` **249/249**;
  release APK installed + launched + scrolled on emulator-5554.
- CSP note: `next/image` responses are same-origin (`/_next/image`) — existing CSP covers them
  (`img-src 'self'`), no policy change needed; optimizer fetches originate server-side.

## Deferred (explicit)

- Real-hardware startup/frame profiling + Play App Bundle + release signing (launch gate).
- Merchant/admin raw-`<img>` migrations (8 sites) and any remaining LCP tuning from field data.
- Dark-mode completion + toggle (needs full visual QA pass).
- Server-side responsive image variants for API-hosted media (bigger backend feature; the
  optimizer now covers client-side resizing for migrated surfaces).
