# Wrapper BMKG Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** API publik tanpa login yang membungkus data cuaca dan gempa BMKG dengan format respons sendiri, menyimpan riwayatnya di MySQL, dan tetap menjawab dari Snapshot saat BMKG tidak bisa dihubungi.

**Architecture:** Paket `bmkg` memanggil BMKG dan memetakan JSON-nya ke model milik kita. Paket `actions` menggabungkan klien, cache, dan Snapshot (satu fungsi per kasus penggunaan), dipakai bersama oleh handler dan scheduler. Handler tipis, satu paket per resource.

**Tech Stack:** Go 1.27, `go.laravel.com v0.3.0` (HTTP client, cache, scheduler, throttle, model/migrasi), MySQL.

**Spec:** [GLOSSARY.md](../../../GLOSSARY.md) (istilah) dan bagian "Keputusan yang disepakati" di bawah. Belum ada dokumen spec terpisah, keputusan ini hasil sesi tanya-jawab 2026-12-14.

## Keputusan yang disepakati

- API-only, tanpa autentikasi. Frontend Inertia/React dibiarkan, tidak disentuh.
- Satu **Sumber**: BMKG. **Prakiraan cuaca** (per **Wilayah** = kelurahan, kode adm4) dan **Gempa** (hanya feed gempa terbaru).
- Pencarian Wilayah lewat nama; hasilnya hanya kelurahan, lengkap dengan kecamatan, kota, provinsi. Klien memilih satu.
- Format respons sendiri (bukan meneruskan JSON BMKG).
- Gempa dipantau terjadwal. Cuaca disimpan sebagai Snapshot saat diminta dan cache kosong. Riwayat cuaca tidak dibuka lewat API; riwayat gempa dibuka.
- BMKG tidak bisa dihubungi: sajikan Snapshot terakhir dengan `usang: true` (status 200); jika belum ada Snapshot, 503.
- Rate limit per IP. Snapshot cuaca dihapus setelah 30 hari; Gempa disimpan selamanya.

## Global Constraints

- Identifier domain memakai istilah glossary: `Wilayah`, `Gempa`, `PrakiraanCuaca`, `SnapshotCuaca`. Jangan pakai `Region`, `Earthquake`, `Forecast`. Kunci JSON berbahasa Indonesia, snake_case.
- Nama tabel (override lewat `TableName()`): `wilayah`, `gempa`, `snapshot_cuaca`.
- URL: `GET /api/wilayah`, `GET /api/cuaca/{kode}`, `GET /api/gempa`, `GET /api/gempa/terbaru`. Route API otomatis di bawah `/api`.
- Setiap respons berisi data BMKG memuat kunci teratas `sumber` = `bmkg.Sumber`: `{"nama":"BMKG","atribusi":"Data bersumber dari BMKG (Badan Meteorologi, Klimatologi, dan Geofisika)"}` (BMKG mewajibkan atribusi).
- Bentuk respons cuaca dan gempa terbaru: `{"sumber":…, "data":…, "usang":bool, "diambil_pada":"RFC3339 UTC"}`. Riwayat gempa: `{"sumber":…, "data":<paginator>}`. Pencarian wilayah: `{"data":<paginator>}` (data Kemendagri, tanpa atribusi BMKG).
- Waktu selalu dari `date.Now(ctx)`, tidak pernah `time.Now`.
- Klien BMKG: `Timeout(5s)`, `Retry(2, 200ms)`, `TotalTimeout(8s)`, `EnsureSuccessful()`. Respons 200 yang bukan JSON sesuai harapan dihitung gagal.
- Cache cuaca 10 menit (`cuaca:{kode}`), cache gempa terbaru 1 menit (`gempa:terbaru`). Interval pantau gempa 5 menit. Retensi Snapshot cuaca 30 hari. Throttle 30 permintaan per menit per IP. Pencarian wilayah 15 per halaman, `q` minimal 3 karakter.
- Env baru (tambahkan ke `.env.example`): `BMKG_DATA_URL` (default `https://data.bmkg.go.id`), `BMKG_API_URL` (default `https://api.bmkg.go.id`). Path endpoint dipastikan di Task 1.
- Tes: `go test ./tests/feature -run <Nama>`. Butuh MySQL berjalan; `RefreshDatabase` memakai `DATABASE_URL`. Tes tidak boleh menyentuh jaringan: pakai `httpclienttest` dengan `PreventStrayRequests()`.
- Folder ini bukan repository git, jadi plan tidak berisi langkah commit. Akhiri tiap task dengan `gofmt -l .` (harus kosong) dan `go vet ./...`.

