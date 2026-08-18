# 🧪 Panduan Pengujian & Quality Assurance — Saputra Rajut

Dokumen ini mendefinisikan matriks pengujian kualitas kode, prosedur validasi build end-to-end, dan panduan simulasi transaksi untuk Saputra Rajut.

---

## 1. Matriks Pengujian Otomatis

| Lapisan | Alat Pengujian | Perintah | Target Output |
|---|---|---|---|
| **Frontend Typecheck** | Nuxt TypeScript Check | `cd frontend && npx nuxi typecheck` | `0 error`, exit code 0 |
| **Frontend SSR Build** | Vite & Nitro Compiler | `cd frontend && npm run build` | `✨ Build complete!`, `.output/` terbuat |
| **Backend Static Analysis** | Go Vet | `cd backend && go vet ./...` | `0 warning/error` |
| **Backend Unit Tests** | Go Test | `cd backend && go test -v ./...` | Semua unit test `PASS` |

---

## 2. Prosedur Pengujian Cepat (Pre-Commit / Pre-Deploy)

Jalankan rangkaian perintah berikut:

```powershell
# 1. Verifikasi Backend Go
cd "D:\Project\Saputra Rajoet\backend"
go vet ./...
go test -v ./...

# 2. Verifikasi Frontend Nuxt
cd "D:\Project\Saputra Rajoet\frontend"
npx nuxi typecheck
npm run build
```

---

## 3. Pengujian Integrasi Dashboard Admin (`/rahasia-admin`)

| Fitur | Skenario Uji | Kriteria Sukses |
|---|---|---|
| **Login Admin** | Masukkan `admin@saputrarajut.id` / `admin123` | Redirect ke `/rahasia-admin`, JWT token tersimpan di cookie / storage |
| **Dashboard Metrik** | Muat halaman beranda admin | 4 kartu metrik (Total Penjualan, Order Baru, Order Diproses, Stok Tipis) terisi data real dari database |
| **Pesanan Terbaru** | Cek baris tabel pada dashboard | Mengklik baris mengarahkan ke `/rahasia-admin/orders/:id` |
| **Filter Pesanan** | Pilih tab status (`Baru`, `Diproses`, `Dikirim`, dsb.) | Tabel memuat pesanan sesuai status tanpa reload halaman penuh |
| **Cetak Resi** | Klik Cetak Resi pada halaman detail order | Halaman cetak label `/rahasia-admin/cetak-resi/:id` terbuka dengan format thermal 100x150mm |
| **Export CSV** | Klik tombol Export CSV | File CSV transaksi berhasil diunduh dengan struktur kolom lengkap |
| **Katalog Produk** | Tambah stok / Ubah status / Hapus | State produk di database terupdate secara instan |
| **Pengaturan Brand** | Ganti nama toko / Upload logo baru | Logo dan info baru langsung tersinkronisasi ke Header dan Footer storefront |

---

## 4. Panduan Simulasi Gateway Pembayaran Midtrans (Sandbox)

> [!WARNING]
> Seluruh alur simulasi dan endpoint di bawah ini **HANYA BERLAKU DI ENVIRONMENT SANDBOX** (`https://api.sandbox.midtrans.com` / `https://simulator.sandbox.midtrans.com`).

### 1. Virtual Account (BCA, BNI, BRI, Permata, CIMB Niaga)
1. Kunjungi simulator web resmi Midtrans:
   - **BCA VA**: `https://simulator.sandbox.midtrans.com/bca/va/index`
   - **BNI VA**: `https://simulator.sandbox.midtrans.com/bni/va/index`
   - **BRI VA**: `https://simulator.sandbox.midtrans.com/bri/va/index`
   - **Permata VA**: `https://simulator.sandbox.midtrans.com/permata/va/index`
2. Masukkan **Nomor Virtual Account** yang muncul di halaman konfirmasi pesanan `/checkout/success`.
3. Klik tombol **Inquire & Pay**.
4. Midtrans akan memproses transaksi dan mengirimkan webhook HTTP POST ke `/api/webhooks/midtrans`, mengubah status pesanan menjadi `Dibayar`.

### 2. Mandiri E-Channel (Livin' Bill Payment)
1. Kunjungi: `https://simulator.sandbox.midtrans.com/mandiri/bill/index`
2. Masukkan **Bill Key** yang tertera di halaman konfirmasi pesanan (Biller Code: `70012`).
3. Klik **Inquire & Pay**.

### 3. GoPay & ShopeePay (E-Wallet)
1. Di halaman konfirmasi `/checkout/success`, klik tombol **"Buka Aplikasi Pembayaran"**.
2. Di lingkungan sandbox, URL tersebut akan membuka halaman Simulator Web Midtrans GoPay / ShopeePay.
3. Masukkan PIN simulasi (misal `123456`) dan klik **Pay**.

### 4. QRIS Standar Nasional
1. Di halaman konfirmasi `/checkout/success`, pindai QR Code yang ditampilkan menggunakan scanner simulator:
   - Kunjungi `https://simulator.sandbox.midtrans.com/qris/index`
2. Masukkan **QR String** atau **Order ID** transaksi.
3. Klik **Simulate Payment**.

### 5. Kartu Kredit / Debit Online (3D Secure)

| Skenario | Nomor Kartu | Masa Berlaku | CVV | OTP 3D Secure | Hasil yang Diharapkan |
|---|---|---|---|---|---|
| **Sukses (Capture + Accept)** | `4811 1111 1111 1114` | MM: `12`, YY: `28` | `123` | `112233` | Lunas (`Dibayar`) |
| **Fraud Challenge** | `4811 1111 1111 1122` | MM: `12`, YY: `28` | `123` | `112233` | Pending Review (`unpaid`) |
| **Ditolak Bank (Deny)** | `4811 1111 1111 1130` | MM: `12`, YY: `28` | `123` | `112233` | Gagal (`Dibatalkan`) |
