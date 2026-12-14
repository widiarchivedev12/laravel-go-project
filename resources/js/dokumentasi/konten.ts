export interface Bagian {
    id: string;
    judul: string;
    tingkat: 2 | 3;
}

export const bagian: Bagian[] = [
    { id: 'mulai', judul: 'Mulai', tingkat: 2 },
    { id: 'api-bmkg', judul: 'API BMKG', tingkat: 2 },
    { id: 'gempa-terbaru', judul: 'Gempa terbaru', tingkat: 3 },
    { id: 'riwayat-gempa', judul: 'Riwayat gempa', tingkat: 3 },
    { id: 'cari-wilayah', judul: 'Cari wilayah', tingkat: 3 },
    { id: 'prakiraan-cuaca', judul: 'Prakiraan cuaca', tingkat: 3 },
    { id: 'data-usang', judul: 'Data usang', tingkat: 3 },
    { id: 'api-kurs', judul: 'API Kurs', tingkat: 2 },
    { id: 'jisdor', judul: 'JISDOR', tingkat: 3 },
    { id: 'kurs-terbaru', judul: 'Kurs terbaru', tingkat: 3 },
    { id: 'riwayat-kurs', judul: 'Riwayat kurs', tingkat: 3 },
    { id: 'membaca-kurs', judul: 'Membaca kurs', tingkat: 3 },
    { id: 'batas-laju', judul: 'Batas laju', tingkat: 2 },
    { id: 'kode-status', judul: 'Kode status', tingkat: 2 },
];

export interface Ringkasan {
    kelompok: 'API BMKG' | 'API Kurs';
    path: string;
    bagian: string;
    fungsi: string;
}

export const ringkasan: Ringkasan[] = [
    {
        kelompok: 'API BMKG',
        path: '/api/gempa/terbaru',
        bagian: 'gempa-terbaru',
        fungsi: 'Gempa terbaru yang dilaporkan BMKG',
    },
    {
        kelompok: 'API BMKG',
        path: '/api/gempa',
        bagian: 'riwayat-gempa',
        fungsi: 'Riwayat gempa yang sudah tersimpan',
    },
    {
        kelompok: 'API BMKG',
        path: '/api/wilayah',
        bagian: 'cari-wilayah',
        fungsi: 'Mencari kelurahan dan mengambil kodenya',
    },
    {
        kelompok: 'API BMKG',
        path: '/api/cuaca/{kode}',
        bagian: 'prakiraan-cuaca',
        fungsi: 'Prakiraan cuaca untuk satu kelurahan',
    },
    {
        kelompok: 'API Kurs',
        path: '/api/jisdor',
        bagian: 'jisdor',
        fungsi: 'Riwayat JISDOR, kurs acuan USD/IDR',
    },
    {
        kelompok: 'API Kurs',
        path: '/api/kurs',
        bagian: 'kurs-terbaru',
        fungsi: 'Kurs transaksi terbaru untuk 16 mata uang',
    },
    {
        kelompok: 'API Kurs',
        path: '/api/kurs/{mata_uang}',
        bagian: 'riwayat-kurs',
        fungsi: 'Riwayat kurs transaksi satu mata uang',
    },
];

export interface Bidang {
    nama: string;
    label: string;
    awal: string;
    lokasi: 'path' | 'query';
    jenis: 'text' | 'number';
    petunjuk?: string;
    wajib?: boolean;
}

export interface Rincian {
    nama: string;
    tipe: string;
    keterangan: string;
}

export const bungkus: Rincian[] = [
    {
        nama: 'sumber',
        tipe: 'object',
        keterangan: 'Nama sumber data dan kalimat atribusinya. Cantumkan atribusi ini saat menampilkan datanya.',
    },
    {
        nama: 'data',
        tipe: 'object | array',
        keterangan: 'Isi hasil permintaan. Bentuknya berbeda untuk tiap endpoint.',
    },
    {
        nama: 'usang',
        tipe: 'boolean',
        keterangan:
            'true jika data berasal dari salinan tersimpan karena sumbernya tidak terjangkau. Untuk kurs, artinya sinkronisasi terakhir gagal atau datanya lama tidak diperbarui.',
    },
    {
        nama: 'diambil_pada',
        tipe: 'string, UTC',
        keterangan: 'Waktu data diambil dari sumbernya. Pada respons usang, ini waktu salinan lama itu diambil.',
    },
];