## Review Focus

Kasus yang tidak disebut spec tetapi paling mungkin menyulitkan pengguna. Tiap baris punya tesnya di task yang disebut.

1. `GET /api/cuaca/{kode}` dengan kode yang tidak ada di tabel `wilayah` harus 404 dan tidak memanggil BMKG (Task 5).
2. `GET /api/wilayah?q=%25%25%25` (`%%%`) tidak boleh mengembalikan seluruh tabel; `%` dan `_` diperlakukan sebagai karakter biasa (Task 4).
3. BMKG membalas 200 berisi HTML atau JSON yang bentuknya lain: diperlakukan gagal, jatuh ke Snapshot (Usang) atau 503, tidak pernah 500 (Task 1 dan 5).
4. Pemantau gempa berjalan dua kali dengan feed yang sama: tetap satu baris Gempa (Task 2).
5. `?page=0` dan `?page=abc` pada `/api/gempa` dan `/api/wilayah` tidak menghasilkan 500 (Task 3 dan 4).

---

## File Structure

| File | Tanggung jawab |
| --- | --- |
| `bmkg/client.go` | `Client`, `Sumber`, panggilan HTTP ke BMKG |
| `bmkg/gempa.go`, `bmkg/cuaca.go` | Pemetaan JSON BMKG ke model kita |
| `models/gempa.go`, `models/wilayah.go`, `models/snapshot_cuaca.go` | Model, `TableName()`, tipe `PrakiraanCuaca` |
| `database/migrations/2026_12_14_00000{1,2,3}_*.go` | Tabel `gempa`, `wilayah`, `snapshot_cuaca` |
| `database/factories/gempa.go`, `wilayah.go` | Factory untuk tes |
| `actions/gempa.go`, `actions/cuaca.go` | Kasus penggunaan: sinkron, cache, fallback Usang |
| `commands/wilayah_import.go` | Command `wilayah:import <file.csv>` |
| `commands/schedule.go` | `PantauGempa`, `PangkasSnapshotCuaca`, dan jadwalnya |
| `handlers/wilayah`, `handlers/cuaca`, `handlers/gempa`, `handlers/gempa/terbaru` | Handler HTTP |
| `routes/api.go`, `bootstrap/app.go`, `services/services.go` | Route, throttle, klien BMKG di services |
| `tests/testdata/bmkg/*.json`, `tests/testdata/wilayah.csv` | Fixture |
| `tests/feature/*_test.go` | Tes fitur |

---

### Task 1: Klien BMKG dan fixture

**Files:**
- Create: `bmkg/client.go`, `bmkg/gempa.go`, `bmkg/cuaca.go`, `models/gempa.go` (hanya struct), `models/snapshot_cuaca.go` (hanya tipe `PrakiraanCuaca`, `CuacaPerWaktu`, `LokasiCuaca`), `tests/testdata/bmkg/autogempa.json`, `tests/testdata/bmkg/cuaca.json`, `tests/feature/helpers_test.go`
- Modify: `services/services.go`, `.env.example`
- Test: `tests/feature/bmkg_test.go`

**Interfaces:**
- Produces:
  - `type SumberData struct { Nama string `json:"nama"`; Atribusi string `json:"atribusi"` }`, `var bmkg.Sumber SumberData` (nilai di Global Constraints)
  - `func NewClient(dataURL, apiURL string) *bmkg.Client`
  - `func (c *Client) GempaTerbaru(ctx context.Context) (models.Gempa, error)`
  - `func (c *Client) Cuaca(ctx context.Context, kode string) (models.PrakiraanCuaca, error)`
  - `services.Services.BMKG *bmkg.Client`
  - `models.Gempa{ID int64; TerjadiPada time.Time; Lintang, Bujur, Magnitudo, KedalamanKm float64; Lokasi, Potensi string; Dirasakan *string; DiambilPada, CreatedAt, UpdatedAt time.Time}` dengan tag `json` snake_case; `ID`, `CreatedAt`, `UpdatedAt` bertag `json:"-"`
  - `models.PrakiraanCuaca{Lokasi LokasiCuaca `json:"lokasi"`; Prakiraan []CuacaPerWaktu `json:"prakiraan"`}`; `LokasiCuaca{Kode, Desa, Kecamatan, Kota, Provinsi string}`; `CuacaPerWaktu{Waktu time.Time; SuhuC float64; KelembapanPersen int; Cuaca string; KecepatanAnginKmj float64; ArahAngin string; TutupanAwanPersen int}`
  - `tests/feature/helpers_test.go`: `func fixture(t *testing.T, name string) string` (membaca `../testdata/<name>`)

