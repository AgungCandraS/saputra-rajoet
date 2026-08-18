# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**Saputra Rajut** is an SSR e-commerce site for an Indonesian textile/knitting business. Monorepo:

- `frontend/` — Nuxt 4 + TypeScript storefront **and** hidden admin panel. All active work happens here.
- `backend/` — Go API, scaffolding only (just a `README.md`); not yet implemented.

The site is fully in **Bahasa Indonesia** — all UI copy, page names, and routes must stay in Indonesian. See also `AGENTS.md` (agent guidelines) at the repo root.

## Commands

Run everything from `frontend/`:

```bash
cd frontend
npm install        # postinstall runs `nuxt prepare`
npm run dev        # dev server at http://localhost:3000
npm run build      # production build (nuxt build)
npm run preview    # preview the production build
npm run generate   # static site generation
```

There is **no test runner and no linter configured** in this repo.

Environment: `.env` at the repo root and `frontend/.env` both hold the same public runtime config (`NUXT_PUBLIC_BASE_URL`, `NUXT_PUBLIC_WHATSAPP`, `NUXT_PUBLIC_WHATSAPP_DISPLAY`), read via `useRuntimeConfig().public`.

## Architecture

### Everything is mock data — the Go backend is not wired up yet

`app/services/api.ts` is a thin fetch wrapper that returns in-memory mock data (in `app/data/`) with simulated network delays. Its header comment documents the integration path: to wire the real Go backend, replace each function body with `$fetch(`${baseUrl}/api/...`)`; composables, components, and pages stay unchanged.

### Two frontends in one Nuxt app

- **Public storefront** — pages under `katalog/`, `produk/[slug]`, `paket-grosir/`, `lacak-pesanan/`, `kontak/`, `tentang-kami/`, `wishlist/`, `checkout/`. `app.vue` renders `AppHeader` / `AppFooter` / `FloatingWhatsApp` around them.
- **Hidden admin panel** — `rahasia-admin/` routes. `app.vue` renders admin pages in a bare `<main>` (no `AppHeader`/`AppFooter`/`FloatingWhatsApp`) when `route.path` starts with `/rahasia-admin`; each admin page wraps its own content in the `AdminLayout` component (sidebar + chrome) from `app/components/layout/AdminLayout.vue`. `middleware/admin.ts` guards the panel using the `adminAuth` Pinia store — a client-side flag only; there is **no real authentication or backend session** (login accepts any credentials; `rememberMe` just controls localStorage persistence).

### Two parallel data layers

- **Storefront** flows through composables (`useProducts`, `useOrders`, `useCart`, `useWholesale`, `useWishlist`) → `services/api.ts` → mock data.
- **Admin** flows through dedicated `useAdmin*` composables (`useAdminStats`, `useAdminOrders`, `useAdminProducts`, `useAdminResellers`) that hold **module-scoped in-memory state** (e.g. `useAdminProducts.ts` defines its own product list with a seeded draft). Admin CRUD mutates those refs directly and is **not** routed through `services/api.ts`.

### State management

Pinia stores in `app/stores/` (`cart`, `wishlist`, `settings`, `adminAuth`), persisted to `localStorage` via `pinia-plugin-persistedstate` (registered in the client-only `plugins/pinia-persist.client.ts`). `settings` holds the editable site profile (name, tagline, address, WhatsApp number, courier list) that the admin settings page reads and writes.

### Design system — "The Gauge Grid"

The design language ("Tactile Modernism", artisanal-knitting inspired) is defined in `.design/DESIGN.MD` and encoded as Tailwind tokens in `frontend/tailwind.config.ts`:

- **No shadows** — depth via tonal layering and 1px `outline-variant` borders; hover is a soft "squeeze" (slight scale-down), not a shadow lift.
- **Brand aliases**: `deep-indigo` (primary/typography), `burnt-henna` (CTA buttons), `raw-flax` (dividers/stitch motifs), `sage-thread` (tags/success), `wool-white` (canvas). The full Material color system (`surface`, `primary-container`, etc.) is also available.
- **Typography**: `font-display` = Bricolage Grotesque (headings), `font-body`/`font-sans` = Plus Jakarta Sans. Predefined `text-display-lg` … `text-label-sm` sizes.
- **Radii**: `rounded-sm`/`DEFAULT` = 12px (inputs/buttons), `rounded-lg` = 24px (product cards/containers), `rounded-full` for status chips.
- Stitch-motif background utilities: `bg-stitch-dot`, `bg-stitch-x`.

`.design/` also holds per-page static design previews (`code.html` + `screen.png` per folder) exported from the design tool — visual references only, not part of the Nuxt build.

## Coding Conventions

- TypeScript only (`.ts`/`.vue`) — no `.js` files. Shared types in `app/types/index.ts`.
- `~/` alias points at `app/`. Components are registered by filename (Nuxt `pathPrefix: false`), so use `<AppButton>` in templates, not `<UiAppButton>`.
- Use `<NuxtImg>` for all images — never raw `<img>`.
- Tailwind utility classes in templates only; no inline `<style>` blocks and no `@apply`.
- GSAP for complex scroll/timeline animations; Motion-V (`@vueuse/motion` via `v-motion`) for component-level transitions.
- Every page sets `useSeoMeta()` with a meaningful title (title template is `%s — Saputra Rajut`) and description; keep `<html lang="id">` intact.
- Do not disable SSR (`ssr: true`). `experimental.appManifest` is off — don't rely on it. Don't change `compatibilityDate` unless upgrading Nuxt intentionally.
- Don't add a dependency when an existing package already covers the functionality.

## Backend

`backend/` is an empty Go scaffold. `.gitignore` already excludes Go artifacts (`backend/bin/`, `*.exe`, `vendor/`). There are no backend conventions to follow yet — check `frontend/` patterns if you need to add Go code that must talk to the Nuxt app.
