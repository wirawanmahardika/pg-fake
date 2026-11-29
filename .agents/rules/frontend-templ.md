# Frontend Rules (`a-h/templ` + Tailwind + HTMX + Alpine.js)

Aturan khusus untuk seluruh komponen UI di `internal/platform/ui/` dan `internal/modules/*/ui/` serta aset statis di `assets/`.

---

## 1. Templ & HTML Rendering
- **No HTML Strings in Go:** Seluruh markup HTML/partial wajib ditulis di file `.templ`. Dilarang merangkai HTML menggunakan `fmt.Sprintf` atau string literal di handler Go.
- **Komponen UI Konsisten (DaisyUI):** Gunakan **DaisyUI** (`@plugin "daisyui"` di `assets/css/input.css`) beserta semantic class-nya (`btn`, `card`, `badge`, `input`, `select`, `table`, `modal`, `alert`, `menu`, `drawer`, `stats`, `navbar`, `mockup-code`, dll.) dan komponen dasar dari `internal/platform/ui/components/` agar tampilan dashboard & checkout seragam, bersih, dan mendukung theme `light` / `dark` melalui atribut `data-theme`.
---

## 2. Aset Statis & Single Binary
- **Zero External CDN:** Seluruh aset (`app.css`, `htmx.min.js`, `alpine.min.js`, `snap.js`) wajib di-*bundle* lokal dan di-embed menggunakan `go:embed` di package `assets`.

---

## 3. HTMX & Alpine.js
- **HTMX vs Full Page:** Pisahkan atau deteksi header `HX-Request` secara rapi agar endpoint yang dipanggil HTMX hanya me-render *partial component* yang dibutuhkan, bukan seluruh layout halaman.
- **Alpine.js:** Gunakan hanya untuk *client-side state* ringan (modal, dropdown, copy-to-clipboard, countdown timer). Logic bisnis tetap di server.