export const bidangGempa: Rincian[] = [
    { nama: 'terjadi_pada', tipe: 'string, UTC', keterangan: 'Waktu gempa terjadi.' },
    { nama: 'lintang', tipe: 'number', keterangan: 'Koordinat lintang dalam derajat desimal.' },
    { nama: 'bujur', tipe: 'number', keterangan: 'Koordinat bujur dalam derajat desimal.' },
    { nama: 'magnitudo', tipe: 'number', keterangan: 'Magnitudo gempa.' },
    { nama: 'kedalaman_km', tipe: 'number', keterangan: 'Kedalaman pusat gempa dalam kilometer.' },
    {
        nama: 'lokasi',
        tipe: 'string',
        keterangan: 'Keterangan lokasi seperti yang ditulis BMKG, misalnya jarak dan arah dari kota terdekat.',
    },
    { nama: 'potensi', tipe: 'string', keterangan: 'Keterangan potensi tsunami dari BMKG.' },
    {
        nama: 'dirasakan',
        tipe: 'string | null',
        keterangan: 'Daftar wilayah yang merasakan gempa. null jika BMKG tidak mengisinya.',
    },
    { nama: 'diambil_pada', tipe: 'string, UTC', keterangan: 'Terakhir kali data gempa ini disinkronkan dari BMKG.' },
];

export const bidangPaginasi: Rincian[] = [
    { nama: 'data', tipe: 'array', keterangan: 'Isi halaman ini, paling banyak 15 entri.' },
    { nama: 'current_page', tipe: 'number', keterangan: 'Nomor halaman saat ini.' },
    { nama: 'last_page', tipe: 'number', keterangan: 'Nomor halaman terakhir.' },
    { nama: 'per_page', tipe: 'number', keterangan: 'Jumlah entri per halaman, selalu 15.' },
    { nama: 'total', tipe: 'number', keterangan: 'Jumlah seluruh entri yang cocok.' },
    {
        nama: 'next_page_url',
        tipe: 'string | null',
        keterangan: 'Alamat halaman berikutnya. null di halaman terakhir.',
    },
    { nama: 'prev_page_url', tipe: 'string | null', keterangan: 'Alamat halaman sebelumnya. null di halaman pertama.' },
];

export const bidangWilayah: Rincian[] = [
    { nama: 'kode', tipe: 'string', keterangan: 'Kode kelurahan (adm4). Pakai kode ini di /api/cuaca/{kode}.' },
    { nama: 'nama', tipe: 'string', keterangan: 'Nama kelurahan atau desa.' },
    { nama: 'kecamatan', tipe: 'string', keterangan: 'Nama kecamatan.' },
    {
        nama: 'kota',
        tipe: 'string',
        keterangan: 'Nama kabupaten atau kota, ditulis huruf kapital seperti di data Kepmendagri.',
    },
    {
        nama: 'provinsi',
        tipe: 'string',
        keterangan: 'Nama provinsi, ditulis huruf kapital seperti di data Kepmendagri.',
    },
];

export const bidangCuaca: Rincian[] = [
    {
        nama: 'lokasi',
        tipe: 'object',
        keterangan: 'Kelurahan yang diprakirakan: kode, desa, kecamatan, kota, dan provinsi.',
    },
    { nama: 'prakiraan', tipe: 'array', keterangan: 'Prakiraan berurutan menurut waktu, satu entri tiap 3 jam.' },
    { nama: 'waktu', tipe: 'string, UTC', keterangan: 'Waktu yang diprakirakan. Ada di setiap entri prakiraan.' },
    { nama: 'suhu_c', tipe: 'number', keterangan: 'Suhu udara dalam derajat Celsius.' },
    { nama: 'kelembapan_persen', tipe: 'number', keterangan: 'Kelembapan udara dalam persen.' },
    { nama: 'cuaca', tipe: 'string', keterangan: 'Kondisi cuaca dalam kata, misalnya Berawan.' },
    { nama: 'kecepatan_angin_kmj', tipe: 'number', keterangan: 'Kecepatan angin dalam kilometer per jam.' },
    {
        nama: 'arah_angin',
        tipe: 'string',
        keterangan: 'Arah asal angin, misalnya NW berarti angin datang dari barat laut.',
    },
    { nama: 'tutupan_awan_persen', tipe: 'number', keterangan: 'Persentase langit yang tertutup awan.' },
];

