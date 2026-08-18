# Saputra Rajut — Go Backend API

REST API for the Nuxt storefront (`/frontend`). Built with **Fiber**, **GORM**, and **PostgreSQL** (Laragon-friendly).

## Stack

| Piece | Choice |
|---|---|
| HTTP | Fiber v2 |
| ORM | GORM |
| DB | PostgreSQL 14+ (Laragon default or Docker) |
| Auth (admin, later) | JWT HS256 |
| Seed | JSON files in `data/` on empty DB |

## Monorepo layout

```
/
├── frontend/   # Nuxt 4 app
└── backend/    # this service
```

Frontend calls `runtimeConfig.public.baseUrl` + paths from `app/services/api.ts`:

| Method | Path | Response shape |
|---|---|---|
| GET | `/api/products` | `{ data: Product[], meta: { total, page, limit } }` |
| GET | `/api/products/featured` | `Product[]` |
| GET | `/api/products/:slug` | `Product` |
| GET | `/api/categories` | `Category[]` |
| GET | `/api/wholesale` | `WholesaleTier[]` |
| GET | `/api/orders/track?orderNumber&emailOrWa` | `Order` |
| POST | `/api/orders` | `Order` (201) |
| POST | `/api/contact` | `{ success: true }` |
| GET | `/health` or `/api/health` | `{ status, service }` |

## Quick start (Laragon)

1. Start **PostgreSQL** in Laragon.
2. Create database:

```sql
CREATE DATABASE saputra_rajut;
```

3. Configure env:

```bash
cd backend
cp .env.example .env
# edit DATABASE_URL if your Laragon password is not "postgres"
```

Default DSN (empty/local Laragon often uses user `postgres` / password `postgres` or empty):

```
DATABASE_URL=host=localhost user=postgres password=postgres dbname=saputra_rajut port=5432 sslmode=disable TimeZone=Asia/Jakarta
```

4. Run:

```bash
go mod tidy
go run ./cmd/server
```

API: `http://localhost:8080`  
On first boot with an empty products table, seed JSON is loaded automatically.

## Docker

```bash
cd backend
docker compose up --build
```

Brings up Postgres + API on port 8080.

## Project structure

```
backend/
├── cmd/server/main.go          # entrypoint
├── internal/
│   ├── config/                 # env config
│   ├── domain/                 # GORM models (match frontend types)
│   ├── handlers/               # Fiber route handlers
│   ├── middleware/             # JWT helpers (admin)
│   └── store/                  # Postgres repository
├── data/                       # seed-*.json
├── .env.example
├── Dockerfile
└── docker-compose.yml
```

## Notes

- Product / order / category IDs are **strings** (`prod-001`, `ord-001`, …) so they match the Nuxt types.
- Array fields (`images`, `sizes`, `perks`, …) are stored as **JSONB**.
- CORS defaults to `http://localhost:3000` for the Nuxt dev server.
- Change `JWT_SECRET` and admin credentials before any real deploy.
