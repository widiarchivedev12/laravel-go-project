import { useEffect, useRef, useState } from 'react';

type Tahap = 'diam' | 'berhasil' | 'gagal';

interface Props {
    teks: string;
    label: string;
}

export function TombolSalin({ teks, label }: Props) {
    const [tahap, setTahap] = useState<Tahap>('diam');
    const pewaktu = useRef<number | undefined>(undefined);

    useEffect(() => () => window.clearTimeout(pewaktu.current), []);

    const salin = async () => {
        window.clearTimeout(pewaktu.current);

        try {
            await navigator.clipboard.writeText(teks);
            setTahap('berhasil');
        } catch {
            setTahap('gagal');
        }

        pewaktu.current = window.setTimeout(() => setTahap('diam'), 1800);
    };

    const tampil = tahap === 'berhasil' ? 'Tersalin' : tahap === 'gagal' ? 'Gagal menyalin' : label;

    return (
        <>
            <button
                type="button"
                onClick={() => void salin()}
                className="min-h-11 rounded-sm border border-garis px-3 text-sm font-medium text-tinta hover:bg-permukaan active:bg-garis sm:min-h-9"
            >
                {tampil}
            </button>
            <span className="sr-only" role="status">
                {tahap === 'diam' ? '' : tampil}
            </span>
        </>
    );
}
