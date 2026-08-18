# Panduan Pengujian Gateway Pembayaran Midtrans (Sandbox & Simulation)

Dokumen ini menjelaskan alur pengujian manual untuk setiap metode pembayaran Midtrans Core API pada lingkungan pengembangan (Sandbox/Development) untuk Saputra Rajut.

> [!WARNING]
> Seluruh alur simulasi dan endpoint di bawah ini **HANYA BERLAKU DI ENVIRONMENT SANDBOX** (`https://api.sandbox.midtrans.com` / `https://simulator.sandbox.midtrans.com`) dan **TIDAK BOLEH** dijalankan pada server atau data transaksi Production (`https://api.midtrans.com`).

---

## 1. Virtual Account (BCA, BNI, BRI, Permata, CIMB Niaga)

Setelah pesanan dibuat melalui checkout web, Virtual Account akan otomatis diterbitkan. Untuk mensimulasikan pelunasan VA:

### Opsi A: Menggunakan Midtrans Simulator Web UI
1. Kunjungi simulator web resmi Midtrans:
   - **BCA VA**: `https://simulator.sandbox.midtrans.com/bca/va/index`
   - **BNI VA**: `https://simulator.sandbox.midtrans.com/bni/va/index`
   - **BRI VA**: `https://simulator.sandbox.midtrans.com/bri/va/index`
   - **Permata VA**: `https://simulator.sandbox.midtrans.com/permata/va/index`
2. Masukkan **Nomor Virtual Account** yang muncul di halaman konfirmasi pesanan `/checkout/success`.
3. Klik tombol **Inquire & Pay**.
4. Midtrans akan memproses transaksi dan mengirimkan webhook HTTP POST ke `/api/webhooks/midtrans`, mengubah status pesanan menjadi `Dibayar` dan menerbitkan resi otomatis.

### Opsi B: Menggunakan REST API Simulator
Kirim HTTP POST request dengan Basic Auth Server Key:
```bash
curl -X POST https://api.sandbox.midtrans.com/v2/bca/payment \
  -H "Authorization: Basic <BASE64_SERVER_KEY:>" \
  -H "Content-Type: application/json" \
  -d '{"va_number": "88012XXXXXXXXX"}'
```

---

## 2. Mandiri E-Channel (Livin' Bill Payment)

Mandiri E-Channel menggunakan kombinasi **Kode Perusahaan (Biller Code: `70012`)** dan **Nomor Tagihan (Bill Key)**.

### Cara Simulasi:
1. Kunjungi: `https://simulator.sandbox.midtrans.com/mandiri/bill/index`
2. Masukkan **Bill Key** yang tertera di halaman konfirmasi pesanan (atau `biller_code: 70012`).
3. Klik **Inquire & Pay**.
4. Webhook akan mengonfirmasi pembayaran lunas (`settlement`).

---

## 3. GoPay & ShopeePay (E-Wallet)

Pada saat transaksi GoPay / ShopeePay dibuat, Midtrans mengembalikan URL `deeplink-redirect` dan `generate-qr-code` dalam array `actions`.

### Cara Simulasi:
1. Di halaman konfirmasi `/checkout/success`, klik tombol **"Buka Aplikasi Pembayaran"** (atau buka URL `deeplink-redirect` dari respon charge).
2. Di lingkungan sandbox, URL tersebut akan membuka halaman Simulator Web Midtrans GoPay / ShopeePay.
3. Masukkan PIN simulasi (misal `123456`) dan klik **Pay**.
4. Midtrans akan memicu notifikasi webhook real-time ke backend toko.

---

## 4. QRIS Standar Nasional

1. Di halaman konfirmasi `/checkout/success`, pindai QR Code yang ditampilkan menggunakan scanner simulator Midtrans:
   - Kunjungi `https://simulator.sandbox.midtrans.com/qris/index`
2. Masukkan **QR String** atau **Order ID** transaksi.
3. Klik **Simulate Payment**.
4. Transaksi QRIS akan berubah menjadi `settlement` dan memicu penerbitan resi ekspedisi.

---

## 5. Kartu Kredit / Debit Online (3D Secure)

Midtrans menyediakan nomor kartu uji coba khusus sandbox:

| Skenario | Nomor Kartu | Masa Berlaku | CVV | OTP 3D Secure | Hasil yang Diharapkan |
|---|---|---|---|---|---|
| **Sukses (Capture + Accept)** | `4811 1111 1111 1114` | MM: `12`, YY: `28` | `123` | `112233` | Lunas (`Dibayar`) |
| **Fraud Challenge** | `4811 1111 1111 1122` | MM: `12`, YY: `28` | `123` | `112233` | Pending Review (`unpaid`) |
| **Ditolak Bank (Deny)** | `4811 1111 1111 1130` | MM: `12`, YY: `28` | `123` | `112233` | Gagal (`Dibatalkan`) |

### Alur 3D Secure:
1. Masukkan data kartu di halaman `/checkout`.
2. Klik **Bayar Sekarang**.
3. Modal 3D Secure OTP in-page akan terbuka.
4. Masukkan kode OTP `112233` dan klik Submit.
5. Transaksi berhasil ditokenisasi dan diverifikasi lunas.

---

## 6. Verifikasi Status Real-Time di UI

Setelah melakukan simulasi pembayaran melalui salah satu cara di atas:
1. Kembali ke halaman konfirmasi `/checkout/success`.
2. Klik tombol **"Cek Status Pembayaran"**.
3. UI akan secara otomatis menampilkan status **"LUNAS (Auto-Verified)"** beserta nomor resi pengiriman otomatis.
