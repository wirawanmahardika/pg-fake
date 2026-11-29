# Midtrans Domain & Payment Rules

Aturan khusus untuk modul `merchant`, `payment`, dan `webhook` agar perilaku `pg-fake` kompatibel dengan Midtrans.

---

## 1. Autentikasi & Format Error API
- Endpoint merchant (`/snap/v1/*` dan `/v2/*`) wajib divalidasi dengan `Basic Auth` menggunakan `Server Key` (`base64(server_key + ":")`) milik merchant yang berstatus `is_active = true`.
- Endpoint `/snap/v1/*` dan `/v2/*` wajib mengembalikan respons error JSON yang kompatibel dengan struktur Midtrans (`status_code`, `status_message` / `error_messages`).

---

## 2. State Machine Transaksi
- Status final (`settlement`, `capture`, `deny`, `cancel`, `expire`) bersifat **immutable** (tidak dapat diubah lagi ke status lain).
- Transisi yang tidak valid harus ditolak dengan sentinel error eksplisit (`ErrInvalidStateTransition`).
- Perubahan status transaksi wajib dibungkus dalam `db.Transaction(...)`.

---

## 3. Signature Key & Format Nominal
- Rumus wajib `signature_key`:
  `SHA512(order_id + status_code + gross_amount + server_key)`
- Format `gross_amount` pada payload JSON dan kalkulasi hash harus konsisten (contoh: `"100000.00"`).

---

## 4. Webhook Engine
- Pengiriman webhook berjalan secara **asinkron** (goroutine) agar tidak memblokir respons API atau UI Checkout.
- Setiap percobaan pengiriman (sukses maupun gagal) wajib dicatat di tabel `webhook_logs`.
- Terapkan batas *timeout* HTTP client (misal 10 detik) agar goroutine tidak menggantung.