- [ ] **Step 1: Pastikan fondasi jalan**

Jalankan MySQL, atur `DATABASE_URL` di `.env`, lalu `go test ./...`.
Expected: dua tes bawaan (`TestTheAPIReportsLaravelsVersion`, tes welcome) PASS. Jika gagal karena koneksi, perbaiki dulu; task lain bergantung pada ini.

- [ ] **Step 2: Ambil fixture asli dari BMKG**

Dengan `curl`, simpan satu respons feed gempa terbaru ke `tests/testdata/bmkg/autogempa.json` dan satu respons prakiraan cuaca untuk `adm4=31.71.03.1001` ke `tests/testdata/bmkg/cuaca.json`. Kandidat URL: `https://data.bmkg.go.id/DataMKG/TEWS/autogempa.json` dan `https://api.bmkg.go.id/publik/prakiraan-cuaca?adm4=31.71.03.1001`. Jika salah satu tidak mengembalikan JSON, cari path yang benar di halaman data BMKG (`bmkg.go.id/data/gempabumi`, `bmkg.go.id/data/prakiraan-cuaca`) dan catat path final sebagai konstanta di `bmkg/client.go`. Jangan menebak bentuk JSON; baca fixture sebelum menulis pemetaan.

- [ ] **Step 3: Tulis tes yang gagal**

`TestKlienBMKGMemetakanGempaTerbaru`: fake `data.bmkg.go.id/*` dengan `httpclienttest.Text(fixture(t,"bmkg/autogempa.json")).WithHeader("Content-Type","application/json")`, panggil `services.From(client.Context()).BMKG.GempaTerbaru(client.Context())`; assert `Magnitudo`, `Lintang`, `Bujur`, `Lokasi` dan `TerjadiPada` (UTC) sama dengan isi fixture, `Potensi` tidak kosong.

`TestKlienBMKGMemetakanCuaca`: sama untuk `api.bmkg.go.id/*`; assert `Lokasi.Kode == "31.71.03.1001"`, `len(Prakiraan) > 0`, elemen pertama punya `Waktu` bukan zero dan `Cuaca` tidak kosong.

`TestKlienBMKGMenolakRespons200YangBukanJSON`: fake `*` dengan `httpclienttest.Text("<html>maintenance</html>")`; kedua method harus mengembalikan error, bukan model kosong (Review Focus 3).

`TestKlienBMKGMengembalikanErrorSaat429`: fake `Status(429)`; error non-nil dan `AssertSentCount` tidak lebih dari 3 (percobaan awal + 2 retry).

- [ ] **Step 4: Jalankan tes, harus gagal**

Run: `go test ./tests/feature -run KlienBMKG -v`
Expected: FAIL (paket `bmkg` belum ada).

- [ ] **Step 5: Implementasi**

Implementasikan interface di atas. `NewClient` membuat dua `httpclient.BaseURL(...)` (satu untuk data, satu untuk api) dengan opsi dari Global Constraints. Pemetaan menolak payload yang field wajibnya hilang (kembalikan error yang menyebut field). Tambahkan `BMKG: bmkg.NewClient(env.String("BMKG_DATA_URL", ...), env.String("BMKG_API_URL", ...))` ke `services.New` dan dua env ke `.env.example`.

- [ ] **Step 6: Jalankan tes, harus lulus**

Run: `go test ./tests/feature -run KlienBMKG -v`
Expected: PASS (4 tes).

- [ ] **Step 7: Rapikan**

Run: `gofmt -l . && go vet ./...`
Expected: tanpa output.

---

### Task 2: Simpan dan sinkronkan Gempa, pantau terjadwal

**Files:**
- Create: `database/migrations/2026_12_14_000001_create_gempa_table.go`, `database/factories/gempa.go`, `actions/gempa.go`
- Modify: `database/migrations/migrations.go`, `models/gempa.go` (tambah `TableName`), `commands/schedule.go`
- Test: `tests/feature/gempa_sinkron_test.go`

