# 🧶 Saputra Rajut — Platform E-Commerce & ERP Rajut Artisanal

**Saputra Rajut** adalah platform e-commerce dan sistem manajemen pesanan (ERP) full-stack untuk produsen pakaian dan kriya rajut premium asal Bandung, Jawa Barat. Dibangun dengan arsitektur monorepo berkinerja tinggi menggunakan **Nuxt 4** (SSR) di sisi frontend dan **Go (Fiber)** + **PostgreSQL** di sisi backend.

---

## 🏛️ Arsitektur Monorepo

```
D:\Project\Saputra Rajoet\
├── backend/                       # Go (Fiber framework) & PostgreSQL ORM (GORM)
│   ├── cmd/server/main.go         # Entry point server HTTP API
│   ├── internal/
│   │   ├── config/                # Konfigurasi environment (Port, DB URL, Midtrans, Biteship)
│   │   ├── domain/                # Model data & entity domain (GORM structs)
│   │   ├── handlers/              # Fiber HTTP route handlers & endpoints
│   │   ├── middleware/            # JWT Auth & Security middleware
│   │   ├── payment/               # Gateway Midtrans (Snap, Core API, Webhook)
│   │   ├── shipping/              # Integrasi Biteship (Rates, Booking, Live Tracking)
│   │   └── store/                 # PostgreSQL Store layer & Database Seed
│   └── data/                      # File seed default (JSON)
├── frontend/                      # Nuxt 4 Frontend & Admin Dashboard Panel
│   └── app/
│       ├── assets/css/main.css    # Tailwind CSS & Token Desain "The Gauge Grid"
│       ├── components/            # UI Primitives, Layouts, Cards, Brand Logos
│       ├── composables/           # State logic, API data fetchers, Toast
│       ├── layouts/               # Default storefront layout & Admin ERP layout
│       ├── pages/                 # Rute halaman publik (Katalog, Grosir, Checkout)
│       │   └── rahasia-admin/     # Portal panel manajemen admin rahasia
│       ├── services/api.ts        # Client API SDK terpusat
│       ├── stores/                # Pinia stores (Cart, Auth, Products, Wishlist)
│       └── types/                 # Definisi TypeScript komprehensif
├── .env.example                   # Template konfigurasi environment
├── AGENTS.md                      # Panduan & aturan konvensi pengembangan
├── TESTING.md                     # Panduan pengujian sistem (Typecheck, Build, Vet)
└── package.json
```

---

## 🎨 Sistem Desain: *The Gauge Grid (Tactile Modernism)*

Sistem antarmuka Saputra Rajut dirancang khusus mencerminkan identitas kriya rajutan tekstil lokal yang hangat, terstruktur, dan presisi:

- **Kanvas / Surface**: Wool White (`#FBF9F4` / `#F9F7F2`)
- **Struktur & Teks Utama**: Deep Indigo (`#1B2A41` / `#2C3E50`)
- **Aksen Aksi / CTA**: Burnt Henna / Terracotta (`#8E3B2E` / `#9A4436`)
- **Garis & Pembatas**: Raw Flax (`#D6C7A1`) & Sage Thread (`#7D8471`)
- **Tipografi**:
  - Headings / Display: *Bricolage Grotesque*
  - Body & Form: *Plus Jakarta Sans*
  - Harga & Data Kode: *JetBrains Mono*

---

## 🚀 Panduan Memulai Development

### 1. Prasyarat Sistem
- **Node.js** v18+ & **npm**
- **Go** v1.21+
- **PostgreSQL** 14+ aktif berjalan secara lokal atau container Docker

### 2. Konfigurasi Lingkungan (`.env`)
Salin file template konfigurasi:
```bash
cp .env.example .env
```

