# pg-fake

Fake payment gateway **kompatibel Midtrans** untuk kebutuhan pengembangan dan demo aplikasi portofolio. Dikemas sebagai **single binary** menggunakan Go, Fiber, SQLite (`glebarez/sqlite` + GORM), `a-h/templ`, Tailwind CSS, HTMX, dan Alpine.js.

## Fitur Utama
- **Multi-Merchant:** Kelola banyak project portofolio dengan `Server Key`, `Client Key`, dan `Notification URL` masing-masing.
- **Midtrans-Compatible API:**
  - `POST /snap/v1/transactions` (Snap API)
  - `POST /v2/charge` (Core API: VA BCA/BNI/BRI/Mandiri/Permata, QRIS, GoPay, ShopeePay)
  - `GET /v2/{order_id}/status`, `POST /v2/{order_id}/cancel`, `POST /v2/{order_id}/expire`
  - `GET /snap/snap.js` (popup `window.snap.pay(token, callbacks)` opsional)
- **Snap Checkout UI & Simulator (`/pay/{token}`):** Pilih metode bayar, countdown timer, dan tombol simulasi (`Settlement`, `Deny`, `Expire`).
- **Webhook Engine:** Pengiriman asinkron dengan `signature_key` (`SHA512(order_id + status_code + gross_amount + server_key)`), auto-retry 3x, webhook logs, dan **Manual Retry**.
- **Auto-Expire Worker:** Mengubah transaksi `pending`/`created` yang melewati `expiry_time` menjadi `expire` secara otomatis.

## Menjalankan Aplikasi

```bash
# Build single binary
make build

# (Opsional) Seed data demo (2 merchant, 5 transaksi, webhook logs)
./bin/pg-fake --seed
# atau: make seed

# Jalankan
./bin/pg-fake
```

Akses Admin Dashboard di `http://localhost:8080/admin` (default login: `admin` / `admin123`).

### Environment Variables
| Variabel | Default | Keterangan |
| :--- | :--- | :--- |
| `PORT` | `8080` | Port HTTP server |
| `BASE_URL` | `http://localhost:8080` | Base URL publik untuk `redirect_url` Snap |
| `DB_PATH` | `pg-fake.db` | Lokasi file database SQLite |
| `ADMIN_USER` | `admin` | Username login Admin Dashboard |
| `ADMIN_PASSWORD` | `admin123` | Password login Admin Dashboard |
| `SESSION_SECRET` | `pg-fake-dev-secret-change-me` | Secret penandatangan cookie sesi admin |

## Testing

```bash
make vet
make test
```