**Interfaces:**
- Consumes: `services.From(ctx).BMKG.GempaTerbaru`, `models.Gempa` (Task 1)
- Produces:
  - Tabel `gempa`: kolom sesuai `models.Gempa`, `Double` untuk angka, `Dirasakan` nullable; unique index `(terjadi_pada, lintang, bujur)`; index `terjadi_pada`
  - `func actions.SinkronkanGempa(ctx context.Context) (models.Gempa, error)`: ambil dari BMKG, simpan jika belum ada (kunci `terjadi_pada`+`lintang`+`bujur`), kembalikan baris tersimpan
  - `func commands.PantauGempa(ctx context.Context) error`: memanggil `SinkronkanGempa`, membuang hasilnya
  - `var factories.Gempa`

- [ ] **Step 1: Tulis tes yang gagal**

`TestSinkronkanGempaMenyimpanGempaBaru`: fake feed dengan fixture, panggil `actions.SinkronkanGempa(client.Context())`; `AssertDatabaseCount("gempa", 1)` dan `AssertDatabaseHas("gempa", db.Values{"magnitudo": <dari fixture>})`.

`TestSinkronkanGempaDuaKaliTetapSatuBaris` (Review Focus 4): panggil dua kali dengan feed sama; `AssertDatabaseCount("gempa", 1)`; kedua panggilan mengembalikan `ID` yang sama.

`TestSinkronkanGempaMenyimpanGempaBeruntun`: ganti fake ke feed dengan `DateTime` berbeda; hasilnya dua baris.

`TestSinkronkanGempaGagalTidakMenyentuhDatabase`: fake `FailedConnection()`; error non-nil, `AssertDatabaseCount("gempa", 0)`.

`TestPantauGempaDijadwalkanSetiapLimaMenit`: jalankan `client.Command("schedule:list")` dan `AssertOutputContains("pantau-gempa")`.

- [ ] **Step 2: Jalankan tes, harus gagal**

Run: `go test ./tests/feature -run Gempa -v`
Expected: FAIL (`actions` belum ada).

- [ ] **Step 3: Implementasi**

Migrasi `createGempaTable` (daftarkan di `migrations.All` dengan nama `2026_12_14_000001_create_gempa_table`). `SinkronkanGempa` memakai `model.FirstOrCreate` pada kunci unik (bentuk `db.Values{"terjadi_pada":…, "lintang":…, "bujur":…}`); jika terjadi tabrakan unik karena balapan, baca ulang barisnya. `DiambilPada = date.Now(ctx)`. Jadwal: `s.Call("pantau-gempa", PantauGempa).EveryFiveMinutes().WithoutOverlapping()` di `commands/schedule.go`, di samping jadwal `inspire` yang sudah ada.

- [ ] **Step 4: Jalankan tes, harus lulus**

Run: `go test ./tests/feature -run Gempa -v`
Expected: PASS.

- [ ] **Step 5: Rapikan**

Run: `gofmt -l . && go vet ./...`
Expected: tanpa output.

---

### Task 3: Endpoint Gempa

**Files:**
- Create: `handlers/gempa/gempa.go`, `handlers/gempa/terbaru/terbaru.go`
- Modify: `actions/gempa.go`, `routes/api.go`
- Test: `tests/feature/gempa_test.go`

**Interfaces:**
- Consumes: `actions.SinkronkanGempa`, `models.Gempa`, `bmkg.Sumber`
- Produces:
  - `type actions.Hasil[T any] struct { Data T `json:"data"`; Usang bool `json:"usang"`; DiambilPada time.Time `json:"diambil_pada"` }`
  - `var actions.ErrSumberTidakTersedia error`
  - `func actions.GempaTerbaru(ctx context.Context) (Hasil[models.Gempa], error)`: `cache.Remember` 1 menit atas `SinkronkanGempa`; jika gagal, ambil baris `gempa` terbaru (urut `terjadi_pada` menurun) dengan `Usang: true` dan `DiambilPada` dari kolomnya; jika tabel kosong, kembalikan `ErrSumberTidakTersedia`
  - `handlers/gempa.Index` (riwayat, `Paginate` 15 per halaman, urut `terjadi_pada` menurun lalu `id` menurun), `handlers/gempa/terbaru.Show`
  - Route `GET /gempa` dan `GET /gempa/terbaru`

- [ ] **Step 1: Tulis tes yang gagal**

