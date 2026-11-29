# Project Rules — `pg-fake`

Aturan utama untuk pengembangan **pg-fake** (fake payment gateway kompatibel Midtrans dengan arsitektur Modular Monolith + Feature-Based).

---

## 1. Arsitektur & Batasan Modul (Modular Monolith)
- **Pemisahan Layer:**
  - `internal/platform/` hanya berisi infrastruktur bersama (`config`, `database`, `middleware`, shared `ui` primitives). **Dilarang** mengimpor package dari `internal/modules/`.
  - `internal/modules/<fitur>/` berisi seluruh kebutuhan fitur tersebut (`model.go`, `repository.go`, `service.go`, `handler*.go`, `ui/`).
- **Komunikasi Antar-Modul:**
  - Hindari *circular dependency* antar modul.
  - Ketergantungan antar modul (misal `payment` memicu `webhook` atau membaca `merchant`) harus didefinisikan melalui **interface kecil di modul pemanggil** (*consumer-defined interface*) dan di-wire di `cmd/server/main.go`.
- **Single Responsibility:**
  - `handler`: hanya menangani parsing request, validasi input dasar, memanggil `service`, dan mengembalikan response (`JSON` untuk API, `templ.Component` untuk Web/HTMX). Dilarang melakukan query DB langsung di handler.
  - `service`: berisi seluruh *business logic*, validasi aturan domain, dan *state machine*.
  - `repository`: hanya berisi operasi database (GORM).

---

## 2. Standar Kode Go & Error Handling
- **Idiomatic Go:** Wajib lolos `gofmt` dan `go vet ./...`. Gunakan *early return* untuk menjaga *nesting* tetap dangkal.
- **Sentinel Errors:** Definisikan domain error di masing-masing modul (misal `ErrTransactionNotFound`, `ErrInvalidStateTransition`, `ErrDuplicateOrderID`) agar handler bisa memetakan error ke HTTP status code secara konsisten.
- **Context Propagation:** Teruskan `context.Context` (`c.UserContext()` di Fiber) dari handler hingga ke repository (`db.WithContext(ctx)`) dan HTTP client webhook.
- **Komentar Kode:** Jelaskan *mengapa* (bukan sekadar mengulang *apa*), terutama pada aturan kompatibilitas Midtrans.

---

## 3. Database & Concurrency (SQLite + GORM)
- **Driver & Mode:** Gunakan `glebarez/sqlite` (CGO-free) dengan pragma `journal_mode=WAL` dan `busy_timeout=5000` agar mendukung *single binary* dan aman dari *database locked*.
- **Transaksi Atomik:** Perubahan status transaksi yang krusial wajib dibungkus dalam `db.Transaction(...)` agar konsisten.
- **Keamanan Query:** Dilarang melakukan penggabungan string SQL manual; selalu gunakan query builder / parameterized query dari GORM.

---

## 4. Testing & Definition of Done (DoD)
- **Unit Test Wajib:** Logic inti berikut wajib memiliki unit test:
  1. Kalkulasi `signature_key` Midtrans.
  2. Validasi transisi *state machine* transaksi (termasuk penolakan transisi dari status final).
  3. Parsing & validasi payload Snap API / Core API.
- **Integration Test:** Alur utama (Create Merchant -> Create Snap Transaction -> Pilih Metode & Simulasi Bayar -> Verifikasi Webhook terkirim dengan `httptest.Server`) harus diuji menggunakan SQLite `:memory:`.
- **DoD per Milestone:**
  - `templ generate` berhasil tanpa error.
  - Build CSS Tailwind berhasil tanpa error.
  - `go vet ./...` dan `go test ./...` lulus 100%.
  - Binary dapat di-compile dengan `CGO_ENABLED=0 go build`.

---

## 5. Alur Kerja Pengerjaan
- Kerjakan secara bertahap per *milestone* (Foundation -> Auth & Merchant -> Payment & Checkout -> Webhook & Expire Worker -> Final Build & Docs).
- Di setiap akhir *milestone*, laporkan file yang dibuat/diubah serta hasil eksekusi test sebelum melangkah ke milestone berikutnya.