export interface Status {
    kode: string;
    arti: string;
}

export const statusGempaTerbaru: Status[] = [
    { kode: '200', arti: 'Berhasil. Cek usang untuk tahu apakah datanya baru atau salinan.' },
    { kode: '503', arti: 'BMKG tidak terjangkau dan belum ada gempa tersimpan.' },
];

export const statusRiwayat: Status[] = [
    { kode: '200', arti: 'Berhasil. Daftar kosong jika belum ada gempa tersimpan.' },
];

export const statusWilayah: Status[] = [
    { kode: '200', arti: 'Berhasil. data.data kosong jika tidak ada yang cocok.' },
    { kode: '400', arti: 'q kosong atau kurang dari 3 karakter.' },
];

export const statusCuaca: Status[] = [
    { kode: '200', arti: 'Berhasil. Cek usang untuk tahu apakah datanya baru atau salinan.' },
    { kode: '404', arti: 'Kode kelurahan tidak dikenal. BMKG tidak dihubungi untuk kode seperti ini.' },
    { kode: '503', arti: 'BMKG tidak terjangkau dan belum ada prakiraan tersimpan untuk kelurahan ini.' },
];

export const statusUmum: Status[] = [
    { kode: '200', arti: 'Berhasil.' },
    { kode: '400', arti: 'Parameter tidak valid. Isi errors menyebut parameter mana yang salah.' },
    { kode: '404', arti: 'Tidak ditemukan: kode kelurahan atau kode mata uang yang tidak dikenal.' },
    { kode: '429', arti: 'Melewati batas laju. Tunggu sebanyak detik di header Retry-After.' },
    { kode: '503', arti: 'Sumbernya tidak terjangkau dan belum ada salinan yang bisa disajikan.' },
];

const sumber = `"sumber": {
    "nama": "BMKG",
    "atribusi": "Data bersumber dari BMKG (Badan Meteorologi, Klimatologi, dan Geofisika)"
  }`;

export const contohGempaTerbaru = `{
  ${sumber},
  "data": {
    "terjadi_pada": "2026-12-12T11:20:37Z",
    "lintang": 3,
    "bujur": 126.81,
    "magnitudo": 5.4,
    "kedalaman_km": 10,
    "lokasi": "111 km Tenggara MELONGUANE-SULUT",
    "potensi": "Tidak berpotensi tsunami",
    "dirasakan": null,
    "diambil_pada": "2026-12-14T15:29:22.279166Z"
  },
  "usang": false,
  "diambil_pada": "2026-12-14T15:29:22.2812521Z"
}`;

export const contohRiwayatGempa = `{
  ${sumber},
  "data": {
    "current_page": 1,
    "data": [
      {
        "terjadi_pada": "2026-12-12T11:20:37Z",
        "lintang": 3,
        "bujur": 126.81,
        "magnitudo": 5.4,
        "kedalaman_km": 10,
        "lokasi": "111 km Tenggara MELONGUANE-SULUT",
        "potensi": "Tidak berpotensi tsunami",
        "dirasakan": null,
        "diambil_pada": "2026-12-14T15:29:22.279166Z"
      }
    ],
    "from": 1,
    "last_page": 1,
    "next_page_url": null,
    "per_page": 15,
    "prev_page_url": null,
    "to": 1,
    "total": 1
  }
}`;

export const contohWilayah = `{
  "data": {
    "current_page": 1,
    "data": [
      {
        "kode": "32.73.01.1002",
        "nama": "Gegerkalong",
        "kecamatan": "Sukasari",
        "kota": "KOTA BANDUNG",
        "provinsi": "JAWA BARAT"
      }
    ],
    "from": 1,
    "last_page": 1,
    "next_page_url": null,
    "per_page": 15,
    "prev_page_url": null,
    "to": 1,
    "total": 1
  }
}`;