`TestGempaTerbaruMengembalikanFormatSendiri`: fake feed fixture; `GetJSON("/api/gempa/terbaru").AssertOK()` dengan `AssertJSONPath("sumber.nama","BMKG")`, `AssertJSONPath("usang", false)`, `AssertJSONPath("data.magnitudo", <fixture>)`, `AssertJSONMissingPath("data.id")`.

`TestGempaTerbaruDicachePerMenit`: dua request berurutan; `AssertSentCount(1)`; setelah `client.Travel(2*time.Minute)` request ketiga membuat `AssertSentCount(2)`.

`TestGempaTerbaruMenyajikanSnapshotUsangSaatBMKGDown`: buat baris lewat `factories.Gempa.Create`, fake `FailedConnection()`; respons 200 dengan `usang == true` dan `data.magnitudo` milik baris itu.

`TestGempaTerbaruMengembalikan503TanpaSnapshot`: fake `Status(503)`, tabel kosong; `AssertServiceUnavailable()`.

`TestGempaTerbaruMenganggapHTMLSebagaiGagal` (Review Focus 3): fake `Text("<html>")` dengan satu baris di tabel; hasilnya `usang == true`, bukan 500.

`TestRiwayatGempaBerpaginasi`: buat 20 baris; `GetJSON("/api/gempa")`: `AssertJSONCount("data.data", 15)` dan `AssertJSONPath("sumber.nama","BMKG")`; `?page=2` berisi 5. Pastikan urutan menurun menurut waktu.

`TestRiwayatGempaMenerimaHalamanTidakValid` (Review Focus 5): `?page=0` dan `?page=abc` tidak 500 (`AssertOK` atau `AssertStatus(422)`; pilih satu perilaku dan tuliskan di tes).

- [ ] **Step 2: Jalankan tes, harus gagal**

Run: `go test ./tests/feature -run "GempaTerbaru|RiwayatGempa" -v`
Expected: FAIL (route 404).

- [ ] **Step 3: Implementasi**

Handler hanya memanggil action dan membungkus respons (`web.JSON(map[string]any{"sumber": bmkg.Sumber, …})` atau struct kecil di paket handler). `ErrSumberTidakTersedia` dipetakan ke `web.Abort(http.StatusServiceUnavailable)`. Daftarkan route di `routes/api.go`: `route.Get("/gempa", gempa.Index)` dan `route.Get("/gempa/terbaru", terbaru.Show)`.

- [ ] **Step 4: Jalankan tes, harus lulus**

Run: `go test ./tests/feature -run "GempaTerbaru|RiwayatGempa" -v`
Expected: PASS.

- [ ] **Step 5: Rapikan**

Run: `gofmt -l . && go vet ./...`
Expected: tanpa output.

---

### Task 4: Wilayah: impor dan pencarian

**Files:**
- Create: `database/migrations/2026_12_14_000002_create_wilayah_table.go`, `models/wilayah.go`, `database/factories/wilayah.go`, `commands/wilayah_import.go`, `handlers/wilayah/wilayah.go`, `tests/testdata/wilayah.csv`
- Modify: `database/migrations/migrations.go`, `commands/commands.go`, `routes/api.go`
- Test: `tests/feature/wilayah_test.go`

**Interfaces:**
- Produces:
  - Tabel `wilayah`: `id`, `kode` (string 20, unique), `nama`, `kecamatan`, `kota`, `provinsi` (string 150, semua not null), index pada `nama`, `kota`, `kecamatan`
  - `models.Wilayah{ID int64 `json:"-"`; Kode, Nama, Kecamatan, Kota, Provinsi string}`, `TableName() == "wilayah"`
  - `var factories.Wilayah` (default `Kode "31.71.03.1001"`, `Nama "Kemayoran"`, `Kecamatan "Kemayoran"`, `Kota "Kota Administrasi Jakarta Pusat"`, `Provinsi "DKI Jakarta"`)
  - Command `wilayah:import <file>`: CSV dua kolom `kode,nama` berisi semua tingkat (`31`, `31.71`, `31.71.03`, `31.71.03.1001`); hanya kode empat segmen yang menjadi baris `wilayah`, nama kecamatan/kota/provinsi diambil dari awalan kodenya; batch 1000 lewat `model.Upsert` dengan kunci `kode`
  - `handlers/wilayah.Index` untuk `GET /wilayah?q=`

- [ ] **Step 1: Siapkan data**

