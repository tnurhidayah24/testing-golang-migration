# Go GraphQL dan PostgreSQL

Gunakan Go 1.26.12 atau lebih baru untuk perintah lokal dan Docker Desktop
dengan Compose v2. Mulai dari [CRUD GraphQL](#dari-modul-pertama-sampai-crud-graphql),
[generator modul](#generator-modul) atau
[CI dan template CD](#ci-dan-template-cd).


## Mengganti path modul Go

Jalankan `go list -m` di folder proyek baru untuk melihat path modul saat ini.
Jika sudah sesuai, lanjutkan ke [panduan CRUD](#dari-modul-pertama-sampai-crud-graphql).
Jika berbeda, gunakan path repo tujuan tanpa `https://` atau akhiran `.git`.

| Lokasi repo | Contoh path modul |
| --- | --- |
| GitHub pribadi | `github.com/johndoe/toko-online` |
| GitLab organisasi | `gitlab.com/perusahaan/toko-online` |
| Server Git internal | `git.example.com/tim/toko-online` |

1. Buka **hanya folder proyek baru** di VS Code. Tekan **Ctrl+Shift+H**
   dan matikan mode regex (`.*`).
2. Cari path lengkap dari hasil `go list -m`. Isi kolom pengganti dengan
   path tujuan. Pada **Files to include**, masukkan `go.mod, **/*.go`.
3. Tinjau hasilnya, lalu pilih **Replace All** dan simpan. Pastikan baris
   `module` di `go.mod` dan semua import internal, termasuk file tes, ikut berubah.
4. Verifikasi dari terminal proyek baru.

   ```powershell
   go list -m
   go test ./...
   ```

Generator modul berikutnya akan membaca path baru dari `go.mod`.

## Dari modul pertama sampai CRUD GraphQL

Contoh ini memakai proyek baru dan database development kosong. Jika
`.env` belum tersedia, ikuti [setup konfigurasi](#menjalankan-aplikasi).
Pastikan Docker Desktop aktif dan port 5432 serta 8000 tersedia.
Jalankan perintah berikut dari folder proyek. Hentikan Air terlebih dahulu
agar migrasi bisa ditinjau sebelum diterapkan.

```powershell
docker compose up -d --wait db
go run . generate module product --dry-run
go run . generate module product
go run . migrate validate --files
go run . migrate dry-run
```

Setelah meninjau SQL di `app/database/migration/modules/product/`, buat akun
lokal dan beri role admin untuk mencoba operasi tulis. Masukkan password
15–256 byte saat diminta. Jangan menyimpan password di kode.

```powershell
go run . migrate up
go run . create-user kamu@example.com
go run . set-role kamu@example.com admin
go test ./...
go run .
```

Biarkan terminal terakhir berjalan. Buka [Playground](http://localhost:8000/)
dan ikuti [langkah login](#login). Tempel access token di **HTTP HEADERS**
pada setiap tab yang membutuhkan autentikasi.

```json
{ "Authorization": "Bearer ACCESS_TOKEN" }
```

Periksa akun aktif dengan query ini. Field `role` harus bernilai `admin`
untuk mutation produk.

```graphql
query { me { id role } }
```

Jalankan operasi berikut **satu per satu**. Ganti angka `2` dengan ID
yang dikembalikan oleh `createProduct`. Seeder development mungkin sudah
mengisi satu produk. Jika mendapat 401, periksa access token. Untuk 403,
periksa role melalui `me`.

```graphql
mutation { createProduct(input: {name: "Kopi"}) { id name } }
query { view_product(id: 2) { id name } }
query { product_page(page: 1, limit: 10, search: "Kopi", sort_by: "name", sort_order: "ASC") {
  data { id name } current_page limit total_data total_page
} }
mutation { updateProduct(id: 2, input: {name: "Kopi susu"}) { id name } }
mutation { deleteProduct(id: 2) }
```

## Generator modul

Nama modul memakai huruf kecil snake_case, misalnya `order_item`.
Setiap modul baru memiliki schema PostgreSQL sendiri dengan pola
`<modul>.mod_<modul>`. Nama `public`, `information_schema` dan semua nama
berawalan `pg_` tidak boleh dipakai.
Generator membuat model, repository, service, resolver, schema, input,
type definition, seed contoh dan migrasi up/down. Ia juga mendaftarkan
modul di kedua root schema dan seeder. Migrasi ditemukan otomatis. Pertahankan komentar
`// generate:...` saat mengedit file tersebut. File modul lama tidak ditimpa.

Generator modul tidak membuka database. **Air yang sedang berjalan dapat langsung
memuat perubahan dan menerapkan migrasi development**. Jika ingin meninjau
SQL terlebih dahulu, hentikan app sebelum menjalankan generator. Gunakan
`docker compose up -d --build app` untuk image biasa setelah perubahan.
**Cadangkan data sebelum rollback.** Migrasi down menghapus tabel beserta
datanya, lalu menghapus schema jika kosong. Jika ada dependensi atau objek
lain di schema, `RESTRICT` membuat transaksi rollback gagal tanpa menghapusnya.

Untuk menambah field setelah generate, ubah model di `app/database/models/product`,
jalankan [model-first](#model-first-untuk-artikel-multibahasa), lalu sesuaikan
input, type definition, resolver, service, dan repository untuk field tersebut.
Perubahan model tidak otomatis menambah akses API. Helper `app/graphql/pagination`
menyediakan argumen, pembacaan parameter, tipe halaman dan perhitungan total.
Kolom sortir tambahan harus terdaftar eksplisit melalui `q.Validate("nama_kolom")`
di service. Gunakan nama kolom tetap dari kode.

Pada modul hasil generator, query memerlukan login dan mutation memerlukan role `admin`. Sesuaikan
`root-query.go` dan `root-mutation.go` untuk mengganti hak akses. Format
awal modul memiliki ID dan nama. Sesuaikan template di `app/generator/templates`
untuk kebutuhan domain lain.

## CI dan template CD

[CI](.github/workflows/ci.yml) berjalan pada pull request, push ke `dev`,
`main`, `feature/**`, `codex/**`, atau lewat Run workflow. Pemeriksaan meliputi
format, integritas modul, vet, race detector, govulncheck, pengujian PostgreSQL,
build Docker dan pengujian CRUD pada modul sementara. CI menggunakan database
sementara, tanpa rahasia deployment. Nama `ci_sample` dipakai untuk pengujian CI.

[Template CD](.github/templates/cd.yml.disabled) **nonaktif**. Template
disimpan di luar workflows, berekstensi .disabled dan memiliki kondisi false.
Tidak ada publikasi image, koneksi server, atau deployment dari CI.

Jika akan mengaktifkannya, siapkan terlebih dahulu:

1. Lindungi branch dev dan main. Buat environment development dan production
   di GitHub, dengan required reviewers untuk production. Batasi runner
   deployment hanya untuk workflow tepercaya.
2. Siapkan host Linux terpisah untuk kedua environment dengan Docker, curl,
   runner berlabel deploy-development atau deploy-production, jaringan
   Docker `golang-migration-<environment>-net`, PostgreSQL yang dapat dijangkau,
   serta `/etc/golang-migration/<environment>.env` dengan kredensial khusus host.
   Gunakan reverse proxy HTTPS menuju localhost:8000.
3. Sesuaikan target, backup dan strategi migrasi. Template membangun commit
   dari push yang lulus CI, memigrasikan database, menjalankan container dan
   memeriksa /ready. Jika gagal, template mencoba memulihkan image sebelumnya.
   Database tidak di-rollback otomatis. Image lama dapat menolak versi migrasi
   baru dan memerlukan pemulihan manual.
4. Setelah review, salin sebagai `.github/workflows/cd.yml` pada default branch
   dan hapus hanya baris `false &&`. Pertahankan pemeriksaan branch dan hasil CI.

## Menjalankan aplikasi

Untuk instalasi baru, pilih salah satu cara berikut dari root repo.
Jika `.env` sudah berisi `JWT_SECRET`, lewati langkah ini.

**Windows (PowerShell)**

```powershell
if (Test-Path .env) { throw "File .env sudah ada" }
$bytes = New-Object byte[] 32
[System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
$key = [BitConverter]::ToString($bytes).Replace('-', '').ToLowerInvariant()
(Get-Content .env.example) -replace '^JWT_SECRET=$', ("JWT_SECRET=" + $key) | Set-Content -Encoding ascii .env
```

**Linux (Bash dan OpenSSL)**

Blok ini membuat `.env` dengan izin baca dan tulis hanya untuk pemilik.
Jika file sudah ada, perintah berhenti tanpa menimpanya.

```bash
(
  set -C
  umask 077
  key=$(openssl rand -hex 32) || exit 1
  sed "s/^JWT_SECRET=.*/JWT_SECRET=$key/" .env.example > .env || exit 1
  chmod 600 .env
)
```

Untuk migrasi dari versi `API_TOKEN`, buat kunci baru dengan
`openssl rand -hex 32` atau gunakan nilai `$key` dari langkah PowerShell
tanpa menjalankan baris yang menulis file. Ganti hanya baris `API_TOKEN`
dengan `JWT_SECRET=<kunci_baru>` di `.env`.
Jangan memakai kembali token lama. JWT_SECRET hanya untuk server. Jangan
menyalinnya ke klien atau membagikan keluaran `docker compose config`.

```powershell
docker compose up -d --build
docker compose exec app ./golang-migration create-user kamu@example.com
```

Masukkan password unik sepanjang 15–256 byte saat diminta. Input disembunyikan.
Perintah ini hanya membuat akun baru. Email yang sudah ada tidak ditimpa.
Untuk Go lokal gunakan `docker compose stop app`, `docker compose up -d db`,
`go run . migrate up`, `go run . create-user kamu@example.com`, lalu `go run .`.

## Migrasi dan data contoh

Development otomatis menjalankan migrasi yang belum diterapkan dan seeder
pada startup. Production memeriksa versi dan menolak startup jika tertinggal.
Jalankan urutan berikut untuk deployment dengan Compose:

```powershell
docker compose build app
docker compose up -d --wait db
docker compose run --rm --no-deps app ./golang-migration migrate status
docker compose run --rm --no-deps app ./golang-migration migrate up
docker compose up -d --wait app
```

Pada aplikasi yang berjalan, gunakan `docker compose exec app ./golang-migration migrate status`.
Perintah CLI `seed` mengisi data contoh secara eksplisit. Untuk rollback, hentikan
app dan jalankan `docker compose run --rm --no-deps app ./golang-migration migrate down`.
Perintah tersebut membatalkan satu versi terakhir secara global.
**Cadangkan data lebih dulu.** Pada instalasi baru, rollback berulang bisa
menghapus tabel beserta data akun, sesi, dan token. SQL down memakai
`RESTRICT` agar objek lain yang bergantung pada tabel tidak ikut dihapus.

### Struktur migrasi per modul

Semua SQL ada di `app/database/migration/modules/<modul>/`. Setiap versi
memiliki sepasang file `.up.sql` dan `.down.sql`. Tabel, view, dan indeks
disimpan bersama modul pemiliknya. Urutan eksekusi mengikuti timestamp UTC
global sehingga tabel referensi tersedia sebelum tabel yang memakainya.

| Timestamp | Modul | Objek |
| --- | --- | --- |
| 20200101000001 | auth | Tabel users dan indeks email |
| 20200101000002 | auth | Tabel sessions dan indeks sesi |
| 20200101000003 | auth | Tabel refresh_tokens dan indeks sesi token |


### Model-first untuk artikel multibahasa

Gunakan Go dan database development dari root repo. Hentikan app Air selama
meninjau SQL agar hot reload tidak menerapkannya otomatis. Biarkan database
berjalan. Untuk modul yang sudah ada, lewati perintah `generate module`.

```powershell
docker compose stop app
docker compose up -d --wait db
go run . generate module article
go run . migrate dry-run
go run . migrate up
```

Tambahkan file `app/database/models/article/translation.go` di modul tersebut.
Contoh ini memakai `int32` untuk mencocokkan ID `serial` tabel utama.

```go
package article

type ArticleTranslation struct {
    ID           uint64
    ArticleID    int32   `gorm:"not null;uniqueIndex:ux_article_language"`
    Article      Article `gorm:"foreignKey:ArticleID;constraint:OnDelete:CASCADE"`
    LanguageCode string  `gorm:"size:10;not null;uniqueIndex:ux_article_language"`
    Title        string  `gorm:"size:255;not null"`
    Content      string
}

func (ArticleTranslation) TableName() string { return "article.article_translations" }
```

Jalankan pratinjau, lalu buat file dan periksa SQL up **dan** down sebelum menerapkan.

```powershell
go run . migrate diff article --dry-run
go run . migrate diff article
go run . migrate validate
go run . migrate dry-run
go run . migrate up
go run . migrate status
```

Setiap artikel dapat memiliki satu baris per bahasa. Bahasa baru cukup ditambahkan
sebagai data. Tabel tambahan tidak otomatis membuka operasi GraphQL baru.

Tanpa argumen modul, `go run . migrate diff` memeriksa semua modul. Jalankan
dari checkout tepercaya dengan Go terpasang. Perintah mengompilasi program
sementara untuk membaca model GORM di `app/database/models/<modul>/`, lalu
membandingkannya dengan katalog PostgreSQL dalam transaksi baca-saja.
Database harus sudah mengikuti seluruh migrasi repo. Gunakan database
development tanpa perubahan SQL di luar migrasi. Image runtime hanya memuat
binary dan SQL tertanam, sehingga pembuatan diff dilakukan di mesin developer.

- Gunakan struct publik dengan metode `TableName()` eksplisit. Struct publik
  dengan field `ID` juga terdeteksi memakai penamaan GORM, kecuali nama
  berakhiran `View`. Simpan DTO terpisah dari folder model.
- Diff mendukung schema, tabel dan kolom baru, pelebaran `varchar`, indeks
  sederhana atau unik, serta foreign key `belongs to` satu schema pada kolom
  baru. Kolom wajib pada tabel berisi data perlu strategi default atau backfill.
- Diff belum membandingkan seluruh definisi objek. Gunakan migrasi manual
  untuk rename, drop, perubahan default, nullability, perubahan tipe lainnya,
  indeks lama dengan nama sama, relasi lintas schema, view, atau transformasi data.
  Jangan menafsirkan hasil kosong sebagai bukti seluruh schema identik.

### Migrasi SQL manual dan validasi

```powershell
go run . generate migration article add_thumbnail --dry-run
go run . generate migration article add_thumbnail
```

Isi kedua file di `app/database/migration/modules/article/`. File yang hanya
berisi komentar TODO ditolak. Nama file mengikuti pola
`YYYYMMDDHHMMSS_deskripsi.up.sql` dan `.down.sql` dalam UTC. Urutan berlaku
global lintas modul. Versi duplikat atau sisipan sebelum versi yang telah
diterapkan ditolak. Jika dua branch berbenturan, beri versi baru pada pasangan
yang belum diterapkan. Commit kedua file bersama perubahan model.

| Perintah | Fungsi |
| --- | --- |
| `go run . migrate validate --files` | Periksa nama, pasangan, versi dan isi dasar file SQL tanpa database |
| `go run . migrate validate` | Cocokkan riwayat dan checksum dengan database, termasuk SQL down |
| `go run . migrate status` | Tampilkan versi applied dan pending |
| `go run . migrate dry-run` | Tampilkan SQL up yang pending tanpa menjalankannya |
| `go run . migrate check` | Gagal jika upgrade riwayat atau migrasi masih pending |
| `go run . migrate up` | Terapkan semua versi pending sesuai urutan |
| `go run . migrate down` | Batalkan satu versi terakhir jika tidak dilindungi |

Checksum SHA-256 menormalkan CRLF ke LF. Jangan edit file yang sudah diterapkan.
Validasi file tidak menjalankan SQL. Uji migrasi pada PostgreSQL sementara.
Setiap versi beserta catatan riwayatnya berjalan dalam satu transaksi.
Jika versi kedua gagal, versi pertama tetap tersimpan. Hindari `BEGIN`,
`COMMIT`, `ROLLBACK` dan operasi yang tidak dapat berjalan dalam transaksi
seperti `CREATE INDEX CONCURRENTLY`. Gunakan koneksi PostgreSQL langsung
atau session pooling karena advisory lock dipegang sepanjang proses.
Bangun ulang binary atau image setelah file SQL berubah.

## Hot reload, log, dan kesehatan

Untuk menjalankan Air di Docker Desktop, gunakan PowerShell:

```powershell
docker compose -f compose.yaml -f compose.dev.yaml up -d --build
docker compose logs -f app
```

Air memantau file Go dan SQL di `app` serta main.go dan modul Go. Mode ini
memaksa development. Binary CLI berada di `./tmp/golang-migration` dalam
container Air. Setelah perubahan .env atau dependensi, ulangi perintah build.
Kembali ke image biasa dengan `docker compose up -d --build`.

Log JSON menyertakan request_id, method, route, status dan duration_ms.
Header X-Request-ID menghubungkan respons dengan log. GET /health memeriksa
proses dan GET /ready memeriksa PostgreSQL (503 jika tidak siap).
Saat menerima SIGTERM atau Ctrl+C, server memberi request aktif hingga
15 detik untuk selesai sebelum koneksi ditutup.

## Pengujian

`go test ./...` menjalankan unit test. Pengujian integrasi menggunakan
PostgreSQL sementara di proyek Compose terpisah tanpa port host:

```powershell
docker compose -f compose.test.yaml up --build --exit-code-from tests --attach tests
docker compose -f compose.test.yaml down
```

## Login

Buka http://localhost:8000/ dalam mode development. Kosongkan HTTP HEADERS
dengan `{}`. Jalankan satu operasi per tab. Sebelum login, Playground mungkin
menampilkan "Server cannot be reached" karena introspeksi memerlukan autentikasi.

```graphql
mutation Login($input: LoginInput!) {
  login(input: $input) {
    access_token
    refresh_token
    expires_in
  }
}
```

Di QUERY VARIABLES masukkan email dan password yang dipakai saat membuat akun.

```json
{
  "input": {
    "email": "kamu@example.com",
    "password": "GANTI_DENGAN_PASSWORD_SENDIRI"
  }
}
```

Playground dapat menyimpan riwayat dan header di browser. Gunakan akun lokal
dan jangan membagikan tangkapan layar berisi password atau token.

## Membaca data

Di HTTP HEADERS masukkan access_token hasil login.

```json
{ "Authorization": "Bearer ACCESS_TOKEN" }
```

Untuk membaca identitas dan role sesi saat ini, jalankan:

```graphql
query { me { id role } }
```


## Refresh token

Refresh tidak memerlukan header Authorization. Gunakan refresh_token terbaru di QUERY VARIABLES.

```graphql
mutation Refresh($token: String!) {
  refreshToken(refresh_token: $token) {
    access_token
    refresh_token
    expires_in
  }
}
```

```json
{ "token": "REFRESH_TOKEN_TERBARU" }
```

Simpan kedua token baru dan perbarui HTTP HEADERS. Access token berlaku maksimal
15 menit. Sesi berakhir 7 hari sejak login. Setiap refresh token hanya bisa dipakai
sekali. Pemakaian ulang mencabut seluruh sesi, jadi hindari refresh paralel.
Access token sebelumnya tetap berlaku sampai kedaluwarsa atau sesi dicabut.

## Logout

Gunakan access token yang masih aktif di HTTP HEADERS.

```graphql
mutation {
  logout {
    success
  }
}
```

Logout mencabut semua token sesi tersebut. Sesi lain tetap aktif. Jika access token
kedaluwarsa, lakukan refresh dahulu. Hapus token dan variabel sensitif dari Playground.

## Mengatur akses query dan mutation

Daftarkan field di `app/graphql/schema/root-query.go` atau
`app/graphql/schema/root-mutation.go`. Aturan mengikuti jenis operasi dan nama
field asli, termasuk ketika klien memakai alias. Contoh pilihan untuk satu field
(gunakan salah satu):

```go
"view_product": middleware.Auth(features.Product.Get()),
"view_product": middleware.Role("admin", features.Product.Get()),
"view_product": middleware.Public(features.Product.Get()),
```

- `Public` melewati pemeriksaan access token. Login tetap memeriksa password dan refreshToken memeriksa refresh token.
- `Auth` meminta sesi aktif. Ini juga berlaku jika field didaftarkan tanpa pembungkus.
- `Role` meminta sesi aktif dan nama role yang sama persis. Token tidak valid menghasilkan HTTP 401, role yang tidak sesuai menghasilkan HTTP 403.

Setiap akun memiliki satu role. Akun baru dan akun yang sudah ada saat migrasi
mendapat `user`. Ubah melalui terminal dengan email akun yang sudah terdaftar.

```powershell
docker compose exec app ./golang-migration set-role kamu@example.com admin
```

Untuk mengembalikan role, ganti `admin` dengan `user`. Perubahan berlaku pada
request berikutnya. Jika mengubah kode root schema, bangun ulang aplikasi
dengan `docker compose up -d --build --no-deps app`. Hak akses field tidak
memeriksa kepemilikan baris. Gunakan `auth.CurrentUser(p.Context)` di resolver
untuk mendapatkan UserID dan Role saat perlu membatasi data per pengguna.

## Menambah mutation

Ikuti pola `LoginSchema()` di `app/graphql/schema/auth/auth.go`. Buat fungsi
schema per operasi di folder fitur terkait, lalu hubungkan ke resolver dan
tipe hasilnya. Misalnya, tambahkan method `Publish()` pada `Fields` di
`app/graphql/schema/product/product.go`, lalu daftarkan di `mutationFields`
pada `app/graphql/schema/root-mutation.go`.

```go
"publishProduct": middleware.Role("admin", features.Product.Publish()),
```

Middleware membaca daftar ini otomatis. Pada konfigurasi awal hanya `login`
dan `refreshToken` yang ditandai publik.

## Alur kode dan error API

Root schema menentukan akses. Resolver menerjemahkan input dan hasil GraphQL.
Service di `app/service/auth` dan modul lain menjalankan aturan bisnis.
Repository di `app/database/repo` menangani SQL. Untuk mengambil pengguna aktif,
impor `<path-modul>/app/service/auth`. Gunakan hasil `go list -m` sebagai
`<path-modul>`.

Gunakan `errors[0].extensions.code` untuk menentukan tindakan frontend. Contoh
respons HTTP 401 saat login gagal:

```json
{"errors":[{"message":"Email atau password salah.","extensions":{"code":"INVALID_CREDENTIALS","status":401}}]}
```

| Status | Kode | Tindakan |
| --- | --- | --- |
| 400 | INVALID_JSON, VALIDATION_ERROR | Periksa body, operasi dan variabel |
| 401 | UNAUTHORIZED, INVALID_TOKEN | Periksa header atau login kembali |
| 401 | INVALID_CREDENTIALS | Periksa email dan password |
| 401 | TOKEN_EXPIRED | Gunakan refresh token terbaru |
| 401 | INVALID_REFRESH_TOKEN | Login kembali |
| 403 | FORBIDDEN | Periksa role pengguna |
| 413, 415 | PAYLOAD_TOO_LARGE, UNSUPPORTED_MEDIA_TYPE | Periksa ukuran dan Content-Type |
| 429 | RATE_LIMITED | Tunggu sesuai Retry-After |
| 500, 504 | INTERNAL_SERVER_ERROR, TIMEOUT | Periksa layanan sebelum mengulangi operasi |

Daftarkan error yang aman untuk klien di `app/exception/errors.go`. API
mengembalikan error pertama. Detail error internal tidak dikirim ke klien.

## Konfigurasi

Pengaturan dibaca sekali saat startup melalui `app/config`. Variabel proses
didahulukan dari `.env`. Nilai opsional berikut berlaku jika tidak diatur.

| Variabel | Default | Fungsi |
| --- | --- | --- |
| ACCESS_TOKEN_TTL | 15m | Masa berlaku access token |
| SESSION_TTL | 168h | Batas umur sesi sejak login |
| SESSION_CLEANUP_ENABLED | true | Aktifkan pembersihan sesi otomatis (`true` atau `false`) |
| SESSION_CLEANUP_INTERVAL | 24h | Jeda antarjadwal pembersihan sejak server dimulai |
| SESSION_RETENTION | 168h | Lama menyimpan sesi setelah kedaluwarsa atau dicabut |
| SESSION_CLEANUP_BATCH_SIZE | 1000 | Maksimum sesi per transaksi (1–10000) |
| QUERY_TIMEOUT | 5s | Batas waktu context GraphQL dan database |
| API_RATE_LIMIT | 120 | Request per menit per IP |
| LOGIN_RATE_LIMIT | 5 | Percobaan login per menit per IP |
| DB_SSLMODE | disable | Mode TLS PostgreSQL untuk lingkungan lokal |
| ACTIVE_PORT | 8000 | Port HTTP di host |

Gunakan durasi Go dalam kelipatan detik, misalnya `30s`, `15m`, atau `24h`.
ACCESS_TOKEN_TTL tidak boleh melebihi SESSION_TTL. Setelah mengubah .env,
jalankan `docker compose up -d app` atau mulai ulang proses Go lokal.

- `APP_ENV=development` mengaktifkan Playground, introspeksi terautentikasi, dan seeder contoh.
- `APP_ENV=production` menonaktifkan ketiganya. Ini juga mode default jika APP_ENV kosong.
- Batas per IP dihitung per proses, termasuk login berhasil. Klien di balik proxy dapat berbagi kuota.
- Body JSON dibatasi 16 KiB. Kirim POST ke `/`. Satu request hanya boleh berisi satu operasi dengan satu field utama.
- PostgreSQL menyimpan akun, sesi dan hash refresh token di schema `auth`.
- Gunakan HTTPS, database dan kunci terpisah untuk produksi. Mengganti JWT_SECRET membatalkan tanda tangan access token lama. Refresh token tetap berlaku sampai sesi dicabut atau kedaluwarsa.

### Pembersihan sesi

Server Go menjalankan job di latar belakang tanpa endpoint tambahan.
Secara default, pemeriksaan pertama berjalan 24 jam setelah server mulai,
lalu setiap 24 jam. Restart mengulang hitungan interval. Jika server sering
direstart, gunakan interval yang lebih pendek dari waktu aktif server.

Sesi langsung ditolak saat kedaluwarsa atau dicabut. Masa retensi hanya
mengatur penyimpanan data. Misalnya, sesi yang dicabut saat logout hari
Senin pukul 10.00 dapat dihapus mulai Senin berikutnya pukul 10.00
dengan retensi `168h`, meskipun waktu kedaluwarsanya lebih lama.

**Penghapusan bersifat permanen.** Job menghapus baris `auth.sessions`
beserta seluruh hash refresh token terkait melalui `ON DELETE CASCADE`.
Akun dan riwayat rotasi sesi aktif tetap tersimpan untuk mendeteksi
pemakaian ulang token. Atur `SESSION_CLEANUP_ENABLED=false` untuk
menonaktifkan job, termasuk sebelum menjalankan versi ini pada database
lama jika riwayat sesi masih diperlukan.

Setiap batch memakai transaksi dengan batas waktu 30 detik. PostgreSQL
advisory lock membatasi penghapusan ke satu instance pada satu waktu.
Job memproses batch berikutnya selama batch sebelumnya penuh. Jika lock
sedang dipegang instance lain, job berhenti untuk jadwal tersebut.
Saat shutdown, server membatalkan pekerjaan dan menunggu job berhenti
sebelum menutup koneksi database.

Periksa log `session_cleanup` atau `session_cleanup_failed` dan nilai
`sessions_deleted` untuk melihat jumlah sesi yang berhasil dihapus.
Jika terjadi kegagalan, job mencoba lagi pada jadwal berikutnya.

```sh
docker compose logs app | grep session_cleanup
```

## Catatan skala ke multi-replica / microservice

Konfigurasi default repo ini siap dipakai sebagai single-instance (*modular monolith* full GraphQL). Saat nanti menjalankan beberapa replika atau memecah modul menjadi *subgraph* microservice tersendiri, tinjau hal berikut:

- **Rate limiter & trusted proxy (`app/context/middleware.go`, `app/app.go`)**: Pembatasan `limits` saat ini disimpan di memori per proses, dan `SetTrustedProxies(nil)` membaca `r.RemoteAddr` langsung. Pada multi-replica, pindahkan rate limiting ke GraphQL Gateway/reverse proxy atau Redis, lalu sesuaikan `SetTrustedProxies` agar IP klien asli tetap terbaca.
- **Aturan fragment & root field GraphQL (`app/context/middleware.go`)**: Parser saat ini hanya mengizinkan satu operasi dengan satu field utama dan menolak `FragmentDefinition` di luar mode `development`. Jika nanti service berada di belakang GraphQL Router/Federation yang mengirim fragment, longgarkan aturan tersebut khusus untuk traffic internal dari gateway.
- **Pemisahan Auth Service & kunci JWT**: Gunakan satu Auth Service untuk mengelola login, rotasi refresh token, dan schema `auth`. Service domain lain cukup memverifikasi token — pertimbangkan beralih dari `JWT_SECRET` simetris ke asymmetric key (RS256/EdDSA) agar service lain cukup memegang *public key*.
- **Isolasi schema & pool PostgreSQL (`app/utils/database.go`, `app/database/migration/migration.go`)**: Hindari `JOIN` SQL lintas schema antar modul agar tiap modul mudah dipisahkan. Migrasi sudah terlindungi `pg_advisory_xact_lock`, tetapi di produksi tetap jalankan `migrate up` sebagai langkah deploy terpisah sebelum replika baru naik. Saat jumlah replika bertambah, atur `SetMaxOpenConns` pada connection pool agar tidak melebihi batas `max_connections` PostgreSQL.
- **Header `X-Request-ID` (`app/logger/logger.go`)**: Logger sudah aman untuk kedua mode (meneruskan tepat satu header `X-Request-ID` yang valid berukuran 1–64 karakter `[a-zA-Z0-9_-]`, dan membuat ID acak baru jika tidak ada atau tidak valid). Di belakang reverse proxy/gateway, pastikan header `X-Request-ID` dari internet publik selalu ditimpa dengan ID baru di pintu depan.