export const contohCuaca = `{
  ${sumber},
  "data": {
    "lokasi": {
      "kode": "32.73.01.1001",
      "desa": "Sukarasa",
      "kecamatan": "Sukasari",
      "kota": "Kota Bandung",
      "provinsi": "Jawa Barat"
    },
    "prakiraan": [
      {
        "waktu": "2026-12-14T16:00:00Z",
        "suhu_c": 21,
        "kelembapan_persen": 94,
        "cuaca": "Berawan",
        "kecepatan_angin_kmj": 1.4,
        "arah_angin": "NW",
        "tutupan_awan_persen": 91
      },
      {
        "waktu": "2026-12-14T19:00:00Z",
        "suhu_c": 21,
        "kelembapan_persen": 92,
        "cuaca": "Cerah Berawan",
        "kecepatan_angin_kmj": 0.4,
        "arah_angin": "NE",
        "tutupan_awan_persen": 85
      }
    ]
  },
  "usang": false,
  "diambil_pada": "2026-12-14T15:29:22.900465Z"
}`;

export const bentukUsang = `{
  "sumber": { ... },
  "data": { ... },
  "usang": true,
  "diambil_pada": "2026-12-14T15:29:22Z"
}`;

export const contohGalat404 = `{
  "message": "db: no row in wilayah matched the query"
}`;

export const contohGalat400 = `{
  "message": "The q field must be at least 3 characters.",
  "errors": {
    "q": ["The q field must be at least 3 characters."]
  }
}`;

export const keteranganStatus: Record<number, string> = {
    200: 'OK',
    400: 'Bad Request',
    404: 'Not Found',
    429: 'Too Many Requests',
    503: 'Service Unavailable',
};

export const contohJisdor = `{
  "sumber": {
    "nama": "Bank Indonesia",
    "atribusi": "Data bersumber dari Bank Indonesia (www.bi.go.id). Proyek ini tidak berafiliasi dengan Bank Indonesia."
  },
  "data": {
    "current_page": 1,
    "data": [
      {
        "tanggal": "2026-12-14",
        "nilai": "18421.00",
        "diambil_pada": "2026-12-14T16:43:03.113016Z"
      },
      {
        "tanggal": "2026-12-11",
        "nilai": "18423.00",
        "diambil_pada": "2026-12-14T16:43:03.113016Z"
      }
    ],
    "from": 1,
    "last_page": 2,
    "per_page": 15,
    "to": 15,
    "total": 21
  }
}`;
export const contohKursTerbaru = `{
  "sumber": {
    "nama": "Bank Indonesia",
    "atribusi": "Data bersumber dari Bank Indonesia (www.bi.go.id). Proyek ini tidak berafiliasi dengan Bank Indonesia."
  },
  "data": [
    {
      "mata_uang": "USD",
      "tanggal": "2026-12-14",
      "nominal": 1,
      "beli": "18330.88",
      "jual": "18515.12",
      "diambil_pada": "2026-12-14T16:43:03.185144Z"
    },
    {
      "mata_uang": "EUR",
      "tanggal": "2026-12-14",
      "nominal": 1,
      "beli": "19813.85",
      "jual": "20014.84",
      "diambil_pada": "2026-12-14T16:43:03.249862Z"
    },
    {
      "mata_uang": "JPY",
      "tanggal": "2026-12-14",
      "nominal": 100,
      "beli": "11367.99",
      "jual": "11483.67",
      "diambil_pada": "2026-12-14T16:43:03.314601Z"
    }
  ],
  "usang": false,
  "diambil_pada": "2026-12-14T16:43:04.453108Z"
}`;
export const contohRiwayatKurs = `{
  "sumber": {
    "nama": "Bank Indonesia",
    "atribusi": "Data bersumber dari Bank Indonesia (www.bi.go.id). Proyek ini tidak berafiliasi dengan Bank Indonesia."
  },
  "data": {
    "current_page": 1,
    "data": [
      {
        "mata_uang": "JPY",
        "tanggal": "2026-12-14",
        "nominal": 100,
        "beli": "11367.99",
        "jual": "11483.67",
        "diambil_pada": "2026-12-14T16:43:03.314601Z"
      },
      {
        "mata_uang": "JPY",
        "tanggal": "2026-12-11",
        "nominal": 100,
        "beli": "11357.04",
        "jual": "11474.04",
        "diambil_pada": "2026-12-14T16:43:03.314601Z"
      },
      {
        "mata_uang": "JPY",
        "tanggal": "2026-12-10",
        "nominal": 100,
        "beli": "11348.95",
        "jual": "11465.14",
        "diambil_pada": "2026-12-14T16:43:03.314601Z"
      }
    ],
    "from": 1,
    "last_page": 1,
    "per_page": 15,
    "to": 3,
    "total": 3
  }
}`;
export const contohGalat400Tanggal = `{
  "errors": {
    "dari": [
      "The dari field must be a valid date."
    ]
  },
  "message": "The dari field must be a valid date."
}`;