Ambil CSV Kepmendagri **2022** (sama dengan acuan BMKG, lihat Kepmendagri 100.1.1-6117 Tahun 2022). Periksa lisensi dan kelengkapannya sebelum dipakai, lalu catat sumber di komentar command. Untuk tes, buat `tests/testdata/wilayah.csv` kecil (minimal dua provinsi, dua kelurahan dengan nama mirip "Kemayoran" di kota berbeda, dan satu kelurahan di "Kota Bandung"). Jangan masukkan CSV penuh ke repo.

- [ ] **Step 2: Tulis tes yang gagal**

`TestImporWilayahMengisiKelurahanSaja`: `client.Command("wilayah:import ../testdata/wilayah.csv").AssertSuccessful()`; baris hanya untuk kode empat segmen; `AssertDatabaseHas("wilayah", db.Values{"kode":"31.71.03.1001","kecamatan":"Kemayoran","provinsi":"DKI Jakarta"})`.

`TestImporWilayahDuaKaliTidakMenggandakan`: jalankan dua kali, jumlah baris sama.

`TestImporWilayahMenolakFileTidakAda`: `AssertFailed()`.

`TestCariWilayahMenurutNamaKelurahan`, `…Kecamatan`, `…Kota`: tiga pencarian (`q=kemayoran`, `q=bandung`) mengembalikan baris yang cocok lengkap dengan `kode`, `nama`, `kecamatan`, `kota`, `provinsi`, tidak peka huruf besar-kecil, urut `nama` lalu `kode`.

`TestCariWilayahMewajibkanTigaKarakter`: `q=ab` dan tanpa `q` → `AssertStatus(422)`.

`TestCariWilayahMenganggapWildcardSebagaiTeksBiasa` (Review Focus 2): `q=%25%25%25` dan `q=___` mengembalikan `AssertJSONCount("data.data", 0)` ketika tidak ada nama yang memuat karakter itu.

`TestCariWilayahHalamanTidakValid` (Review Focus 5): `?page=0` dan `?page=abc` tidak 500, dengan perilaku yang sama seperti di Task 3.

- [ ] **Step 3: Jalankan tes, harus gagal**

Run: `go test ./tests/feature -run Wilayah -v`
Expected: FAIL.

- [ ] **Step 4: Implementasi**

Command mengikuti pola `commands/inspire.go` dengan `Arguments()` (satu argumen wajib `FILE`); daftarkan di `commands.All`. Handler: `r.Query[Filters]` dengan `Q string `json:"q"``, aturan `rule.Required` dan `rule.Min(3)`; query `model.Query[models.Wilayah]().WhereGroup(...)` dengan tiga `WhereLike(..., false)` digabung `or` pada `nama`, `kecamatan`, `kota`; escape `%` dan `_` pada `q` sebelum dipasang dan periksa di tes apakah `WhereLike` melakukannya sendiri (jika ya, hapus escape manual). Route `route.Get("/wilayah", wilayah.Index)`.

- [ ] **Step 5: Jalankan tes, harus lulus**

Run: `go test ./tests/feature -run Wilayah -v`
Expected: PASS.

- [ ] **Step 6: Impor data asli sekali (manual)**

Run: `go run . migrate && go run . wilayah:import <path/ke/csv-2022>` lalu jalankan `SELECT COUNT(*) FROM wilayah` di MySQL untuk memastikan jumlah kelurahan masuk akal (puluhan ribu). Catat jumlahnya di ringkasan akhir.

- [ ] **Step 7: Rapikan**

Run: `gofmt -l . && go vet ./...`
Expected: tanpa output.

---

### Task 5: Prakiraan cuaca dengan Snapshot dan fallback Usang

**Files:**
- Create: `database/migrations/2026_12_14_000003_create_snapshot_cuaca_table.go`, `actions/cuaca.go`, `handlers/cuaca/cuaca.go`
- Modify: `models/snapshot_cuaca.go` (tambah struct `SnapshotCuaca` dan `TableName`), `database/migrations/migrations.go`, `routes/api.go`
- Test: `tests/feature/cuaca_test.go`

