import { useContext, useEffect, useId, useRef, useState } from 'react';
import type { SubmitEvent } from 'react';

import { Judul } from './Judul';
import { type Bidang, keteranganStatus } from './konten';
import { KodeBlok } from './KodeBlok';
import { TombolSalin } from './TombolSalin';
import { Tingkat, type TingkatJudul } from './tingkat';

type Hasil =
    | { tahap: 'diam' }
    | { tahap: 'memuat' }
    | { tahap: 'selesai'; status: number; ms: number; isi: string; tunggu: string | null }
    | { tahap: 'gagal' };

interface Props {
    path: string;
    bidang: Bidang[];
    baseUrl: string;
    contoh: string;
    keteranganContoh: string;
    tombol: string;
}

function rapikan(teks: string): string {
    try {
        return JSON.stringify(JSON.parse(teks), null, 2);
    } catch {
        return teks;
    }
}

function bentukUrl(path: string, bidang: Bidang[], nilai: Record<string, string>): string {
    let hasil = path;
    const query = new URLSearchParams();

    for (const b of bidang) {
        const isi = (nilai[b.nama] ?? '').trim();

        if (b.lokasi === 'path') {
            hasil = hasil.replace(`{${b.nama}}`, encodeURIComponent(isi));
        } else if (isi !== '') {
            query.set(b.nama, isi);
        }
    }

    const teksQuery = query.toString();

    return teksQuery === '' ? hasil : `${hasil}?${teksQuery}`;
}

export function PanelCoba({ path, bidang, baseUrl, contoh, keteranganContoh, tombol }: Props) {
    const awal = Object.fromEntries(bidang.map((b) => [b.nama, b.awal]));
    const [nilai, setNilai] = useState<Record<string, string>>(awal);
    const [hasil, setHasil] = useState<Hasil>({ tahap: 'diam' });
    const kendali = useRef<AbortController | null>(null);
    const idDasar = useId();
    const tingkatInduk = useContext(Tingkat);

    useEffect(() => () => kendali.current?.abort(), []);

    const url = bentukUrl(path, bidang, nilai);
    const curl = `curl "${baseUrl}${url}"`;

    const jalankan = async (e: SubmitEvent<HTMLFormElement>) => {
        e.preventDefault();
        kendali.current?.abort();
        const pembatal = new AbortController();
        kendali.current = pembatal;

        setHasil({ tahap: 'memuat' });
        const mulai = performance.now();

        try {
            const respons = await fetch(url, { headers: { Accept: 'application/json' }, signal: pembatal.signal });
            const teks = await respons.text();

            setHasil({
                tahap: 'selesai',
                status: respons.status,
                ms: Math.round(performance.now() - mulai),
                isi: rapikan(teks),
                tunggu: respons.headers.get('Retry-After'),
            });
        } catch {
            if (!pembatal.signal.aborted) {
                setHasil({ tahap: 'gagal' });
            }
        }
    };

    return (
        <div className="mt-8">
            <Judul tingkat={Math.min(tingkatInduk + 1, 5) as TingkatJudul} className="text-base font-semibold">
                Coba langsung
            </Judul>
            <p className="mt-1 text-sm text-redam">Permintaan dikirim ke server ini dan dihitung dalam batas laju.</p>

            <form onSubmit={(e) => void jalankan(e)} className="mt-4 flex flex-wrap items-end gap-x-4 gap-y-3">
                {bidang.map((b) => (
                    <div key={b.nama} className="flex min-w-0 flex-col gap-1">
                        <label htmlFor={`${idDasar}-${b.nama}`} className="text-sm font-medium">
                            {b.label}
                        </label>
                        <input
                            id={`${idDasar}-${b.nama}`}
                            name={b.nama}
                            type={b.jenis}
                            min={b.jenis === 'number' ? 1 : undefined}
                            required={b.wajib}
                            placeholder={b.petunjuk}
                            value={nilai[b.nama] ?? ''}
                            onChange={(e) => setNilai({ ...nilai, [b.nama]: e.target.value })}
                            className="min-h-11 w-56 max-w-full rounded-sm border border-garis bg-kertas px-3 font-mono text-sm placeholder:text-redam sm:min-h-10"
                        />
                    </div>
                ))}
                <button
                    type="submit"
                    disabled={hasil.tahap === 'memuat'}
                    className="min-h-11 rounded-sm bg-tinta px-4 text-sm font-medium text-kertas hover:opacity-85 active:opacity-70 disabled:opacity-50 sm:min-h-10"
                >
                    {hasil.tahap === 'memuat' ? 'Menunggu respons' : tombol}
                </button>
            </form>

            <div className="mt-4 flex flex-col items-start gap-2 sm:flex-row sm:gap-3">
                <div className="w-full min-w-0 sm:flex-1">
                    <KodeBlok isi={curl} label="Perintah curl" />
                </div>
                <TombolSalin teks={curl} label="Salin curl" />
            </div>

            <div className="mt-4" aria-busy={hasil.tahap === 'memuat'}>
                <p className="mb-2 text-sm text-redam" role="status">
                    {hasil.tahap === 'diam' && keteranganContoh}
                    {hasil.tahap === 'memuat' && 'Menunggu respons dari server.'}
                    {hasil.tahap === 'gagal' && (
                        <span className="text-aksen">
                            Permintaan tidak sampai ke server. Periksa koneksi, lalu jalankan lagi.
                        </span>
                    )}
                    {hasil.tahap === 'selesai' && (
                        <span className={hasil.status >= 400 ? 'text-aksen' : undefined}>
                            {hasil.status} {keteranganStatus[hasil.status] ?? ''}, {hasil.ms} ms
                            {hasil.tunggu !== null && `. Coba lagi dalam ${hasil.tunggu} detik.`}
                        </span>
                    )}
                </p>
                <KodeBlok
                    json
                    tinggiMaks
                    label="Isi respons"
                    isi={hasil.tahap === 'selesai' ? hasil.isi : hasil.tahap === 'diam' ? contoh : ''}
                />
            </div>
        </div>
    );
}
