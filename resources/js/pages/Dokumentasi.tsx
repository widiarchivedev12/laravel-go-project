import { Head } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { useContext, useEffect, useRef, useState } from 'react';

import { DaftarIsi } from '../dokumentasi/DaftarIsi';
import { Jejak } from '../dokumentasi/Jejak';
import { Judul } from '../dokumentasi/Judul';
import { KodeBlok } from '../dokumentasi/KodeBlok';
import { PanelCoba } from '../dokumentasi/PanelCoba';
import { DaftarRincian, DaftarStatus } from '../dokumentasi/Rincian';
import { TombolSalin } from '../dokumentasi/TombolSalin';
import { TombolTema } from '../dokumentasi/TombolTema';
import { Tingkat, type TingkatJudul } from '../dokumentasi/tingkat';
import {
    bagian,
    bentukUsang,
    bidangCuaca,
    bidangGempa,
    bidangJisdor,
    bidangKurs,
    bidangPaginasi,
    bidangWilayah,
    bungkus,
    contohCuaca,
    contohGalat400,
    contohGalat400Tanggal,
    contohGalat404,
    contohGempaTerbaru,
    contohJisdor,
    contohKursTerbaru,
    contohRiwayatGempa,
    contohRiwayatKurs,
    contohWilayah,
    jumlahJisdorContoh,
    jumlahKursContoh,
    mataUangDidukung,
    ringkasan,
    statusCuaca,
    statusGempaTerbaru,
    statusJisdor,
    statusKursTerbaru,
    statusRiwayat,
    statusRiwayatKurs,
    statusUmum,
    statusWilayah,
} from '../dokumentasi/konten';

interface Props {
    nama: string;
    baseUrl: string;
}

const CONTOH_NYATA = 'Contoh respons nyata, diambil 14 Des 2026.';

function Bagian({
    id,
    judul,
    tingkat = 2,
    request,
    children,
}: {
    id: string;
    judul: string;
    tingkat?: 2 | 3;
    request?: string;
    children: ReactNode;
}) {
    return (
        <Tingkat.Provider value={tingkat}>
            <section id={id} aria-labelledby={`${id}-judul`} className={tingkat === 2 ? 'pt-20' : 'pt-16'}>
                <Judul
                    tingkat={tingkat}
                    id={`${id}-judul`}
                    className={
                        tingkat === 2 ? 'text-2xl font-semibold tracking-tight' : 'text-xl font-semibold tracking-tight'
                    }
                >
                    {judul}
                </Judul>
                {request !== undefined && (
                    <p className="mt-3 font-mono text-base break-all">
                        <span className="font-semibold">GET</span> <span className="font-medium">{request}</span>
                    </p>
                )}
                {children}
            </section>
        </Tingkat.Provider>
    );
}

function Kelompok({ id, judul, children }: { id: string; judul: string; children: ReactNode }) {
    return (
        <Tingkat.Provider value={2}>
            <section id={id} aria-labelledby={`${id}-judul`} className="mt-24 border-t border-garis pt-10">
                <Judul tingkat={2} id={`${id}-judul`} className="text-3xl font-semibold tracking-tight">
                    {judul}
                </Judul>
                <p className="mt-3 max-w-160">{children}</p>
            </section>
        </Tingkat.Provider>
    );
}

function Sub({ children }: { children: ReactNode }) {
    const induk = useContext(Tingkat);

    return (
        <Judul tingkat={Math.min(induk + 1, 5) as TingkatJudul} className="mt-8 text-base font-semibold">
            {children}
        </Judul>
    );
}

function Kode({ children }: { children: ReactNode }) {
    return <code className="rounded-sm bg-permukaan px-1 py-0.5 font-mono text-[0.9em]">{children}</code>;
}

function TautanBagian({ id, children }: { id: string; children: ReactNode }) {
    return (
        <a href={`#${id}`} className="underline underline-offset-4 hover:decoration-2">
            {children}
        </a>
    );
}

