# Rencana implementasi: aplikasi stok grosir kelontong

## Tujuan utama

Pemilik toko grosir bisa mendaftar, mencatat barang masuk dan penjualan, lalu melihat stok dan labanya di dashboard. Semua dijalankan di laptop (lokal). Di sepanjang jalan, Anda (latar frontend) memahami dan menulis sendiri backend Go-nya: HTTP, database, transaksi, autentikasi, dan isolasi data antar toko.

Cara kerja setiap fase:
- **Konsep** yang dipelajari di fase itu.
- **Anda kerjakan**: bagian yang Anda ketik sendiri. Claude menjelaskan dan me-review, tidak menulis semuanya untuk Anda.
- **Cek**: satu tes atau perintah yang membuktikan fase itu selesai.

Sumber keputusan produk:
- Dokumen review: ["Rancangan aplikasi stok grosir kelontong — untuk review"](https://claude.ai/artifact/GU71sqSn8oPS9x3LgPBw2F) (fitur MVP, harga, HPP, alur layar, dashboard, tabel Hak akses)
- Dokumen teknis: ["Rancangan teknis aplikasi stok grosir"](https://claude.ai/artifact/Cdi7NmVKVcKSsbawQUMLL3) (peta menu, ERD, flowchart)
- Skema database yang berlaku: `backend/migrations/` (draf lama `schema.sql` sudah tidak dipakai)

## Status (5 Desember 2026)

- **Selesai:** Fase 1–4, kecuali langkah 8 (lihat Celah di bawah). Docker (PostgreSQL 18 + Mailpit), migrasi 00001–00002, server Go, dan semua endpoint akun: register, verify-email (+ resend), login (wajib email terkonfirmasi), logout, me, forgot-password, reset-password. Review keamanan sudah diterapkan: rate limiting, timing login disamakan, link reset lain dibatalkan, timeout server, batas panjang nama.
- **Fase 10 setup selesai:** Next.js 16.5.0 di `frontend/` (shadcn/ui, Zustand, react-hook-form + zod), proxy `/api` ke Go, header `Referrer-Policy: no-referrer` untuk `/reset-password`, tema hijau Grosirku, `lib/api.ts`, dan layout auth split di `app/(auth)/layout.tsx`.
- **Desain:** nama aplikasi **Grosirku**. Referensi tampilan: [Financial Dashboard](https://dribbble.com/shots/26993870) dan [Document Management](https://dribbble.com/shots/27000048) (latar abu kehijauan, kartu putih, satu aksen hijau, sidebar kiri).
- **Halaman auth selesai:** `/login` (validasi zod, pesan error dari API, tombol kirim ulang email untuk 403) dan `/register` (khusus pemilik; setelah 201 tampil layar "Cek email Anda"). Panel kanan: gradasi hijau + foto `public/auth-hero.jpg`.
- **Berikutnya:** `/verify-email`, `/forgot-password`, `/reset-password` di `app/(auth)/`, lalu `(app)/layout.tsx` + `/dashboard` kosong supaya login punya tujuan.
- **Celah Fase 4 langkah 8 (dicatat 5 Desember 2026):** pengelolaan akun kasir belum ada. Yang sudah ada baru middleware `RequireRole` (`backend/internal/auth/session.go`). Kerjakan setelah halaman auth selesai, sebelum Fase 5:
  - Backend, semua khusus pemilik (`RequireLogin` + `RequireRole("owner")`), dengan data dikunci per `store_id`:
    - `GET /api/users`: daftar pengguna di toko.
    - `POST /api/users`: pemilik membuat akun kasir (nama, email, password awal). Email kasir langsung dianggap terkonfirmasi, karena pemilik yang membuatnya.
    - `POST /api/users/{id}/reset-password`: pemilik mengganti password kasir tanpa email, lalu semua sesi kasir itu dihapus.
    - `POST /api/users/{id}/status`: nonaktifkan atau aktifkan kasir.
  - Perbarui `docs/openapi.yaml` dalam commit yang sama.
  - Frontend: halaman Pengaturan > Pengguna.
  - Bedanya dengan `POST /api/reset-password`: endpoint itu untuk orang yang lupa password-nya sendiri, dibuktikan dengan token dari email. Endpoint di atas dipakai pemilik yang sedang login untuk kasirnya. `/register` tetap hanya untuk pemilik dan selalu membuat toko baru.
- **Setelah itu:** Fase 5 (master data) dengan UI-nya, dan seterusnya per fitur.
- Data uji: `budi@contoh.com` / `passwordbaru123` dan `sari@contoh.com` / `rahasia123` (keduanya terkonfirmasi).

## Dokumentasi API

`docs/openapi.yaml` (OpenAPI 3.1) adalah kontrak API. **Setiap endpoint yang ditambah atau diubah wajib diperbarui di file ini dalam commit yang sama** dengan kodenya. Tipe TypeScript frontend nanti dibuat dari file ini.

## Kamus nama (berlaku sejak 2 Desember 2026)

Semua nama di kode, database, field JSON, dan URL memakai **bahasa Inggris**. Pesan yang dibaca pengguna tetap bahasa Indonesia. Fase-fase di bawah masih menyebut istilah bahasa Indonesia; terjemahkan memakai kamus ini.

| Istilah di rencana | Nama di kode dan database |
|---|---|
| toko, pengguna, sesi, token_email | `stores`, `users`, `sessions`, `email_tokens` |
| pemilik, kasir, admin | role `owner`, `cashier`, `admin` |
| barang, satuan_barang, kategori, lokasi | `products`, `product_units`, `categories`, `locations` |
| pelanggan, supplier | `customers`, `suppliers` |
| pembelian (+ item), penjualan (+ item) | `purchases`, `purchase_items`, `sales`, `sale_items` |
| retur (+ item) | `sales_returns`, `sales_return_items` |
| pembayaran, opname (+ item) | `payments`, `stock_counts`, `stock_count_items` |
| mutasi_stok, v_stok, v_piutang, v_utang | `stock_movements`, view `stock_levels`, `receivables`, `payables` |
| jenis mutasi SALDO_AWAL, PEMBELIAN, PENJUALAN, RETUR_JUAL, PENYESUAIAN, BATAL | `OPENING_BALANCE`, `PURCHASE`, `SALE`, `SALES_RETURN`, `ADJUSTMENT`, `VOID` |
| biaya_operasional, log_aktivitas | `operating_expenses`, `activity_logs` |
| hpp | `avg_cost` |
| golongan eceran / grosir | `price_tier`: `retail` / `wholesale` |
| harga_eceran, harga_grosir, isi | `retail_price`, `wholesale_price`, `qty_per_unit` |
| jatuh_tempo, tempo_hari | `due_date`, `payment_terms_days` |
| buka_tahanan, perlu_cek_harga | `credit_hold_override`, `price_review_needed` |
| `GET /api/saya`, `/api/daftar` | `GET /api/me`, `POST /api/register` |
| file `service.go`, `store.go` | `usecase.go`, `repository.go` |

---

## Fase 0: Temuan dokumentasi dan API yang boleh dipakai

**Bagaimana fase ini melayani tujuan utama:** Anda belajar dari API yang benar-benar ada, bukan dari contoh yang sudah usang. Setiap fase berikutnya merujuk ke daftar ini.

### Versi (dicek 28 November 2026)

| Komponen | Versi | Sumber |
|---|---|---|
| Go | 1.27 (rilis 19 Agustus 2026), pakai patch 1.27.x terbaru | https://go.dev/doc/devel/release |
| PostgreSQL (Docker) | `postgres:18`. Di-pin ke major 18, bukan `latest` | https://hub.docker.com/_/postgres |
| Next.js | 16.x, minimal 16.4.5 (rilis keamanan 3 November 2026) | https://www.netlify.com/changelog/2026-11-03-nextjs-security-vulnerabilities/ |
| Docker | Desktop 29.9.3, Compose v5.7.0 (sudah terpasang) | `docker version` |

### API yang boleh dipakai

| Kebutuhan | API | Dokumentasi |
|---|---|---|
| Routing | `http.NewServeMux()`, pola `mux.HandleFunc("GET /barang/{id}", h)`, `r.PathValue("id")` (Go 1.22+) | https://pkg.go.dev/net/http#ServeMux |
| Server | `http.Server{Addr, Handler, ReadHeaderTimeout}`, `srv.Shutdown(ctx)` | https://pkg.go.dev/net/http#Server |
| JSON | `json.NewDecoder(r.Body).Decode(&v)`, `json.NewEncoder(w).Encode(v)` | https://pkg.go.dev/encoding/json |
| Log | `slog.New(slog.NewJSONHandler(os.Stdout, nil))`, `slog.Info(msg, "key", val)` | https://pkg.go.dev/log/slog |
| Pool database | `pgxpool.New(ctx, dsn)`, `pool.QueryRow(ctx, sql, args...).Scan(...)`, `pool.Query`, `pool.Exec` | https://pkg.go.dev/github.com/jackc/pgx/v5/pgxpool |
| Transaksi | `pool.Begin(ctx)` → `tx.Commit(ctx)` / `defer tx.Rollback(ctx)`; atau `pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {...})` | https://pkg.go.dev/github.com/jackc/pgx/v5 |
| Kode error database | `var pgErr *pgconn.PgError; errors.As(err, &pgErr)`, lalu cek `pgErr.Code` (misalnya `23505` = unique, `23503` = foreign key) | https://pkg.go.dev/github.com/jackc/pgx/v5/pgconn |
| Migrasi | `goose -dir backend/migrations postgres "$DSN" up`, `status`, `down`; file berisi `-- +goose Up` / `-- +goose Down`. Urutan flag: cek `goose -h` | https://github.com/pressly/goose, https://pressly.github.io/goose/documentation/cli-commands |
| Hash password | `bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)`, `bcrypt.CompareHashAndPassword(hash, []byte(pw))` | https://pkg.go.dev/golang.org/x/crypto/bcrypt |
| Token acak | `crypto/rand.Read(b)` + `base64.RawURLEncoding.EncodeToString(b)`; simpan hash-nya: `sha256.Sum256` | https://pkg.go.dev/crypto/rand |
| Email | `net/smtp.SendMail(addr, nil, from, to, msg)` ke Mailpit `localhost:1025` (tanpa auth di lokal) | https://pkg.go.dev/net/smtp, https://mailpit.axllent.org/docs/ |
| Excel | `excelize.NewFile()`, `f.SetCellValue`, `f.GetRows(sheet)`, `excelize.OpenReader(r)` | https://pkg.go.dev/github.com/xuri/excelize/v2 |
| Tes | `testing`, `httptest.NewRecorder()`, `httptest.NewRequest` | https://pkg.go.dev/net/http/httptest |

### Anti-pattern yang dilarang di semua fase

- SQL dirangkai dengan `fmt.Sprintf` atau `+`. Selalu pakai placeholder `$1, $2`.
- `float64` untuk uang. Rupiah disimpan `bigint`, dan perhitungan HPP dilakukan di SQL (`numeric`).
- Query ke tabel milik toko tanpa `WHERE toko_id = $x`.
- Password atau token reset disimpan apa adanya. Password disimpan sebagai hash bcrypt, token sebagai hash SHA-256.
- Token sesi di `localStorage` atau JWT. Pakai cookie `HttpOnly`.
- Pemeriksaan login di middleware Next.js. Pemeriksaan selalu di Go.
- Menambah library untuk hal yang sudah bisa dikerjakan stdlib (router, logger, validator).
- Gin, Echo, GORM, Redis: tidak dipakai di rencana ini.

---

## Fase 1: Lingkungan lokal

**Bagaimana fase ini melayani tujuan utama:** tanpa database dan server email lokal, tidak ada yang bisa dijalankan atau dites.

**Konsep:** container dan image, port mapping, volume (data tetap ada setelah container mati), environment variable, Go module.

**Yang dikerjakan:**
1. Pasang Go: `brew install go`, lalu cek `go version` (harus 1.27.x).
2. Susun folder:
   ```
   stok-grosir/
     docker-compose.yml
     backend/   (go mod init stokgrosir)
       migrations/  (file SQL goose)
       scripts/     (skrip SQL untuk cek manual)
     frontend/  (dibuat setelah Fase 4, lihat Fase 10)
   ```
3. Tulis `docker-compose.yml` sendiri dengan 2 layanan:
   - `db`: `postgres:18` dengan `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`; port `5432:5432`; volume bernama.
   - `mail`: `axllent/mailpit`, port `1025` (SMTP) dan `8025` (web).

   Mulai dari contoh di halaman Docker Hub postgres dan dokumentasi Mailpit.
4. Simpan DSN di file `.env` (masukkan ke `.gitignore`), contoh `postgres://app:app@localhost:5432/stokgrosir?sslmode=disable`.
5. `git init` di folder `stok-grosir`.

**Anda kerjakan:** langkah 3 dan 4. Claude me-review file compose.

**Cek:**
- `docker compose up -d` lalu `docker compose ps`: kedua layanan berstatus `running`.
- `docker compose exec db psql -U app -d stokgrosir -c 'select version()'` menampilkan PostgreSQL 18.
- http://localhost:8025 membuka Mailpit.

**Jangan:** memasang PostgreSQL lewat Homebrew juga (dua server akan berebut port 5432), atau memakai tag `latest`.

---

## Fase 2: Skema database lewat migrasi

**Bagaimana fase ini melayani tujuan utama:** semua aturan data (stok dari kartu stok, data antar toko tidak tercampur, tempo maksimal 14 hari) dijaga oleh database sejak awal.

**Konsep:** migrasi bernomor (up/down), constraint (`CHECK`, `UNIQUE`, `FOREIGN KEY`), foreign key berpasangan `(toko_id, id)` untuk isolasi toko, tipe data uang.

**Yang dikerjakan:** pasang goose (`go install github.com/pressly/goose/v3/cmd/goose@latest`), lalu ubah `schema.sql` menjadi `backend/migrations/00001_skema_awal.sql`:
1. Hapus semua bagian khusus Supabase: `auth.users`, `auth.uid()`, fungsi `toko_saya()` / `peran_saya()`, `default toko_saya()`, semua `grant`/`revoke`, semua RLS dan `policy`, dan view `security definer`.
2. `pengguna`: `id bigint identity`, tambah `email text not null unique` (simpan lowercase), `password_hash text not null`, `email_terkonfirmasi_at timestamptz`.
3. Tabel baru:
   - `sesi (id_hash bytea primary key, pengguna_id, dibuat_at, kedaluwarsa_at)`
   - `token_email (hash bytea primary key, pengguna_id, jenis check in ('konfirmasi','reset'), kedaluwarsa_at, dipakai_at)`
4. Kolom rupiah (`harga*`, `total`, `subtotal`, `jumlah`) menjadi `bigint`. Kolom qty menjadi `bigint`, karena satuan pcs/lusin/dus selalu bulat. `hpp` tetap `numeric(14,4)`.
   `ponytail:` qty bulat; ubah ke numeric jika barang curah (kg) masuk.
5. Pertahankan semua `CHECK`, foreign key berpasangan, index, dan view `v_stok`, `v_piutang`, `v_utang` (tanpa `security_invoker`).
6. Bagian `-- +goose Down` men-drop semua tabel dalam urutan terbalik.

**Anda kerjakan:** langkah 1–4. Claude menjelaskan setiap constraint yang Anda pertahankan.

**Cek:**
- `goose ... up`, `down`, lalu `up` lagi tanpa error.
- Satu skrip SQL `backend/scripts/cek_isolasi.sql` (dijalankan manual dengan `psql`) membuat 2 toko, lalu mencoba memasukkan barang toko B dengan `kategori_id` milik toko A. Hasil yang diharapkan: error foreign key `23503`.

**Jangan:** mengedit file migrasi yang sudah pernah di-`up` di database orang lain. Untuk perubahan, buat file migrasi baru.

---

## Fase 3: Server Go dasar

**Bagaimana fase ini melayani tujuan utama:** ini kerangka tempat semua fitur menempel, sekaligus pengenalan pertama ke HTTP di sisi server.

**Konsep:** siklus request/response, handler, middleware sebagai fungsi pembungkus `http.Handler`, connection pool, `context` dan timeout, graceful shutdown, log terstruktur.

**Pola yang disepakati:** folder per fitur, dengan nama lapisan yang umum di industri. Fitur rumit memakai 3 lapis (`handler` → `usecase` → `repository`), fitur sederhana cukup `handler` + `repository`. Semua route diawali `/api`.
```
backend/
  main.go
  internal/platform/  db.go, httpx.go, middleware.go
  internal/<fitur>/   handler.go, [usecase.go], repository.go
```

**Yang dikerjakan:**
- `backend/main.go`: baca konfigurasi dari env (`os.Getenv`), buat `pgxpool`, `ServeMux`, dan `http.Server` dengan `ReadHeaderTimeout`. Tangkap `SIGINT`, lalu panggil `Shutdown`.
- `GET /health`: jalankan `pool.Ping(ctx)`, lalu balas `{"db":"ok"}` atau status 503.
- Middleware log: method, path, status, durasi (memakai `slog`).
- Helper `tulisJSON(w, status, v)` dan `tulisError(w, status, pesan)`, dengan format error konsisten `{"error":"..."}`.

**Anda kerjakan:** semuanya. Ini fondasi yang harus Anda pahami.

**Cek:**
- `curl -i localhost:8080/health` → `200 {"db":"ok"}`.
- Matikan container db, lalu panggil lagi → `503`.
- `go test ./...` berisi satu tes handler dengan `httptest`.

**Jangan:** membuat pool baru di setiap request, atau mengabaikan error dari `Scan`/`Exec`.

---

## Fase 4: Pendaftaran, login, sesi, dan hak akses

**Bagaimana fase ini melayani tujuan utama:** pemilik tidak bisa memakai aplikasi sebelum bisa mendaftar dan login dengan aman. Isolasi toko juga dimulai di sini.

**Konsep:** hashing password, sesi berbasis cookie (`HttpOnly`, `SameSite=Lax`, `Secure` saat produksi), token sekali pakai yang disimpan sebagai hash, transaksi database untuk pendaftaran, CSRF, otorisasi berbasis peran, CORS untuk frontend di port lain.

**Yang dikerjakan:**
1. `POST /daftar`: dalam satu transaksi, buat `toko`, `pengguna` (peran pemilik), dan `lokasi` "Toko". Lalu kirim email konfirmasi ke Mailpit.
2. `GET /konfirmasi?token=`: tandai `email_terkonfirmasi_at`.
3. `POST /login`: cek bcrypt, buat sesi, set cookie. Pesan error sama untuk email salah dan password salah.
4. `POST /logout`: hapus sesi.
5. `POST /lupa-password` dan `POST /reset-password`: token berlaku 1 jam, sekali pakai. Semua sesi lama dihapus setelah reset.
6. Middleware `butuhLogin`: baca cookie, ambil `pengguna`, `toko_id`, dan peran, lalu simpan di `context`. Toko nonaktif → 403.
7. Middleware `butuhPeran("pemilik")`.
8. Pemilik membuat akun kasir (`POST /pengguna`) dan mereset password kasir.
9. Perlindungan CSRF: semua request yang mengubah data wajib membawa header `X-Requested-With`, ditambah cookie `SameSite=Lax`. CORS tidak diperlukan, karena Next.js meneruskan `/api/*` ke Go (rewrites), sehingga browser hanya melihat satu origin.

**Anda kerjakan:** langkah 1, 3, 6, 7. Claude memandu langkah 5 dan 9.

**Cek:**
- Tes: login salah → 401; kasir memanggil endpoint pemilik → 403; reset token dipakai dua kali → kedua kalinya gagal.
- Email konfirmasi muncul di Mailpit.
- **Jalankan skill `security-review`** pada kode fase ini.

**Jangan:** menyimpan token mentah di database, memakai `math/rand` untuk token, atau menulis password ke log.

---

## Fase 5: Master data

**Bagaimana fase ini melayani tujuan utama:** penjualan dan barang masuk butuh barang, satuan, harga, pelanggan, dan supplier.

**Konsep:** desain REST (resource, status code 201/400/404/409), validasi input, isolasi data (selalu `toko_id` dari sesi, tidak pernah dari body), pagination, pencarian `ILIKE`, menerjemahkan error constraint menjadi pesan yang jelas.

**Yang dikerjakan:**
- CRUD tanpa delete (nonaktifkan saja) untuk kategori, barang + satuan (dengan harga Eceran/Grosir), pelanggan, dan supplier.
- `GET /barang?cari=mi gor&kategori=3`: setiap kata dicocokkan dengan `ILIKE`. Respons berisi stok dari `v_stok`. `hpp` hanya disertakan untuk pemilik.
- Kasir boleh menambah pelanggan, tetapi golongannya dipaksa `eceran`.
- Error `23505` → 409 "nama sudah dipakai". Error `23503` → 400.

**Anda kerjakan:** semua endpoint kategori dan pelanggan. Barang + satuan dikerjakan bersama Claude.

**Cek:**
- Tes isolasi: pengguna toko B meminta barang milik toko A → **404**, bukan 403, supaya keberadaan data toko lain tidak bocor.
- Tes: respons `GET /barang` untuk kasir tidak berisi kunci `hpp`.

**Jangan:** menerima `toko_id` dari JSON request, atau memakai `DELETE`.

---

## Fase 6: Barang masuk dan HPP

**Bagaimana fase ini melayani tujuan utama:** stok, modal, dan utang supplier baru terisi setelah barang masuk tercatat dengan benar.

**Konsep:** transaksi database (semua berhasil atau semua batal), penguncian baris (`SELECT ... FOR UPDATE`) supaya dua pencatatan bersamaan tidak merusak HPP, idempotency lewat `client_uuid`, perhitungan rata-rata bergerak di SQL.

**Yang dikerjakan:** `POST /pembelian` dalam satu `pgx.BeginFunc`:
1. Jika `client_uuid` sudah ada, kembalikan transaksi lama (200), tanpa menyimpan lagi.
2. Insert `pembelian` dan `pembelian_item`.
3. Untuk setiap barang: kunci baris `barang` dengan `FOR UPDATE`, hitung stok lama dari `mutasi_stok`, lalu jalankan
   `UPDATE barang SET hpp = CASE WHEN stok_lama <= 0 THEN harga/isi ELSE (stok_lama*hpp + qty*isi*(harga/isi)) / (stok_lama + qty*isi) END`.
   Set `perlu_cek_harga` jika harga per satuan dasar naik.
   Respons menyertakan **usulan harga jual** untuk setiap satuan dan golongan barang itu, supaya margin lama tetap: `harga_jual_lama × harga_beli_baru ÷ harga_beli_lama`, dibulatkan **ke atas** ke kelipatan 500 untuk dus dan 100 untuk pcs. Hitung dengan bigint, tanpa float: `((lama*baru + beli_lama*k - 1) / (beli_lama*k)) * k`. Usulan hanya ditampilkan; harga baru disimpan lewat endpoint ubah harga setelah pemilik setuju atau mengetik harganya sendiri. Kelipatan untuk lusin belum ditentukan di dokumen review, jadi tanyakan ke user.
4. Insert `mutasi_stok` jenis `PEMBELIAN`.
5. Jika ada uang yang dibayar, insert `pembayaran`. `jatuh_tempo = tanggal + supplier.tempo_hari` jika belum lunas.
6. Upload foto nota (`multipart/form-data`) ke folder `uploads/`. Batas 5 MB, hanya JPEG/PNG/PDF (cek dengan `http.DetectContentType`).

**Anda kerjakan:** langkah 1–5. Claude menjelaskan `FOR UPDATE` dan race condition.

**Cek:** tes tabel HPP dari dokumen review harus cocok persis:

| Kejadian | Stok | HPP |
|---|---|---|
| Beli 10 dus @110.000 (isi 40), stok 0 | 400 | 2750.0000 |
| Jual 80 pcs (mutasi manual di tes) | 320 | 2750.0000 |
| Beli 5 dus @116.000 | 520 | 2807.6923 |

Tambahkan juga tes: `client_uuid` yang sama dikirim dua kali → hanya 1 pembelian tersimpan.

Tes usulan harga dari dokumen review: dus Grosir 120.000, harga beli 110.000 → 116.000, maka usulan = 127.000 (120.000 × 116/110 = 126.545, dibulatkan ke atas ke kelipatan 500).

**Jangan:** menghitung HPP dengan `float64` di Go, atau menyimpan stok di kolom `barang`.

---

## Fase 7: Penjualan, retur, dan batal

**Bagaimana fase ini melayani tujuan utama:** penjualan adalah alur harian utama, dan sumber angka laba.

**Konsep:** aturan bisnis di lapisan usecase, salinan HPP saat transaksi, entri pembalik (bukan delete), log aktivitas, **interface + unit test dengan mock** (satu-satunya fitur yang memakai interface, untuk latihan pola industri).

**Yang dikerjakan:**
- `POST /penjualan`:
  - Harga diambil dari satuan sesuai golongan (Grosir kosong → Eceran). Harga manual hanya boleh dari pemilik, dan dicatat di log.
  - Stok kurang → transaksi tetap disimpan, respons membawa daftar `peringatan`.
  - Tempo/Sebagian: wajib pelanggan terdaftar. Jika pelanggan punya tunggakan lewat jatuh tempo → 409, kecuali pemilik mengirim `buka_tahanan: true` (dicatat di log).
  - Insert `penjualan`, `penjualan_item` (dengan salinan `hpp`), `mutasi_stok` jenis `PENJUALAN` (qty negatif), dan `pembayaran`.
- `POST /retur`: kasir hanya untuk transaksi hari ini. Retur dari penjualan tempo → `pembayaran` dengan metode `retur`.
- `POST /penjualan/{id}/batal` (pemilik saja): status menjadi `batal`, ditambah `mutasi_stok` jenis `BATAL` yang membalik setiap baris.
- `GET /penjualan/{id}/wa`: kembalikan link `https://wa.me/<nomor>?text=<nota ter-URL-encode>`.

**Anda kerjakan:** aturan harga dan aturan tahanan kasbon. Claude memandu retur dan batal.

**Cek:**
- Tes contoh pembeli Eceran: 5 pcs + 1 dus mi + 1 gula = total 160.500.
- Tes tahanan: pelanggan dengan tunggakan → 409; dengan `buka_tahanan` oleh pemilik → 201.
- Tes batal: stok kembali seperti sebelum penjualan.

**Jangan:** menghapus baris penjualan, atau memakai harga dari request kasir.

---

## Fase 8: Piutang, utang, opname, dan biaya operasional

**Bagaimana fase ini melayani tujuan utama:** pemilik bisa menagih kasbon, membayar supplier, mencocokkan stok fisik, dan menghitung laba bersih.

**Konsep:** saldo turunan (dihitung, bukan disimpan), query agregat dengan `GROUP BY`, validasi lintas tabel.

**Yang dikerjakan:**
- `POST /pembayaran`: cicilan piutang (kasir boleh) dan utang (pemilik). Jumlah tidak boleh melebihi sisa.
- `GET /piutang?status=terlambat`: dari `v_piutang`, beserta link pengingat WhatsApp.
- `POST /opname`: untuk setiap barang, selisih fisik dan sistem menjadi `mutasi_stok` jenis `PENYESUAIAN` dengan alasan wajib.
- CRUD `biaya_operasional` (pemilik saja).

**Anda kerjakan:** semuanya.

**Cek:** tes cicilan Rp500.000 dari piutang Rp850.000 → sisa Rp350.000. Tes opname: stok setelah opname = qty fisik.

**Jangan:** menyimpan kolom `sisa` atau `stok` yang bisa berbeda dari sumbernya.

---

## Fase 9: Dashboard, laporan, impor/ekspor Excel, dan admin platform

**Bagaimana fase ini melayani tujuan utama:** pemilik bisa melihat keuntungannya dan mengisi data awal tanpa mengetik ratusan barang.

**Konsep:** SQL agregasi per periode (`date_trunc`, `generate_series` untuk hari kosong), `EXPLAIN ANALYZE` dan index, upload file, validasi semua-atau-tidak-sama-sekali.

**Yang dikerjakan:**
- `GET /dashboard?periode=hari|minggu|bulan|tahun&dari=&sampai=` (rentang maksimal 92 hari) mengembalikan:
  - 6 kartu angka beserta perbandingan dengan periode sebelumnya,
  - deret grafik (per hari, atau per bulan untuk periode tahun),
  - 10 barang terlaris, penjualan per kategori, dan daftar tindakan.
  Kasir hanya mendapat kartu penjualan miliknya dan daftar stok menipis.
- Laba kotor dihitung dikurangi retur.
- `GET /template-impor` (excelize), `POST /impor`: periksa semua baris dulu; jika ada yang salah → 422 dengan daftar `{baris, pesan}`. Jika semua benar → simpan dalam satu transaksi, dengan stok awal sebagai `SALDO_AWAL` bertanggal kemarin.
- `GET /ekspor/{laporan}` → file .xlsx.
- Backup harian (MVP di dokumen review): target `make backup` yang menjalankan `pg_dump -Fc` ke folder `backups/` dengan nama bertanggal, plus `make restore FILE=...`. Penjadwalan otomatis (cron) ditunda sampai aplikasi di-deploy.
- Admin platform: `GET /admin/toko` (pemakaian saja, tanpa angka rupiah) dan `POST /admin/toko/{id}/status`.

**Anda kerjakan:** query kartu angka dan grafik. Claude memandu impor Excel.

**Cek:**
- Data contoh dari Fase 6–7 menghasilkan laba kotor yang cocok dengan dokumen.
- `EXPLAIN ANALYZE` query dashboard memakai index `(toko_id, tanggal)`.
- Tes impor: file dengan 1 baris salah → 422, dan tidak ada barang tersimpan.
- `make backup` lalu `make restore` ke database kosong → jumlah baris `mutasi_stok` sama.

**Jangan:** mengirim data mentah ke frontend lalu menjumlahkannya di browser.

---

## Fase 10: Frontend Next.js, dikerjakan per fitur

**Bagaimana fase ini melayani tujuan utama:** pemilik dan kasir memakai aplikasi lewat layar, bukan curl.

**Urutan (vertical slice):** fase ini tidak dikerjakan di akhir. Setiap fitur selesai sampai layar sebelum pindah ke fitur berikutnya.

| Setelah | UI yang dibuat |
|---|---|
| Fase 4 | Setup proyek Next.js + halaman daftar, login, lupa/reset password |
| Fase 5 | Master barang (dengan satuan dan harga), kategori, pelanggan, supplier |
| Fase 6 | Barang masuk |
| Fase 7 | Layar penjualan (kasir), retur |
| Fase 8 | Piutang/utang, opname, biaya operasional |
| Fase 9 | Dashboard, impor/ekspor, admin platform |

**Konsep (dari sisi backend):** API sebagai kontrak, menangani 401/403/409/422 di UI, state di client vs data dari server.

**Setup (setelah Fase 4):**
- `npx create-next-app@latest frontend` (TypeScript, App Router, Tailwind). Pastikan `next` ≥ 16.4.5, dan set `images: { unoptimized: true }`.
- shadcn/ui (`npx shadcn@latest init`), Zustand, react-hook-form + zod. Validasi ada di frontend (untuk kenyamanan pengguna) **dan** di Go (untuk keamanan).
- `next.config.ts`: `rewrites` dari `/api/:path*` ke `http://localhost:8080/api/:path*`.
- Tidak ada Server Actions untuk logika bisnis, dan tidak ada middleware untuk auth.

**Pola folder (per fitur, sejajar dengan backend):**
```
frontend/
  app/                         ← hanya routing; page.tsx tipis, memanggil komponen fitur
    (auth)/layout.tsx            layout split Grosirku (form kiri, panel hijau kanan)
    (auth)/login, register, verify-email, forgot-password, reset-password
    (app)/layout.tsx             memanggil GET /api/me; 401 → /login
    (app)/dashboard, sales, purchases, products, ...
  features/<fitur>/
    api.ts                     ← fungsi pemanggil API + tipe TypeScript sesuai JSON dari Go
    components/                ← komponen khusus fitur ini
    store.ts                   ← Zustand, hanya jika fitur butuh state di client
  components/ui/               ← komponen shadcn/ui
  lib/api.ts                   ← pembungkus fetch (header X-Requested-With, {"error"} → ApiError; 401 ditangani (app)/layout, bukan di sini)
  lib/format.ts                ← format rupiah dan tanggal
  stores/session.ts               ← Zustand: pengguna yang sedang login (nama, peran, toko)
```

**Aturan state:**
- **Zustand untuk state milik client:** profil pengguna yang login, keranjang penjualan (dengan `persist` ke localStorage, supaya draf tidak hilang saat internet putus atau halaman ter-refresh), dan preferensi tampilan.
- **Data dari server** (daftar barang, laporan) diambil dengan `fetch` di halaman yang membutuhkannya, dan tidak disalin ke Zustand. Server tetap sumber kebenaran.
- Token sesi tidak pernah masuk Zustand atau localStorage. Token hanya ada di cookie `HttpOnly`.

**Desain:** sebelum membuat setiap layar, **tanyakan referensi tampilan ke user dulu**. Hanya jika tidak ada referensi, usulkan desain dengan skill `impeccable` dan `ui-ux-pro-max`.

**Anda kerjakan:** sebagian besar UI (bidang keahlian Anda), dengan fokus pada bagaimana UI bereaksi terhadap respons API.

**Cek:**
- **Skill `run`**: jalankan Go dan Next, lalu lewati alur daftar → login → tambah barang → barang masuk → jual → lihat dashboard.
- `npm ls next` menunjukkan versi ≥ 16.4.5.
- Keranjang penjualan masih ada setelah halaman di-refresh.

**Jangan:** menyimpan token di `localStorage`, menyembunyikan `hpp` hanya di UI (backend yang wajib tidak mengirimnya), atau menyalin data server ke Zustand.

---

## Fase 11: Verifikasi akhir

**Bagaimana fase ini melayani tujuan utama:** membuktikan aplikasi benar, aman, dan sesuai dokumen sebelum dipakai toko sungguhan.

**Cek:**
1. `go vet ./...` dan `go test ./...` hijau, dengan database tes di Docker.
2. Cari anti-pattern:
   - `grep -rn "fmt.Sprintf(\"SELECT\|fmt.Sprintf(\"INSERT\|float64" backend/` → harus kosong untuk SQL dan uang.
   - Setiap query ke tabel milik toko mengandung `toko_id` (cek manual dengan daftar dari `grep -rn "FROM \|UPDATE " backend/`).
3. **Skill `security-review` dan `code-review`** pada seluruh backend.
4. **Skill `ponytail-review`** untuk mencari kode berlebihan.
5. Cocokkan dengan dokumen review: hak akses (tabel Hak akses), alur penjualan dan barang masuk (flowchart), contoh hitungan harga dan HPP.
6. `npm audit` di frontend, dan cek versi Next.js terbaru di https://nextjs.org/blog.

---

## Ditunda (bukan bagian rencana ini)

Hosting dan deploy · Redis · Row Level Security sebagai lapisan kedua · barang curah dan kemas ulang · kedaluwarsa · transfer gudang · langganan berbayar · OTP lewat WhatsApp/SMS · scanner barcode · cetak nota