Isi variabel utama:
```env
# Backend & Database
PORT=8080
ENV=development
DATABASE_URL=postgres://postgres:postgres@localhost:5432/saputra_rajut?sslmode=disable

# Frontend
NUXT_PUBLIC_BASE_URL=http://localhost:8080
NUXT_PUBLIC_WHATSAPP=6281234567890
NUXT_PUBLIC_WHATSAPP_DISPLAY=+62 812-3456-7890

# Payment & Shipping Gateways (Opsional untuk development)
MIDTRANS_SERVER_KEY=SB-Mid-server-...
MIDTRANS_CLIENT_KEY=SB-Mid-client-...
BITESHIP_API_KEY=biteship_test.eyJ...
```

### 3. Menjalankan Backend (Go Fiber)
```bash
cd backend
go run cmd/server/main.go
```
*Backend akan otomatis melakukan AutoMigrate tabel PostgreSQL dan menginjeksi data seed awal (produk, tier grosir, pengaturan brand).*

### 4. Menjalankan Frontend (Nuxt 4)
```bash
cd frontend
npm install
npm run dev
```
Akses di browser:
- **Etalase Toko**: [http://localhost:3000](http://localhost:3000)
- **Portal Admin**: [http://localhost:3000/rahasia-admin](http://localhost:3000/rahasia-admin)

---

## 🔐 Kredensial Admin Default

| Parameter | Nilai Default |
|---|---|
| **URL Login** | `/rahasia-admin/login` |
| **Email** | `admin@saputrarajut.id` |
| **Password** | `admin123` |

---

## 🔌 Referensi Endpoint API Utama

### Storefront Publik
- `GET /api/products` — Daftar katalog produk dengan filter kategori, warna, ukuran, dan pencarian.
- `GET /api/products/:slug` — Detail spesifikasi produk, stok, dan panduan gauge rajut.
- `GET /api/categories` — Daftar kategori pakaian rajut.
- `GET /api/wholesale/tiers` — Daftar tier paket harga grosir & diskon kuantitas.
- `POST /api/shipping/rates` — Perhitungan estimasi tarif ekspedisi resmi (J&T, SiCepat, JNE, Pos).
- `POST /api/orders` — Checkout pesanan otomatis terintegrasi pembayaran Midtrans.
- `GET /api/orders/track` — Pelacakan status pesanan berdasarkan nomor order / invoice.

### Portal Admin ERP (`/api/admin/*`)
- `POST /api/admin/auth/login` — Autentikasi staf admin & penerbitan JWT token.
- `GET /api/admin/stats` — Agregasi metrik live (Total Penjualan, Order Baru, Order Diproses, Stok Tipis).
- `GET /api/admin/analytics/overview` — Ringkasan analitik omzet, rasio eceran vs grosir, grafik tren harian, dan ranking produk.
- `GET /api/admin/orders` — Manajemen pesanan terverifikasi dengan filter status & pencarian.
- `PUT /api/admin/orders/:id/status` — Pembaruan status pesanan (`Baru`, `Diproses`, `Dikirim`, `Selesai`, `Dibatalkan`).
- `POST /api/admin/orders/:id/attach-resi` — Pemasangan nomor resi pengiriman kurir.
- `GET /api/admin/reports/export-csv` — Unduh rekap CSV transaksi pesanan untuk audit pembukuan.
- `GET /api/admin/products` & `POST /api/admin/products` — CRUD katalog pakaian rajut & manajemen inventori.
- `GET /api/admin/customers` — Direktori pelanggan retail & mitra reseller.
- `GET /api/admin/discounts` — Manajemen kode voucher promosi toko.
- `PUT /api/admin/settings` — Pengaturan identitas toko, nomor WA, logo merek, dan ekspedisi aktif.

---

## 🛡️ Pengujian & Kualitas Kode

Jalankan perintah berikut untuk memastikan integritas sistem sebelum rilis:

```bash
# Validasi Type & Compile Nuxt
cd frontend && npx nuxi typecheck && npm run build

# Validasi Go Backend
cd backend && go vet ./... && go test ./...
```
