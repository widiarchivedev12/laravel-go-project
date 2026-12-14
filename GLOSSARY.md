# Wrapper BMKG

API publik tanpa login yang membungkus data terbuka BMKG (cuaca dan gempa) di balik satu antarmuka milik sendiri, dan menyimpan riwayat datanya.

## Language

**Sumber**:
Layanan luar yang datanya dibungkus oleh API ini. Saat ini hanya BMKG.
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

**Snapshot**:
Salinan data dari Sumber yang disimpan di database sebagai riwayat, sehingga data lama tetap bisa dibaca setelah Sumber berubah atau tidak bisa dihubungi.
_Avoid_: Log, arsip, history

**Usang**:
Keadaan respons yang berisi Snapshot lama karena Sumber tidak dapat dihubungi, ditandai agar klien tahu data itu bukan yang terkini.
_Avoid_: Stale, kedaluwarsa, cache lama

## Relationships

- Sumber **BMKG** menyediakan **Prakiraan cuaca** dan **Gempa**
- Sebuah **Prakiraan cuaca** berlaku untuk tepat satu **Wilayah**
- Setiap **Snapshot** berasal dari tepat satu **Sumber**