**Interfaces:**
- Consumes: `models.Wilayah`, `bmkg.Client.Cuaca`, `actions.Hasil[T]`, `actions.ErrSumberTidakTersedia`
- Produces:
  - Tabel `snapshot_cuaca`: `id`, `kode_wilayah` (string 20), `data` (JSON), `diambil_pada` (timestamp), `timestamps`; index `(kode_wilayah, diambil_pada)`; index `diambil_pada`
  - `models.SnapshotCuaca{ID int64; KodeWilayah string; Data db.JSON[PrakiraanCuaca]; DiambilPada, CreatedAt, UpdatedAt time.Time}`
  - `func actions.Cuaca(ctx context.Context, w models.Wilayah) (Hasil[models.PrakiraanCuaca], error)`: `cache.Remember` 10 menit pada `cuaca:<kode>`; pada cache kosong panggil BMKG, simpan `SnapshotCuaca`, kembalikan; jika BMKG gagal, snapshot terbaru untuk `kode_wilayah` dengan `Usang: true`; tidak ada snapshot → `ErrSumberTidakTersedia`
  - `handlers/cuaca.Show` untuk `GET /cuaca/{kode}`: wilayah tidak ditemukan → 404 tanpa memanggil BMKG

- [ ] **Step 1: Tulis tes yang gagal**

`TestCuacaMengembalikanPrakiraanDanMenyimpanSnapshot`: `factories.Wilayah.Create(ctx)`, fake `api.bmkg.go.id/*` dengan fixture; `GetJSON("/api/cuaca/31.71.03.1001").AssertOK()` dengan `sumber.nama == "BMKG"`, `usang == false`, `data.lokasi.kode == "31.71.03.1001"`, `AssertJSONCount("data.prakiraan", …)` sesuai fixture; `AssertDatabaseCount("snapshot_cuaca", 1)`.

`TestCuacaDicacheSelama10Menit`: dua request → `AssertSentCount(1)` dan `AssertDatabaseCount("snapshot_cuaca", 1)`; setelah `client.Travel(11*time.Minute)` request ketiga → `AssertSentCount(2)` dan dua Snapshot.

`TestCuacaMenyajikanSnapshotTerakhirSebagaiUsang`: sukses sekali, `Travel(11*time.Minute)`, ganti perilaku BMKG menjadi `FailedConnection()` (pakai `httpclienttest.NewSequence` atau `AnswerFunc`); respons kedua 200 dengan `usang == true` dan `diambil_pada` waktu snapshot pertama.

`TestCuacaBMKGDownTanpaSnapshotMengembalikan503`: `AssertServiceUnavailable()`.

`TestCuacaMenyajikanSnapshotSaatBMKGMembatasi429`: fake `Status(429)` dengan satu snapshot ada → `usang == true`; `AssertSentCount` ≤ 3.

`TestCuacaKodeTidakDikenalMengembalikan404TanpaMemanggilBMKG` (Review Focus 1): kode `99.99.99.9999` dan kode berisi `../x`; `AssertNotFound()` dan `AssertNothingSent()`.

`TestCuacaMenganggapHTMLSebagaiGagal` (Review Focus 3): fake `Text("<html>")` dengan satu snapshot → `usang == true`.

- [ ] **Step 2: Jalankan tes, harus gagal**

Run: `go test ./tests/feature -run Cuaca -v`
Expected: FAIL.

- [ ] **Step 3: Implementasi**

Handler: cari `Wilayah` berdasarkan `kode` (`model.Query[...]().WhereEq("kode", r.PathValue("kode")).First(r)`; `*db.NotFoundError` sudah menjadi 404 lewat `web.Fail`). Cache menyimpan `Hasil[PrakiraanCuaca]` dengan `DiambilPada` waktu pengambilan. Penyimpanan Snapshot terjadi di dalam fungsi yang diberikan ke `Remember`, sehingga hanya terjadi saat cache kosong.

- [ ] **Step 4: Jalankan tes, harus lulus**

Run: `go test ./tests/feature -run Cuaca -v`
Expected: PASS.

- [ ] **Step 5: Rapikan**

Run: `gofmt -l . && go vet ./...`
Expected: tanpa output.

---

### Task 6: Pangkas Snapshot cuaca dan rate limit

**Files:**
- Modify: `commands/schedule.go`, `bootstrap/app.go`
- Test: `tests/feature/pangkas_test.go`, `tests/feature/throttle_test.go`

**Interfaces:**
- Consumes: `models.SnapshotCuaca`
- Produces: `func commands.PangkasSnapshotCuaca(ctx context.Context) error` (hapus baris `snapshot_cuaca` dengan `diambil_pada` lebih tua dari 30 hari; tabel `gempa` tidak disentuh), jadwal `pangkas-snapshot-cuaca` harian, dan `middleware.ThrottlePerMinute(30)` pada grup `api`