export const jumlahJisdorContoh = 15;
export const jumlahKursContoh = 16;
export const jumlahBarisJpyContoh = 3;

export const mataUangDidukung = [
    'USD',
    'EUR',
    'JPY',
    'SGD',
    'AUD',
    'GBP',
    'CNY',
    'MYR',
    'SAR',
    'HKD',
    'CHF',
    'CAD',
    'KRW',
    'THB',
    'NZD',
    'AED',
];

export const bidangJisdor: Rincian[] = [
    {
        nama: 'tanggal',
        tipe: 'string, YYYY-MM-DD',
        keterangan: 'Tanggal JISDOR berlaku menurut Bank Indonesia. Hanya hari kerja.',
    },
    { nama: 'nilai', tipe: 'string, desimal', keterangan: 'JISDOR dalam rupiah untuk 1 USD.' },
    {
        nama: 'diambil_pada',
        tipe: 'string, UTC',
        keterangan: 'Terakhir kali baris ini disinkronkan dari Bank Indonesia.',
    },
];

export const bidangKurs: Rincian[] = [
    { nama: 'mata_uang', tipe: 'string', keterangan: 'Kode mata uang tiga huruf, salah satu dari 16 yang didukung.' },
    {
        nama: 'tanggal',
        tipe: 'string, YYYY-MM-DD',
        keterangan: 'Tanggal kurs berlaku menurut Bank Indonesia. Hanya hari kerja.',
    },
    {
        nama: 'nominal',
        tipe: 'number',
        keterangan: 'Jumlah unit mata uang asing yang dihargai oleh beli dan jual: 100 untuk JPY, 1 untuk yang lain.',
    },
    { nama: 'beli', tipe: 'string, desimal', keterangan: 'Kurs beli Bank Indonesia dalam rupiah per nominal unit.' },
    { nama: 'jual', tipe: 'string, desimal', keterangan: 'Kurs jual Bank Indonesia dalam rupiah per nominal unit.' },
    {
        nama: 'diambil_pada',
        tipe: 'string, UTC',
        keterangan: 'Terakhir kali baris ini disinkronkan dari Bank Indonesia.',
    },
];

export const statusJisdor: Status[] = [{ kode: '200', arti: 'Berhasil. Daftar kosong jika belum ada data tersimpan.' }];

export const statusKursTerbaru: Status[] = [
    { kode: '200', arti: 'Berhasil. Cek usang untuk tahu apakah sinkronisasi terakhir berhasil.' },
    { kode: '503', arti: 'Belum ada data kurs tersimpan di server.' },
];

export const statusRiwayatKurs: Status[] = [
    { kode: '200', arti: 'Berhasil. Daftar kosong jika tidak ada data pada rentang itu.' },
    { kode: '400', arti: 'dari atau sampai bukan tanggal YYYY-MM-DD, atau sampai lebih awal dari dari.' },
    { kode: '404', arti: 'Kode mata uang tidak didukung. Bank Indonesia tidak dihubungi untuk kode seperti ini.' },
];
