# API Publik

API publik tanpa login yang membungkus data terbuka BMKG (cuaca dan gempa) dan Bank Indonesia (kurs) di balik satu antarmuka milik sendiri, dan menyimpan riwayat datanya. Terdiri dari dua fitur: API BMKG dan API Kurs.

## Language

**API BMKG**:
Kelompok endpoint untuk Wilayah, Prakiraan cuaca, dan Gempa. Hanya pengelompokan di dokumentasi, tidak muncul di URL.
_Avoid_: Fitur cuaca, modul BMKG

**API Kurs**:
Kelompok endpoint untuk JISDOR dan Kurs transaksi. Hanya pengelompokan di dokumentasi, tidak muncul di URL.
_Avoid_: Fitur kurs, modul BI

**Sumber**:
Layanan luar yang datanya dibungkus oleh API ini. Saat ini BMKG dan Bank Indonesia.
_Avoid_: Provider, upstream, vendor

**Prakiraan cuaca**:
Perkiraan cuaca BMKG untuk satu wilayah pada rentang waktu ke depan.
_Avoid_: Weather, cuaca saja

**Wilayah**:
Satu kelurahan atau desa, dikenali lewat kode adm4 dan dicari lewat nama. Setiap Prakiraan cuaca diminta untuk satu Wilayah.
_Avoid_: Lokasi, daerah, kota

**Gempa**:
Satu kejadian gempa bumi yang dilaporkan BMKG.
_Avoid_: Earthquake, kejadian

**JISDOR**:
Kurs acuan USD/IDR harian yang diterbitkan Bank Indonesia pada hari kerja. Hanya untuk USD.
_Avoid_: Kurs acuan, kurs tengah

**Kurs transaksi**:
Kurs beli dan kurs jual Bank Indonesia untuk satu mata uang pada satu hari kerja.
_Avoid_: Kurs jual beli, rate

**Nominal**:
Jumlah unit mata uang asing yang dihargai oleh satu Kurs transaksi, misalnya 100 untuk JPY dan 1 untuk mata uang lain. Dikirim apa adanya dari Bank Indonesia.
_Avoid_: Satuan, pembagi

**Snapshot**:
Salinan data dari Sumber yang disimpan di database sebagai riwayat, sehingga data lama tetap bisa dibaca setelah Sumber berubah atau tidak bisa dihubungi.
_Avoid_: Log, arsip, history

**Usang**:
Keadaan respons yang berisi Snapshot lama karena Sumber tidak dapat dihubungi, ditandai agar klien tahu data itu bukan yang terkini.
_Avoid_: Stale, kedaluwarsa, cache lama

## Relationships

- Sumber **BMKG** menyediakan **Prakiraan cuaca** dan **Gempa**
- Sumber **Bank Indonesia** menyediakan **JISDOR** (USD saja) dan **Kurs transaksi** (16 mata uang)
- Sebuah **Prakiraan cuaca** berlaku untuk tepat satu **Wilayah**
- Setiap **Snapshot** berasal dari tepat satu **Sumber**