- [ ] **Step 1: Tulis tes yang gagal**

`TestPangkasSnapshotCuacaMenghapusYangLebihTuaDari30Hari`: sisipkan tiga baris `snapshot_cuaca` dengan `diambil_pada` 31, 30 (kurang sedikit), dan 1 hari lalu (pakai `date.Now(ctx)` dan `AddDate`); setelah `PangkasSnapshotCuaca`, hanya baris 31 hari yang hilang.

`TestPangkasSnapshotCuacaTidakMenyentuhGempa`: sisipkan Gempa berumur 1 tahun lewat `factories.Gempa`; tetap ada.

`TestPangkasSnapshotCuacaDijadwalkanHarian`: `schedule:list` memuat `pangkas-snapshot-cuaca`.

`TestAPIMembatasi30PermintaanPerMenitPerIP`: 30 kali `GetJSON("/api/version")` `AssertOK`, yang ke-31 `AssertTooManyRequests()` dengan header `Retry-After`; `client.WithIP("203.0.113.7")` masih `AssertOK`; setelah `client.Travel(2*time.Minute)` IP pertama kembali `AssertOK`.

- [ ] **Step 2: Jalankan tes, harus gagal**

Run: `go test ./tests/feature -run "Pangkas|Membatasi" -v`
Expected: FAIL.

- [ ] **Step 3: Implementasi**

Tambahkan `m.API.Append(middleware.ThrottlePerMinute(30))` di `bootstrap/app.go` (import `go.laravel.com/middleware`). Jadwal: `s.Call("pangkas-snapshot-cuaca", PangkasSnapshotCuaca).Daily()`.

- [ ] **Step 4: Jalankan seluruh tes**

Run: `go test ./...`
Expected: semua PASS, termasuk dua tes bawaan.

- [ ] **Step 5: Rapikan dan cek akhir**

Run: `gofmt -l . && go vet ./... && go build ./... && go run . schedule:list`
Expected: tanpa output dari tiga perintah pertama; `schedule:list` menampilkan `pantau-gempa` dan `pangkas-snapshot-cuaca`.

- [ ] **Step 6: Uji manual terhadap BMKG asli**

Jalankan aplikasi (`go run .` atau `go run . serve`; lihat `laravel list` untuk nama command dan port), lalu `curl <host>/api/gempa/terbaru` dan `curl <host>/api/cuaca/31.71.03.1001` (setelah `wilayah:import`). Periksa bentuk respons, atribusi, dan bahwa pemanggilan kedua tidak menambah Snapshot (cache). Laporkan hasilnya apa adanya, termasuk jika endpoint BMKG berbeda dari kandidat di Task 1.

---

## Self-Review

- **Cakupan spec:** BMKG saja (T1); Gempa terjadwal + dedup (T2); `terbaru` + riwayat + Usang + 503 (T3); Wilayah impor Kepmendagri 2022 + pencarian kelurahan dengan konteks kecamatan/kota/provinsi (T4); cuaca saat diminta + Snapshot + Usang + tidak dibuka riwayatnya (T5); retensi 30 hari hanya cuaca + rate limit per IP (T6); atribusi BMKG di semua respons BMKG (Global Constraints, dites di T3 dan T5); format respons sendiri (T1 pemetaan, T3/T5 tes bentuk). Tidak ada celah.
- **Konsistensi tipe:** `Hasil[T]`, `ErrSumberTidakTersedia`, `models.Gempa`, `models.PrakiraanCuaca`, `models.Wilayah`, `models.SnapshotCuaca`, `bmkg.Sumber`, `actions.SinkronkanGempa/GempaTerbaru/Cuaca`, `commands.PantauGempa/PangkasSnapshotCuaca` dipakai dengan nama yang sama di semua task.
- **Risiko yang diketahui:** bentuk JSON BMKG dan path endpoint belum diverifikasi (Task 1 Step 2 mewajibkannya). Perilaku `WhereLike` terhadap `%`/`_`, status `Abort` untuk klien JSON, dan lisensi CSV wilayah dipastikan saat implementasi. BMKG membatasi 60 permintaan/menit/IP: lalu lintas cuaca banyak-wilayah bisa melampauinya walau ada cache, dan itu ditangani lewat fallback Usang, bukan pembatas khusus.
