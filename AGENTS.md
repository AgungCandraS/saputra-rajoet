# AGENTS.md — Saputra Rajoet

Guidelines for AI coding agents (Kilo, Copilot, Cursor, etc.) working in this repository.

---

## Project Overview

**Saputra Rajoet** is a full-stack e-commerce website with a **Nuxt 4** frontend and a **Go** (Fiber) backend. The business focus is Indonesian textiles/knitting. The site is fully in **Bahasa Indonesia** and includes product catalog, order tracking, wholesale packages, cart, wishlist, contact features, and an admin dashboard.

---

## Tech Stack

| Layer | Technology |
|---|---|
| Frontend | Nuxt 4 (TypeScript, Tailwind CSS, Pinia, VeeValidate) |
| Backend | Go (Fiber framework, PostgreSQL) |
| Rendering | SSR enabled (`ssr: true`) |

---

## Directory Structure

```
D:\Project\Saputra Rajoet\
├── backend/                 # Go backend (Fiber)
│   ├── cmd/server/          # Main entry point
│   ├── internal/            # Domain, handlers, middleware, store
│   └── data/                # Seed JSON files
├── frontend/                # Nuxt 4 frontend
│   └── app/                 # Nuxt source code
│       ├── components/      # layout/, product/, skeleton/, ui/
│       ├── composables/     # Auth, orders, products, etc.
│       ├── pages/           # Catalog, checkout, admin, etc.
│       └── stores/          # Pinia stores
└── package.json
```

---

## Environment Variables

Root `.env` required:

```env
NUXT_PUBLIC_BASE_URL=http://localhost:8080
NUXT_PUBLIC_WHATSAPP=6281234567890
NUXT_PUBLIC_WHATSAPP_DISPLAY=+62 812-3456-7890
```

---

## Development Commands

```bash
# Frontend
cd frontend && npm install && npm run dev

# Backend
cd backend && go run cmd/server/main.go
```

---

## Coding Conventions

### General
- **Language**: All UI text, page names, routes, and user-facing copy must be in **Bahasa Indonesia**.
- **Frontend**: Nuxt 4 (TypeScript). Use `~/` aliases.
- **Backend**: Go (Fiber). Centralized internal/ package structure.

### Components
- Use `<NuxtImg>` for all images.
- Reusable UI primitives in `frontend/app/components/ui/`.

### State & Composables
- Frontend: Pinia for global state.
- Backend: Follow `internal/` domain-driven design.

### Styling
- Tailwind CSS utility classes only. Global styles in `frontend/app/assets/css/main.css`.

### SEO & Meta
- Site language is `id` (Indonesian); keep `<html lang="id">`.

---

## What Agents Should NOT Do

- Do NOT switch the UI language away from Bahasa Indonesia.
- Do NOT commit `.env` or any secrets.
- Do NOT disable SSR.
- Do NOT write plain JavaScript files (`.js`) — use TypeScript.
- Do NOT use `@apply` in component `<style>` blocks.
- Do NOT use hardcoded mockup/dummy data in the admin dashboard panel — always integrate with the real Go Fiber & PostgreSQL backend API.
- Do NOT deviate from "The Gauge Grid" design system tokens (Wool White `#FBF9F4`, Deep Indigo `#1B2A41`, Burnt Henna `#8E3B2E`, Bricolage Grotesque, Plus Jakarta Sans, JetBrains Mono).
