# Toko Online (Go, tanpa framework)

API toko online sederhana yang dibangun dengan **Go standard library (`net/http`)** dan **PostgreSQL**, memakai **clean architecture**.

Proyek ini dibuat sebagai latihan membangun backend yang aman dan teruji: autentikasi JWT, otorisasi berbasis peran, pembatasan laju, transaksi database, pengurangan stok yang atomik (tanpa *overselling*), pembayaran lewat webhook bertanda tangan, dan pengemasan dengan Docker.

> Status: proyek belajar. Belum siap produksi (lihat bagian [Batasan dan rencana](#batasan-dan-rencana)).

## Fitur

- Registrasi dan login: password di-hash dengan bcrypt, token JWT (HS256)
- Peran `customer` dan `admin`
- Katalog produk: baca terbuka untuk semua, tulis hanya untuk admin
- Pesanan dengan beberapa barang
  - stok dikurangi secara atomik dalam satu transaksi
  - nama dan harga disalin ke pesanan (*snapshot*), sehingga perubahan harga tidak mengubah riwayat
  - pembeli hanya bisa melihat pesanannya sendiri
- Pembatalan pesanan oleh pemiliknya, stok dikembalikan
- Kedaluwarsa otomatis: pekerja latar belakang membatalkan pesanan `pending` yang melewati batas waktu pembayaran dan mengembalikan stoknya
- Pembayaran: tagihan dibuat lewat gateway tiruan, konfirmasi lewat webhook bertanda tangan HMAC-SHA256
- Pembatasan laju (*token bucket*) per IP untuk register dan login, serta per pengguna untuk endpoint yang butuh login
- Logging terstruktur (`log/slog`) dan *graceful shutdown*
- Docker: image kecil tanpa hak root, Docker Compose, migrasi berjalan otomatis
- CI GitHub Actions: format, `go vet`, tes dengan `-race`, migrasi, dan tes integrasi ke PostgreSQL
- Unit test, integration test ke database sungguhan, dan uji konkurensi

## Teknologi

| Bagian | Pilihan |
|---|---|
| Bahasa | Go 1.27 |
| HTTP | `net/http` (tanpa framework) |
| Database | PostgreSQL lewat `database/sql` dan `github.com/lib/pq` |
| Migrasi | [golang-migrate](https://github.com/golang-migrate/migrate) v4.15.2 |
| Password | bcrypt (`golang.org/x/crypto`) |
| Token | JWT HS256 (`github.com/golang-jwt/jwt/v5`) |
| Log | `log/slog` |
| Kontainer | Docker dan Docker Compose |
| CI | GitHub Actions |

## Memulai

Ada dua cara menjalankan proyek ini. Cara 1 tidak membutuhkan Go maupun PostgreSQL di komputer, cukup Docker.

### Cara 1: Docker Compose

Prasyarat: Docker Engine dengan Docker Compose v2 (perintah `docker compose version` harus berjalan) dan `openssl`.

Salin contoh konfigurasi:

```bash
cp .env.example .env
```

Isi tiga rahasia yang masih kosong. Hasil `openssl rand -hex` aman dipakai di dalam URL koneksi database. Di macOS, ganti `sed -i` dengan `sed -i ''`:

```bash
sed -i "s|^POSTGRES_PASSWORD=$|POSTGRES_PASSWORD=$(openssl rand -hex 16)|; s|^JWT_SECRET=$|JWT_SECRET=$(openssl rand -hex 32)|; s|^PAYMENT_WEBHOOK_SECRET=$|PAYMENT_WEBHOOK_SECRET=$(openssl rand -hex 32)|" .env
```

Bangun dan jalankan:

```bash
docker compose up -d --build
```

Periksa bahwa `db` berstatus healthy, `migrate` Exited (0), dan `api` healthy, lalu panggil `/health`:

```bash
docker compose ps -a
curl localhost:8080/health
```

Hal yang perlu diketahui:

- Urutannya otomatis: `db` siap, `migrate` menjalankan semua migrasi lalu berhenti, baru `api` berjalan. Kalau migrasi gagal, `api` tidak akan dijalankan.
- Data PostgreSQL tersimpan di volume bernama `pgdata`. `docker compose down` mempertahankan data, sedangkan `docker compose down -v` menghapusnya.
- Port PostgreSQL tidak dibuka ke host. Untuk mengaksesnya pakai `docker compose exec db`.
- Port API di host diatur oleh `HOST_PORT` (bawaan 8080).
- Perintah `docker compose` apa pun, termasuk `down` dan `logs`, gagal selama `POSTGRES_PASSWORD`, `JWT_SECRET`, atau `PAYMENT_WEBHOOK_SECRET` kosong di `.env`.
- `POSTGRES_PASSWORD` hanya dipakai saat volume dibuat pertama kali. Mengubahnya di `.env` sesudahnya tidak mengubah password database yang sudah ada.
- Nilai `DATABASE_URL` dan `PORT` di `.env` tidak dipakai oleh Compose. Layanan `api` menyusun URL-nya sendiri dengan host `db`.

### Cara 2: Tanpa Docker (lokal)

Prasyarat:

- Go 1.27.4 atau lebih baru
- PostgreSQL yang sedang berjalan (misalnya Postgres.app di macOS)
- `openssl`
- golang-migrate:

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.15.2
```

Siapkan konfigurasi dan database, terapkan migrasi, lalu jalankan server:

```bash
cp .env.example .env
psql postgres -c "CREATE DATABASE toko_online;"
./migrate.sh up
./run.sh
```

`PORT` dan `DATABASE_URL` wajib tersedia. Nilai di `.env.example` sudah cocok untuk PostgreSQL lokal, dan variabel khusus Compose di dalamnya diabaikan. `run.sh` membuat `JWT_SECRET` dan `PAYMENT_WEBHOOK_SECRET` satu kali dan menyimpannya di berkas `.jwt_secret` dan `.webhook_secret` (keduanya sudah masuk `.gitignore`) kalau variabelnya belum diisi.

### Membuat admin pertama

Tidak ada endpoint untuk menjadikan seseorang admin. Itu disengaja: pemberian hak tertinggi tidak boleh terjangkau dari internet. Daftarkan akun seperti biasa, lalu ubah perannya lewat SQL.

Dengan Docker Compose:

```bash
docker compose exec db sh -c "psql -U \"\$POSTGRES_USER\" -d \"\$POSTGRES_DB\" -c \"UPDATE users SET role='admin' WHERE email='admin@mail.com';\""
```

Tanpa Docker:

```bash
psql toko_online -c "UPDATE users SET role='admin' WHERE email='admin@mail.com';"
```

## Konfigurasi

Konfigurasi dibaca dari environment variable. Berkas `.env` dibaca oleh skrip (`run.sh`, `migrate.sh`, `test-integrasi.sh`) dan oleh Docker Compose, bukan oleh kode Go. Variabel yang sudah ada di environment tidak ditimpa oleh `.env`. Berkas `.env` diabaikan git dan tidak pernah masuk ke image Docker.

| Variabel | Wajib | Bawaan | Keterangan |
|---|---|---|---|
| `PORT` | Ya | - | Port server |
| `DATABASE_URL` | Ya | - | Alamat koneksi PostgreSQL |
| `JWT_SECRET` | Ya | - | Minimal 32 karakter. Server menolak berjalan tanpa ini |
| `PAYMENT_WEBHOOK_SECRET` | Ya | - | Minimal 32 karakter. Kunci tanda tangan webhook pembayaran |
| `ORDER_PAYMENT_TTL` | Tidak | `24h` | Batas waktu pembayaran sebelum pesanan `pending` kedaluwarsa |
| `ORDER_EXPIRY_INTERVAL` | Tidak | `1m` | Seberapa sering pekerja memeriksa pesanan kedaluwarsa |
| `ORDER_EXPIRY_BATCH` | Tidak | `100` | Jumlah pesanan yang diproses per putaran |
| `SHUTDOWN_TIMEOUT` | Tidak | `15s` | Waktu maksimal menunggu permintaan selesai saat server berhenti |
| `LOG_LEVEL` | Tidak | `info` | `debug`, `info`, `warn`, atau `error` |
| `LOG_FORMAT` | Tidak | `text` | `text` atau `json` |
| `TRUSTED_PROXIES` | Tidak | kosong | Daftar alamat IP atau CIDR proxy tepercaya, dipisah koma |
| `TEST_DATABASE_URL` | Hanya untuk integration test | - | Harus menunjuk database yang namanya berakhiran `_test` |

Durasi memakai format Go (`30s`, `5m`, `24h`) dan harus lebih dari nol. Masa berlaku token adalah 24 jam (tetap di kode).

Variabel khusus Docker Compose:

| Variabel | Wajib | Bawaan | Keterangan |
|---|---|---|---|
| `POSTGRES_USER` | Ya | `toko` di `.env.example` | Pengguna database |
| `POSTGRES_PASSWORD` | Ya | - | Password database, pakai karakter aman untuk URL |
| `POSTGRES_DB` | Ya | `toko_online` di `.env.example` | Nama database |
| `HOST_PORT` | Tidak | `8080` | Port API di sisi host |

### Di belakang proxy

Secara bawaan IP klien adalah alamat koneksi langsung. Di belakang reverse proxy, semua klien akan tampak sebagai satu alamat (milik proxy), sehingga pembatasan laju per IP menjadi tidak adil dan log tidak berguna. Isi `TRUSTED_PROXIES` dengan alamat proxy milikmu agar header `X-Forwarded-For` dibaca:

```
TRUSTED_PROXIES=10.0.0.0/8,172.18.0.1
```

Header hanya dipercaya kalau datang dari alamat yang terdaftar. Header dibaca dari kanan dengan melewati proxy tepercaya, dan alamat tidak tepercaya pertama dianggap klien. Isi di sebelah kirinya bisa dipalsukan klien sehingga tidak dipakai. Prefix `/0` ditolak karena sama dengan mempercayai semua orang. Proxy harus menambahkan alamat peer ke `X-Forwarded-For`, bukan menimpanya atau meneruskan header klien apa adanya (di nginx: `$proxy_add_x_forwarded_for`).

## Endpoint

| Method | Path | Akses | Keterangan |
|---|---|---|---|
| GET | `/health` | Publik | Pemeriksaan server |
| POST | `/auth/register` | Publik, dibatasi laju | Mendaftar sebagai `customer` |
| POST | `/auth/login` | Publik, dibatasi laju | Mengembalikan data user dan token |
| GET | `/me` | Login | Profil pemilik token |
| GET | `/products` | Publik | Daftar produk, `?limit=&offset=` (bawaan 20, maksimal 100) |
| GET | `/products/{id}` | Publik | Detail produk |
| POST | `/products` | Admin | Tambah produk |
| PUT | `/products/{id}` | Admin | Ganti seluruh data produk |
| DELETE | `/products/{id}` | Admin | Hapus produk (409 jika sudah pernah dipesan) |
| POST | `/orders` | Login | Buat pesanan |
| GET | `/orders` | Login | Daftar pesanan milik sendiri, `?limit=&offset=` |
| GET | `/orders/{id}` | Login | Detail pesanan milik sendiri |
| POST | `/orders/{id}/cancel` | Login | Batalkan pesanan `pending` milik sendiri, stok dikembalikan |
| POST | `/orders/{id}/pay` | Login | Buat tagihan untuk pesanan `pending` milik sendiri (kalau sudah ada, tagihan itu dikembalikan) |
| POST | `/webhooks/payments` | Publik, bertanda tangan | Dipanggil gateway pembayaran |

Autentikasi memakai header `Authorization: Bearer <token>`. Galat selalu berbentuk `{"error": "pesan"}`.

Status pesanan: `pending` (menunggu pembayaran), `paid`, `cancelled`, dan `expired`.

### Contoh pemakaian

Daftar:

```bash
curl -X POST localhost:8080/auth/register -H "Content-Type: application/json" \
  -d '{"nama":"Siti","email":"siti@mail.com","password":"rahasia123"}'
```

Login. Respons memuat `user` dan `token`:

```bash
curl -X POST localhost:8080/auth/login -H "Content-Type: application/json" \
  -d '{"email":"siti@mail.com","password":"rahasia123"}'
```

Tambah produk (admin). Harga dalam rupiah, bilangan bulat:

```bash
curl -X POST localhost:8080/products -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN_ADMIN" \
  -d '{"nama":"Kopi Gayo","deskripsi":"Biji pilihan","harga":50000,"stok":10}'
```

Buat pesanan. Klien hanya mengirim ID produk dan jumlah:

```bash
curl -X POST localhost:8080/orders -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"items":[{"product_id":1,"jumlah":2}]}'
```

Contoh respons pesanan:

```json
{
  "id": 1,
  "user_id": 2,
  "status": "pending",
  "total": 100000,
  "items": [
    {"product_id": 1, "nama_produk": "Kopi Gayo", "harga": 50000, "jumlah": 2, "subtotal": 100000}
  ],
  "created_at": "2026-11-17T10:00:00+07:00"
}
```

Batalkan pesanan:

```bash
curl -X POST localhost:8080/orders/1/cancel -H "Authorization: Bearer $TOKEN"
```

### Alur pembayaran

Pembayaran memakai gateway tiruan (`FakeGateway`), sehingga alurnya bisa dicoba tanpa layanan pihak ketiga.

Minta tagihan untuk pesanan `pending`:

```bash
curl -X POST localhost:8080/orders/1/pay -H "Authorization: Bearer $TOKEN"
```

Respons memuat `reference` (berawalan `SIM-`) dan `amount` yang sama dengan total pesanan:

```json
{
  "id": 1,
  "order_id": 1,
  "reference": "SIM-0123456789abcdef",
  "amount": 100000,
  "status": "pending",
  "created_at": "2026-11-17T10:05:00+07:00"
}
```

Gateway sungguhan akan memanggil `/webhooks/payments` setelah pelanggan membayar. Di proyek ini kamu menirunya sendiri. Tanda tangan adalah HMAC-SHA256 (heksadesimal) atas teks `{timestamp}.{body}` dengan kunci `PAYMENT_WEBHOOK_SECRET`, dan `timestamp` adalah detik Unix. Ambil rahasia dari `.env` (atau dari berkas `.webhook_secret` kalau memakai `run.sh` tanpa `.env`), lalu kirim:

```bash
SECRET=$(grep '^PAYMENT_WEBHOOK_SECRET=' .env | cut -d= -f2-)
BODY='{"type":"payment.paid","reference":"SIM-0123456789abcdef","amount":100000}'
TS=$(date +%s)
SIG=$(printf '%s.%s' "$TS" "$BODY" | openssl dgst -sha256 -hmac "$SECRET" | sed 's/^.* //')
curl -X POST localhost:8080/webhooks/payments \
  -H "X-Webhook-Timestamp: $TS" -H "X-Webhook-Signature: $SIG" \
  -d "$BODY"
```

Isi `reference` dengan nilai dari respons `/orders/{id}/pay`. Server menolak webhook yang tanda tangannya salah atau yang `timestamp`-nya berselisih lebih dari 5 menit. Respons berhasil berbentuk `{"hasil": "..."}`:

| Hasil | Arti |
|---|---|
| `paid` | Pesanan menjadi `paid` |
| `already_paid` | Webhook ganda untuk tagihan yang sudah lunas, tidak mengubah apa pun |
| `refund_needed` | Pembayaran masuk tetapi pesanan sudah tidak `pending` (dibatalkan atau kedaluwarsa). Pembayaran ditandai `refund_needed` dan dicatat di log. Pengembalian dana belum diotomatisasi |
| `ignored` | Jenis event selain `payment.paid` |

### Kode status

| Status | Arti |
|---|---|
| 200, 201, 204 | Berhasil, dibuat (dengan header `Location`), berhasil tanpa isi |
| 400 | Permintaan salah: JSON rusak, field asing, atau nilai tidak valid |
| 401 | Token tidak ada atau tidak valid. Untuk webhook: tanda tangan salah atau `timestamp` kedaluwarsa |
| 403 | Login valid tetapi tidak berhak (bukan admin) |
| 404 | Tidak ditemukan. Pesanan milik orang lain juga dijawab 404 |
| 405 | Method tidak didukung (header `Allow` menyebut yang didukung) |
| 409 | Bentrok: email sudah terdaftar, stok tidak mencukupi, produk sudah pernah dipesan, pesanan tidak dapat dibatalkan atau dibayar |
| 413 | Body lebih dari 16 KB |
| 422 | Produk dalam pesanan tidak ditemukan, atau jumlah pada webhook tidak sesuai tagihan |
| 429 | Terlalu banyak percobaan (header `Retry-After`) |
| 431 | Header permintaan lebih dari sekitar 16 KB |
| 500 | Kesalahan server (detail hanya di log, tidak dikirim ke klien) |

## Arsitektur

Aturan utamanya: **ketergantungan hanya menunjuk ke dalam**. Lapisan dalam tidak mengenal lapisan luar.

```
Klien
  |
  v
adapter/delivery     http (handler, router, middleware) dan worker   (HTTP, JSON, jadwal)
  |
  v
usecase              aturan bisnis                                   (validasi, bcrypt, kepemilikan, alur pembayaran)
  |
  v
domain               entity, error, interface                        (kontrak penyimpanan)
  ^
  |
adapter/repository   implementasi PostgreSQL                         (SQL, transaksi)
```

`usecase` hanya memegang interface (misalnya `domain.UserRepository`), sehingga di test bisa diganti tiruan tanpa database. Detail teknis seperti JWT, koneksi database, logging, dan gateway pembayaran ada di `infrastructure`. Semua komponen dirangkai secara manual di `cmd/api/main.go`.

Struktur dibagi per lapisan dan per fitur. Tiap lapisan punya satu berkas pintu masuk yang mengekspor ulang konstruktor dari paket fiturnya (`usecase/usecase.go`, `repository/postgres/postgres.go`, `delivery/http/handler.go`), sehingga `main.go` hanya mengimpor satu paket per lapisan.

### Struktur folder

```
cmd/api/                       titik masuk dan perakitan komponen
internal/
  domain/                      entity, error bernama, interface repository
  usecase/                     aturan bisnis, pintu masuk usecase.go
    auth/  product/  order/  payment/  pagination/
  adapter/
    delivery/
      http/                    pintu masuk handler.go
        auth/  product/  order/  payment/    handler per fitur
        router/                perakitan rute dan middleware global
        middleware/            autentikasi, otorisasi, rate limiter, IP klien,
                               header keamanan, pemulihan panic
        httpx/                 pembaca request, respons JSON, pemetaan error
      worker/                  pekerja kedaluwarsa pesanan
    repository/
      postgres/                pintu masuk postgres.go
        user/  product/  order/  payment/    implementasi SQL dan integration test
        testdb/                bantuan database untuk integration test
  infrastructure/
    auth/                      pembuat dan pemeriksa token JWT
    config/                    pembacaan environment variable
    database/                  koneksi dan pool PostgreSQL
    logging/                   pembuat logger slog
    payment/                   gateway pembayaran tiruan
migrations/                    berkas migrasi SQL (6 pasang up dan down)
Dockerfile  compose.yaml  .dockerignore  .env.example
.github/workflows/ci.yml       CI
```

## Docker

`Dockerfile` berisi beberapa tahap (*multi-stage*) dan dua target yang dipakai Compose:

- `api`: biner server. Image akhirnya berbasis Alpine, sekitar 20 MB.
- `migrate`: golang-migrate v4.15.2 beserta folder `migrations`, dijalankan sekali sebelum `api`.

Beberapa keputusan di dalamnya:

- Versi image dikunci (tidak ada `latest`), dan `GOTOOLCHAIN=local` menjaga build memakai Go dari image yang dikunci.
- Biner dibangun dengan `CGO_ENABLED=0` sehingga statis, dan dijalankan oleh pengguna non-root (UID 10001).
- `.dockerignore` memakai daftar izin: hanya `go.mod`, `go.sum`, `cmd`, `internal`, dan `migrations` yang masuk konteks build. `.env` dan rahasia tidak mungkin ikut ke image. Berkas tes juga dikeluarkan supaya cache build tidak batal karena perubahan tes.
- `PORT` tidak punya nilai bawaan di image. Nilainya datang dari Compose.

Di `compose.yaml`:

- `db` memakai healthcheck lewat TCP (`pg_isready -h 127.0.0.1`). Pemeriksaan lewat socket Unix sudah lolos saat inisialisasi, sebelum server benar-benar menerima koneksi TCP.
- `api` baru berjalan setelah `migrate` selesai dengan kode 0, dan punya healthcheck ke `/health`.
- `stop_grace_period: 30s` lebih besar dari `SHUTDOWN_TIMEOUT` supaya *graceful shutdown* tidak dipotong SIGKILL. Kalau kamu menaikkan `SHUTDOWN_TIMEOUT`, naikkan nilai ini juga.
- `api` dan `migrate` berjalan dengan sistem berkas hanya-baca, semua *capability* Linux dibuang, dan `no-new-privileges` aktif.

Perintah yang sering dipakai:

| Perintah | Fungsi |
|---|---|
| `docker compose up -d --build` | Bangun ulang image dan jalankan |
| `docker compose ps -a` | Lihat status semua layanan, termasuk `migrate` yang sudah selesai |
| `docker compose logs -f api` | Ikuti log API |
| `docker compose run --rm migrate` | Jalankan migrasi lagi (tidak melakukan apa-apa kalau sudah terbaru) |
| `docker compose exec db sh` | Masuk ke kontainer database |
| `docker compose stop` | Hentikan tanpa menghapus kontainer |
| `docker compose down` | Hapus kontainer, data tetap ada |
| `docker compose down -v` | Hapus kontainer dan data |

## Keputusan desain

**Keamanan**
- Password disimpan sebagai hash bcrypt. Hash tidak pernah ikut di respons (`json:"-"`)
- Login dengan email salah dan password salah dijawab sama, dan waktu responsnya disamakan (hash pengecoh) agar email terdaftar tidak bisa ditebak lewat waktu
- Token JWT hanya menerima algoritma HS256. Peran dibaca dari database, bukan dari token, sehingga pencabutan hak admin langsung berlaku
- Peran tidak pernah diterima dari klien. Body yang memuat field tak dikenal ditolak (400)
- Identitas pembeli pada pesanan diambil dari token, dan harga selalu dibaca dari database
- Semua query memakai placeholder (`$1`), tanpa penyambungan string dari input
- Tanda tangan webhook dibandingkan dengan `hmac.Equal` (waktu konstan), dan `timestamp` dibatasi selisih 5 menit untuk menahan pemutaran ulang
- Batas ukuran body (16 KB), batas ukuran header (16 KiB), dan timeout server
- Semua respons membawa `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`, `Referrer-Policy: no-referrer`, dan CSP yang menolak semua sumber. TLS dan HSTS adalah tugas reverse proxy
- Panic pada handler dipulihkan menjadi respons 500 yang rapi. Isi panic dan *stack trace* hanya masuk log
- IP klien dari `X-Forwarded-For` hanya dipercaya lewat daftar `TRUSTED_PROXIES`
- Kontainer berjalan non-root dengan sistem berkas hanya-baca

**Pembatasan laju** (*token bucket*, laju per menit dan *burst*)

| Cakupan | Kunci | Laju | Burst |
|---|---|---|---|
| `/auth/register` dan `/auth/login` | IP | 10 | 5 |
| Percobaan login | IP dan hash email | 1 | 5 |
| Baca (`/me`, `GET /orders`, `GET /orders/{id}`) | pengguna | 120 | 30 |
| Aksi (buat, batalkan, bayar pesanan) | pengguna | 10 | 5 |
| Admin (tulis produk) | pengguna | 30 | 10 |

Tiap limiter menyimpan paling banyak 50.000 kunci. Kalau penuh, kunci yang paling lama tidak dipakai dibuang, sehingga memori tidak bisa dihabiskan oleh banjir alamat palsu dan kunci yang sedang aktif tetap dibatasi.

**Data**
- Harga disimpan sebagai bilangan bulat (rupiah), bukan `float64`
- Aturan penting ditulis dua kali: di usecase dan sebagai `CHECK` di database
- Pengurangan stok memakai satu perintah atomik, bukan "baca lalu tulis":

```sql
UPDATE products SET stok = stok - $1
WHERE id = $2 AND stok >= $1
RETURNING nama, harga
```

- Pesanan dibuat dalam satu transaksi: kalau satu barang gagal, semua perubahan stok dibatalkan
- Produk diproses terurut menurut ID untuk mencegah *deadlock*

**Siklus pesanan dan pembayaran**
- Status pesanan berpindah dari `pending` ke `paid` (webhook), `cancelled` (dibatalkan pemilik), atau `expired` (pekerja, setelah `ORDER_PAYMENT_TTL`)
- Perpindahan status memakai `UPDATE ... WHERE status = 'pending'`, sehingga pembatalan, kedaluwarsa, dan pembayaran yang berebut tidak bisa sama-sama berhasil
- Pembatalan dan kedaluwarsa mengembalikan stok dalam transaksi yang sama dengan perubahan status
- Webhook bersifat idempoten: pengiriman ganda menghasilkan `already_paid`, bukan pembayaran ganda
- Pembayaran yang terlambat (pesanan sudah dibatalkan atau kedaluwarsa) tidak menghidupkan pesanan, tetapi ditandai `refund_needed`

## Pengujian

Unit test dan test handler (tidak butuh database):

```bash
go test ./... -cover
```

Dengan pendeteksi data race:

```bash
go test -race ./...
```

Integration test ke PostgreSQL sungguhan, termasuk uji konkurensi (butuh `psql` lokal):

```bash
./test-integrasi.sh
```

`test-integrasi.sh` membuat database `toko_online_test`, memasang migrasi di sana, lalu menjalankan test dengan `-p 1` supaya paket-paket yang berbagi satu database tidak berjalan bersamaan. Integration test **menolak berjalan** kalau nama database tidak berakhiran `_test`, karena test itu mengosongkan tabel.

CI (`.github/workflows/ci.yml`) berjalan di setiap push dan pull request ke `main`: pemeriksaan `gofmt`, `go vet`, `go test -race`, migrasi ke PostgreSQL 16, lalu integration test. Kalau kamu tidak punya PostgreSQL lokal, CI adalah tempat integration test dijalankan.

Uji ujung ke ujung untuk rute produk terhadap server yang sedang berjalan:

```bash
./smoke-produk.sh
```

Skrip ini memerlukan akun `siti@mail.com` (admin) dan `andi@mail.com` (pembeli) dengan password uji yang sama, yang bisa diubah lewat variabel `PASSWORD_UJI`. Alamat server bisa diubah lewat `BASE_URL`.

## Skrip

| Skrip | Fungsi |
|---|---|
| `run.sh` | Menjalankan server dengan secret JWT dan webhook yang tersimpan |
| `migrate.sh` | Pembungkus golang-migrate: `up`, `down [N]`, `version`, `create <nama>`, `force <versi>` |
| `load-env.sh` | Dibaca oleh skrip lain untuk memuat `.env` tanpa menimpa variabel yang sudah ada |
| `test-integrasi.sh` | Menyiapkan database uji dan menjalankan integration test |
| `smoke-produk.sh` | Uji cepat rute produk ke server yang berjalan |

## Batasan dan rencana

Belum ada, dan bisa dikerjakan bertahap:

- Gateway pembayaran sungguhan. Saat ini hanya ada gateway tiruan, dan pengembalian dana untuk `refund_needed` belum diotomatisasi
- TLS dan koneksi database terenkripsi. TLS dan HSTS diharapkan ditangani reverse proxy, dan Compose memakai `sslmode=disable` di jaringan internal
- Token berumur pendek dengan *refresh token* yang bisa dicabut
- Verifikasi email dan penolakan password umum
- Penghapusan lunak produk
- CORS. API belum menjawab permintaan `OPTIONS` dan tidak mengirim header `Access-Control-*`, jadi frontend di browser harus berada satu alamat dengan API (misalnya lewat proxy) sampai middleware CORS ditambahkan
- Pembatasan laju untuk IPv6 masih per alamat penuh, bukan per blok /64
- Pemutakhiran Go. Go 1.21 sudah tidak menerima perbaikan keamanan, jadi perlu dimutakhirkan dan diperiksa dengan `govulncheck`
- Alur membangun dan mengirim image ke registry di CI
- Frontend