export default function Dokumentasi({ nama, baseUrl }: Props) {
    const [aktif, setAktif] = useState<string>('mulai');
    const [buka, setBuka] = useState(false);
    const pemicu = useRef<HTMLButtonElement>(null);

    useEffect(() => {
        const elemen = bagian.map((b) => document.getElementById(b.id)).filter((e): e is HTMLElement => e !== null);

        const pengamat = new IntersectionObserver(
            (entri) => {
                for (const e of entri) {
                    if (e.isIntersecting) {
                        setAktif(e.target.id);
                    }
                }
            },
            { rootMargin: '-15% 0px -75% 0px' },
        );

        elemen.forEach((e) => pengamat.observe(e));

        return () => pengamat.disconnect();
    }, []);

    useEffect(() => {
        if (!buka) {
            return;
        }

        const tutupDenganEscape = (e: KeyboardEvent) => {
            if (e.key === 'Escape') {
                setBuka(false);
                pemicu.current?.focus();
            }
        };

        document.addEventListener('keydown', tutupDenganEscape);

        return () => document.removeEventListener('keydown', tutupDenganEscape);
    }, [buka]);

    return (
        <>
            <Head title={`Dokumentasi ${nama}`}>
                <meta
                    name="description"
                    content={`Dokumentasi ${nama}: prakiraan cuaca dan gempa dari BMKG serta JISDOR dan kurs transaksi dari Bank Indonesia. Endpoint, parameter, contoh respons, dan batas laju.`}
                />
            </Head>

            <a
                href="#isi"
                className="sr-only focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-30 focus:bg-kertas focus:px-3 focus:py-2"
            >
                Lewati ke isi halaman
            </a>

            <div className="mx-auto min-h-screen max-w-304 bg-kertas font-sans text-base leading-7 text-tinta lg:grid lg:grid-cols-[14.5rem_minmax(0,1fr)] lg:gap-x-14 lg:px-8">
                <header className="sticky top-0 z-20 border-b border-garis bg-kertas px-5 lg:h-screen lg:overflow-y-auto lg:border-b-0 lg:px-0 lg:py-10">
                    <div className="flex min-h-14 items-center justify-between gap-3 lg:mb-4 lg:min-h-0">
                        <a href="#" className="text-lg font-semibold tracking-tight whitespace-nowrap hover:underline">
                            {nama}
                        </a>
                        <button
                            ref={pemicu}
                            type="button"
                            aria-expanded={buka}
                            aria-controls="daftar-isi"
                            onClick={() => setBuka(!buka)}
                            className="min-h-11 rounded-sm border border-garis px-3 text-sm font-medium whitespace-nowrap hover:bg-permukaan active:bg-garis lg:hidden"
                        >
                            Daftar isi
                        </button>
                    </div>
                    <div id="daftar-isi" className={`${buka ? 'block' : 'hidden'} pb-4 lg:block lg:pb-0`}>
                        <div className="mb-3 lg:mb-6">
                            <TombolTema />
                        </div>
                        <DaftarIsi aktif={aktif} onPilih={() => setBuka(false)} />
                    </div>
                </header>

                <main id="isi" className="min-w-0 px-5 pt-14 pb-24 lg:px-0 lg:pt-16">
                    <div className="max-w-208">
                        <h1 className="max-w-[16ch] text-4xl leading-[1.05] font-semibold tracking-tight text-balance sm:text-5xl lg:text-[3.5rem]">
                            Cuaca, gempa, dan kurs dalam satu API JSON
                        </h1>
                        <p className="mt-5 max-w-152 text-lg">
                            Prakiraan cuaca per kelurahan dan gempa terbaru dari BMKG, serta kurs dari Bank Indonesia,
                            dalam format respons yang seragam. Tidak perlu API key.
                        </p>
                        <div className="mt-10">
                            <Jejak />
                        </div>

                        <Bagian id="mulai" judul="Mulai">
                            <p className="mt-3 max-w-160">
                                Semua endpoint memakai metode <Kode>GET</Kode> dan mengembalikan JSON. Semua waktu dalam
                                UTC, ditandai akhiran <Kode>Z</Kode>.
                            </p>
                            <p className="mt-3 max-w-160">
                                {nama} punya dua fitur. <TautanBagian id="api-bmkg">API BMKG</TautanBagian> berisi
                                prakiraan cuaca dan gempa dari BMKG. <TautanBagian id="api-kurs">API Kurs</TautanBagian>{' '}
                                berisi JISDOR dan kurs transaksi dari Bank Indonesia.
                            </p>

                            <div className="mt-6 flex items-start gap-3">
                                <div className="min-w-0 flex-1">
                                    <p className="mb-1 text-sm font-medium">Alamat dasar</p>
                                    <KodeBlok isi={`${baseUrl}/api`} label="Alamat dasar API" />
                                </div>
                                <div className="pt-6">
                                    <TombolSalin teks={`${baseUrl}/api`} label="Salin alamat" />
                                </div>
                            </div>

                            <Sub>Endpoint</Sub>
                            {(['API BMKG', 'API Kurs'] as const).map((kelompok) => (
                                <div key={kelompok} className="mt-4">
                                    <p className="text-sm font-medium">{kelompok}</p>
                                    <ul className="mt-1 border-t border-garis">
                                        {ringkasan
                                            .filter((r) => r.kelompok === kelompok)
                                            .map((r) => (
                                                <li key={r.path} className="border-b border-garis">
                                                    <a
                                                        href={`#${r.bagian}`}
                                                        className="grid min-h-12 items-center gap-x-6 gap-y-0.5 py-3 hover:bg-permukaan sm:grid-cols-[minmax(0,17rem)_1fr]"
                                                    >
                                                        <span className="font-mono text-[0.9375rem] font-medium break-all underline decoration-garis underline-offset-4">
                                                            {r.path}
                                                        </span>
                                                        <span className="text-redam">{r.fungsi}</span>
                                                    </a>
                                                </li>
                                            ))}
                                    </ul>
                                </div>
                            ))}

                            <Sub>Bentuk respons</Sub>
                            <p className="mt-2 max-w-160">
                                Gempa terbaru, cuaca, dan kurs terbaru membungkus hasilnya dalam empat kunci ini.
                                Riwayat gempa, JISDOR, dan riwayat kurs memuat <Kode>sumber</Kode> dan <Kode>data</Kode>
                                . Pencarian wilayah hanya memuat <Kode>data</Kode>, karena kode wilayahnya berasal dari
                                Kepmendagri, bukan BMKG.
                            </p>
                            <DaftarRincian butir={bungkus} />
                        </Bagian>

                        <Kelompok id="api-bmkg" judul="API BMKG">
                            Prakiraan cuaca dan gempa dari BMKG. Cari kelurahan lewat nama, lalu pakai kodenya untuk
                            meminta prakiraan cuaca.
                        </Kelompok>

                        <Bagian id="gempa-terbaru" judul="Gempa terbaru" tingkat={3} request="/api/gempa/terbaru">
                            <p className="mt-3 max-w-160">
                                Gempa terbaru yang dilaporkan BMKG. Hasilnya disimpan sementara selama 1 menit, dan
                                server memantau BMKG setiap 5 menit.
                            </p>
                            <PanelCoba
                                path="/api/gempa/terbaru"
                                bidang={[]}
                                baseUrl={baseUrl}
                                contoh={contohGempaTerbaru}
                                keteranganContoh={CONTOH_NYATA}
                                tombol="Ambil gempa terbaru"
                            />
                            <Sub>Isi data</Sub>
                            <DaftarRincian butir={bidangGempa} />
                            <Sub>Kode status</Sub>
                            <DaftarStatus butir={statusGempaTerbaru} />
                        </Bagian>

                        <Bagian id="riwayat-gempa" judul="Riwayat gempa" tingkat={3} request="/api/gempa">
                            <p className="mt-3 max-w-160">
                                Gempa yang sudah tersimpan di server, yang terbaru lebih dulu. Satu halaman berisi 15
                                gempa. Entri di <Kode>data.data</Kode> berbentuk sama seperti isi data pada gempa
                                terbaru.
                            </p>
                            <PanelCoba
                                path="/api/gempa"
                                bidang={[
                                    {
                                        nama: 'page',
                                        label: 'page (opsional)',
                                        awal: '',
                                        lokasi: 'query',
                                        jenis: 'number',
                                        petunjuk: '1',
                                    },
                                ]}
                                baseUrl={baseUrl}
                                contoh={contohRiwayatGempa}
                                keteranganContoh={`${CONTOH_NYATA} Array links (tautan nomor halaman) tidak ditampilkan.`}
                                tombol="Ambil riwayat"
                            />
                            <Sub>Parameter</Sub>
                            <DaftarRincian
                                butir={[
                                    {
                                        nama: 'page',
                                        tipe: 'integer, opsional',
                                        keterangan:
                                            'Nomor halaman, dimulai dari 1. Nilai yang tidak valid tidak menyebabkan galat.',
                                    },
                                ]}
                            />
                            <Sub>Isi data</Sub>
                            <DaftarRincian butir={bidangPaginasi} />
                            <Sub>Kode status</Sub>
                            <DaftarStatus butir={statusRiwayat} />
                        </Bagian>

                        <Bagian id="cari-wilayah" judul="Cari wilayah" tingkat={3} request="/api/wilayah?q=">
                            <p className="mt-3 max-w-160">
                                Mencari kelurahan atau desa menurut nama kelurahan, kecamatan, atau kota. Huruf besar
                                dan kecil dianggap sama. Hasilnya berurutan menurut nama, lalu kode, 15 per halaman.
                                Pilih satu kelurahan, lalu pakai <Kode>kode</Kode>-nya untuk meminta prakiraan cuaca.
                            </p>
                            <PanelCoba
                                path="/api/wilayah"
                                bidang={[
                                    {
                                        nama: 'q',
                                        label: 'q (wajib)',
                                        awal: 'gegerkalong',
                                        lokasi: 'query',
                                        jenis: 'text',
                                        wajib: true,
                                    },
                                    {
                                        nama: 'page',
                                        label: 'page (opsional)',
                                        awal: '',
                                        lokasi: 'query',
                                        jenis: 'number',
                                        petunjuk: '1',
                                    },
                                ]}
                                baseUrl={baseUrl}
                                contoh={contohWilayah}
                                keteranganContoh={`${CONTOH_NYATA} Array links tidak ditampilkan.`}
                                tombol="Cari wilayah"
                            />
                            <Sub>Parameter</Sub>
                            <DaftarRincian
                                butir={[
                                    {
                                        nama: 'q',
                                        tipe: 'string, wajib',
                                        keterangan:
                                            'Kata yang dicari, minimal 3 karakter. Tanda % dan _ dianggap huruf biasa.',
                                    },
                                    {
                                        nama: 'page',
                                        tipe: 'integer, opsional',
                                        keterangan: 'Nomor halaman, dimulai dari 1.',
                                    },
                                ]}
                            />
                            <Sub>Isi data</Sub>
                            <p className="mt-2 max-w-160">
                                Bidang paginasi sama seperti riwayat gempa. Setiap entri di <Kode>data.data</Kode>{' '}
                                berisi:
                            </p>
                            <DaftarRincian butir={bidangWilayah} />
                            <p className="mt-4 max-w-160 text-sm text-redam">
                                Kode dan nama wilayah mengikuti Kepmendagri No. 100.1.1-6117 Tahun 2022, acuan yang sama
                                dengan BMKG.
                            </p>
                            <Sub>Kode status</Sub>
                            <DaftarStatus butir={statusWilayah} />
                        </Bagian>

                        <Bagian id="prakiraan-cuaca" judul="Prakiraan cuaca" tingkat={3} request="/api/cuaca/{kode}">
                            <p className="mt-3 max-w-160">
                                Prakiraan cuaca BMKG untuk satu kelurahan. <Kode>kode</Kode> diambil dari hasil
                                pencarian wilayah. Hasilnya disimpan sementara selama 10 menit, jadi permintaan berulang
                                tidak membebani BMKG.
                            </p>
                            <PanelCoba
                                path="/api/cuaca/{kode}"
                                bidang={[
                                    {
                                        nama: 'kode',
                                        label: 'kode (wajib)',
                                        awal: '31.71.03.1001',
                                        lokasi: 'path',
                                        jenis: 'text',
                                        wajib: true,
                                    },
                                ]}
                                baseUrl={baseUrl}
                                contoh={contohCuaca}
                                keteranganContoh={`${CONTOH_NYATA} Prakiraan dipotong: 2 dari 17 entri.`}
                                tombol="Ambil prakiraan"
                            />
                            <Sub>Parameter</Sub>
                            <DaftarRincian
                                butir={[
                                    {
                                        nama: 'kode',
                                        tipe: 'string, wajib, di path',
                                        keterangan: 'Kode kelurahan (adm4), misalnya 31.71.03.1001.',
                                    },
                                ]}
                            />
                            <Sub>Isi data</Sub>
                            <DaftarRincian butir={bidangCuaca} />
                            <Sub>Kode status</Sub>
                            <DaftarStatus butir={statusCuaca} />
                        </Bagian>

                        <Bagian id="data-usang" judul="Data usang" tingkat={3}>
                            <p className="mt-3 max-w-160">
                                Jika BMKG tidak bisa dihubungi, endpoint gempa terbaru dan cuaca tetap menjawab dengan
                                salinan terakhir yang tersimpan. Respons seperti ini berstatus 200 dengan{' '}
                                <Kode>usang</Kode> bernilai <Kode>true</Kode>, dan <Kode>diambil_pada</Kode> menunjukkan
                                kapan salinan itu diambil dari BMKG.
                            </p>
                            <div className="mt-4 max-w-md">
                                <KodeBlok json isi={bentukUsang} label="Bentuk respons usang" />
                            </div>
                            <p className="mt-4 max-w-160">
                                Jika belum ada salinan sama sekali, jawabannya 503. Salinan cuaca dihapus setelah 30
                                hari, jadi periksa <Kode>diambil_pada</Kode> sebelum memakai data usang. Setelah satu
                                permintaan ke BMKG gagal, server menunggu 30 detik sebelum mencoba lagi untuk data yang
                                sama.
                            </p>
                        </Bagian>

                        <Kelompok id="api-kurs" judul="API Kurs">
                            JISDOR dan kurs transaksi dari Bank Indonesia. Server mengambil datanya sekali sehari pada
                            hari kerja dan menyimpannya, jadi permintaan Anda tidak memanggil Bank Indonesia.
                        </Kelompok>

                        <Bagian id="jisdor" judul="JISDOR" tingkat={3} request="/api/jisdor">
                            <p className="mt-3 max-w-160">
                                Riwayat JISDOR, kurs acuan USD/IDR yang diterbitkan Bank Indonesia pada hari kerja. Yang
                                terbaru lebih dulu, 15 per halaman. JISDOR hanya ada untuk USD.
                            </p>
                            <PanelCoba
                                path="/api/jisdor"
                                bidang={[
                                    {
                                        nama: 'page',
                                        label: 'page (opsional)',
                                        awal: '',
                                        lokasi: 'query',
                                        jenis: 'number',
                                        petunjuk: '1',
                                    },
                                ]}
                                baseUrl={baseUrl}
                                contoh={contohJisdor}
                                keteranganContoh={`${CONTOH_NYATA} Halaman pertama, dipotong: 2 dari ${jumlahJisdorContoh} entri. Array links dan alamat halaman tidak ditampilkan.`}
                                tombol="Ambil JISDOR"
                            />
                            <Sub>Parameter</Sub>
                            <DaftarRincian
                                butir={[
                                    {
                                        nama: 'page',
                                        tipe: 'integer, opsional',
                                        keterangan:
                                            'Nomor halaman, dimulai dari 1. Nilai yang tidak valid tidak menyebabkan galat.',
                                    },
                                ]}
                            />
                            <Sub>Isi data</Sub>
                            <p className="mt-2 max-w-160">
                                Bidang paginasi sama seperti riwayat gempa. Setiap entri di <Kode>data.data</Kode>{' '}
                                berisi:
                            </p>
                            <DaftarRincian butir={bidangJisdor} />
                            <Sub>Kode status</Sub>
                            <DaftarStatus butir={statusJisdor} />
                        </Bagian>

                        <Bagian id="kurs-terbaru" judul="Kurs terbaru" tingkat={3} request="/api/kurs">
                            <p className="mt-3 max-w-160">
                                Kurs transaksi Bank Indonesia terbaru untuk 16 mata uang, satu baris per mata uang. Yang
                                tampil adalah tanggal terakhir yang tersedia untuk tiap mata uang, jadi di akhir pekan
                                atau hari libur Anda mendapat hari kerja terakhir.
                            </p>
                            <PanelCoba
                                path="/api/kurs"
                                bidang={[]}
                                baseUrl={baseUrl}
                                contoh={contohKursTerbaru}
                                keteranganContoh={`${CONTOH_NYATA} Ditampilkan 3 dari ${jumlahKursContoh} mata uang.`}
                                tombol="Ambil kurs terbaru"
                            />
                            <Sub>Isi data</Sub>
                            <p className="mt-2 max-w-160">
                                <Kode>data</Kode> berupa array, berurutan seperti daftar mata uang yang didukung. Setiap
                                entri berisi:
                            </p>
                            <DaftarRincian butir={bidangKurs} />
                            <Sub>Kode status</Sub>
                            <DaftarStatus butir={statusKursTerbaru} />
                        </Bagian>

                        <Bagian id="riwayat-kurs" judul="Riwayat kurs" tingkat={3} request="/api/kurs/{mata_uang}">
                            <p className="mt-3 max-w-160">
                                Riwayat kurs transaksi untuk satu mata uang, yang terbaru lebih dulu, 15 per halaman.
                                Batasi dengan rentang tanggal lewat <Kode>dari</Kode> dan <Kode>sampai</Kode>; kedua
                                batas ikut dihitung.
                            </p>
                            <PanelCoba
                                path="/api/kurs/{mata_uang}"
                                bidang={[
                                    {
                                        nama: 'mata_uang',
                                        label: 'mata_uang (wajib)',
                                        awal: 'jpy',
                                        lokasi: 'path',
                                        jenis: 'text',
                                        wajib: true,
                                    },
                                    {
                                        nama: 'dari',
                                        label: 'dari (opsional)',
                                        awal: '2026-12-10',
                                        lokasi: 'query',
                                        jenis: 'text',
                                        petunjuk: 'YYYY-MM-DD',
                                    },
                                    {
                                        nama: 'sampai',
                                        label: 'sampai (opsional)',
                                        awal: '2026-12-14',
                                        lokasi: 'query',
                                        jenis: 'text',
                                        petunjuk: 'YYYY-MM-DD',
                                    },
                                    {
                                        nama: 'page',
                                        label: 'page (opsional)',
                                        awal: '',
                                        lokasi: 'query',
                                        jenis: 'number',
                                        petunjuk: '1',
                                    },
                                ]}
                                baseUrl={baseUrl}
                                contoh={contohRiwayatKurs}
                                keteranganContoh={`${CONTOH_NYATA} JPY dari 2026-12-10 sampai 2026-12-14. Array links dan alamat halaman tidak ditampilkan.`}
                                tombol="Ambil riwayat kurs"
                            />
                            <Sub>Parameter</Sub>
                            <DaftarRincian
                                butir={[
                                    {
                                        nama: 'mata_uang',
                                        tipe: 'string, wajib, di path',
                                        keterangan:
                                            'Salah satu dari 16 kode yang didukung. Huruf besar dan kecil dianggap sama.',
                                    },
                                    {
                                        nama: 'dari',
                                        tipe: 'string, YYYY-MM-DD, opsional',
                                        keterangan: 'Hanya tanggal pada atau setelah ini.',
                                    },
                                    {
                                        nama: 'sampai',
                                        tipe: 'string, YYYY-MM-DD, opsional',
                                        keterangan:
                                            'Hanya tanggal pada atau sebelum ini. Tidak boleh lebih awal dari dari.',
                                    },
                                    {
                                        nama: 'page',
                                        tipe: 'integer, opsional',
                                        keterangan: 'Nomor halaman, dimulai dari 1.',
                                    },
                                ]}
                            />
                            <Sub>Isi data</Sub>
                            <p className="mt-2 max-w-160">
                                Bidang paginasi sama seperti riwayat gempa. Setiap entri di <Kode>data.data</Kode>{' '}
                                berbentuk sama seperti entri pada kurs terbaru.
                            </p>
                            <Sub>Kode status</Sub>
                            <DaftarStatus butir={statusRiwayatKurs} />
                        </Bagian>

                        <Bagian id="membaca-kurs" judul="Membaca kurs" tingkat={3}>
                            <Sub>Nominal</Sub>
                            <p className="mt-2 max-w-160">
                                <Kode>beli</Kode> dan <Kode>jual</Kode> dihargai per <Kode>nominal</Kode> unit mata uang
                                asing. JPY dihargai per 100 yen, jadi <Kode>nominal</Kode>-nya 100, sedangkan mata uang
                                lain per 1. Angkanya dikirim persis seperti di Bank Indonesia dan tidak dibagi. Untuk
                                harga per 1 yen, bagi <Kode>beli</Kode> atau <Kode>jual</Kode> dengan{' '}
                                <Kode>nominal</Kode>: 11367.99 dibagi 100 menjadi 113.6799.
                            </p>
                            <Sub>Angka berupa string</Sub>
                            <p className="mt-2 max-w-160">
                                Nilai uang dikirim sebagai string desimal, misalnya <Kode>"18330.88"</Kode>, supaya
                                tidak ada digit yang hilang di klien. Ubah ke tipe desimal di sisi Anda sebelum
                                menghitung.
                            </p>
                            <Sub>Hari kerja</Sub>
                            <p className="mt-2 max-w-160">
                                Bank Indonesia hanya menerbitkan kurs pada hari kerja, jadi tidak ada baris untuk Sabtu,
                                Minggu, dan hari libur. JISDOR terbit sekitar pukul 15.15 WIB. Server mengambil data
                                baru setiap hari kerja pukul 17.00 WIB.
                            </p>
                            <Sub>Usang</Sub>
                            <p className="mt-2 max-w-160">
                                Pada kurs terbaru, <Kode>usang</Kode> bernilai <Kode>true</Kode> jika pengambilan data
                                terakhir dari Bank Indonesia gagal, jika sudah lima hari tanpa pengambilan yang
                                berhasil, atau jika tanggal kurs terbaru lebih dari 14 hari yang lalu. Data yang tampil
                                tetap yang tersimpan, tetapi mungkin belum memuat hari kerja terbaru. Riwayat JISDOR dan
                                riwayat kurs tidak memuat penanda ini.
                            </p>
                            <Sub>Mata uang yang didukung</Sub>
                            <ul className="mt-3 flex max-w-160 flex-wrap gap-2">
                                {mataUangDidukung.map((kode) => (
                                    <li key={kode}>
                                        <Kode>{kode}</Kode>
                                    </li>
                                ))}
                            </ul>
                        </Bagian>

                        <Bagian id="batas-laju" judul="Batas laju">
                            <p className="mt-3 max-w-160">
                                Setiap alamat IP boleh mengirim 30 permintaan per menit ke semua endpoint{' '}
                                <Kode>/api</Kode>. Kuota pulih sedikit demi sedikit, bukan sekaligus di akhir menit.
                                Setiap respons memuat header <Kode>X-RateLimit-Limit</Kode> dan{' '}
                                <Kode>X-RateLimit-Remaining</Kode>.
                            </p>
                            <p className="mt-4 max-w-160">
                                Jika kuota habis, server menjawab 429 dengan header <Kode>Retry-After</Kode> berisi
                                jumlah detik yang harus ditunggu.
                            </p>
                        </Bagian>

                        <Bagian id="kode-status" judul="Kode status">
                            <DaftarStatus butir={statusUmum} />
                            <p className="mt-6 max-w-160">
                                Galat berbentuk JSON dengan kunci <Kode>message</Kode>. Galat validasi juga memuat{' '}
                                <Kode>errors</Kode> per parameter.
                            </p>
                            <div className="mt-4 grid max-w-160 gap-4">
                                <KodeBlok json isi={contohGalat404} label="Contoh galat 404" />
                                <KodeBlok json isi={contohGalat400} label="Contoh galat 400 pada pencarian wilayah" />
                                <KodeBlok json isi={contohGalat400Tanggal} label="Contoh galat 400 pada tanggal" />
                            </div>
                        </Bagian>

                        <footer className="mt-24 border-t border-garis pt-6 text-sm text-redam">
                            <p className="max-w-160">
                                Data cuaca dan gempa bersumber dari{' '}
                                <a
                                    href="https://www.bmkg.go.id"
                                    target="_blank"
                                    rel="noreferrer"
                                    className="text-tinta underline underline-offset-4 hover:decoration-2"
                                >
                                    BMKG (Badan Meteorologi, Klimatologi, dan Geofisika)
                                </a>
                                . Data kurs bersumber dari{' '}
                                <a
                                    href="https://www.bi.go.id"
                                    target="_blank"
                                    rel="noreferrer"
                                    className="text-tinta underline underline-offset-4 hover:decoration-2"
                                >
                                    Bank Indonesia
                                </a>
                                . Proyek ini tidak berafiliasi dengan BMKG maupun Bank Indonesia.
                            </p>
                        </footer>
                    </div>
                </main>
            </div>
        </>
    );
}
