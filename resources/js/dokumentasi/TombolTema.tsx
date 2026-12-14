import { Moon, Sun } from 'lucide-react';
import { useEffect, useState } from 'react';

export function TombolTema() {
    const [gelap, setGelap] = useState(false);

    useEffect(() => {
        const tersimpan = document.documentElement.getAttribute('data-tema');
        setGelap(tersimpan ? tersimpan === 'gelap' : window.matchMedia('(prefers-color-scheme: dark)').matches);
    }, []);

    const ubah = () => {
        const tema = gelap ? 'terang' : 'gelap';
        setGelap(!gelap);
        document.documentElement.setAttribute('data-tema', tema);

        try {
            localStorage.setItem('tema', tema);
        } catch {
            // Penyimpanan diblokir: tema tetap berlaku sampai halaman ditutup.
        }
    };

    return (
        <button
            type="button"
            role="switch"
            aria-label="Mode gelap"
            title="Mode gelap"
            aria-checked={gelap}
            onClick={ubah}
            className="inline-flex min-h-11 items-center gap-2 rounded-sm border border-garis px-3 text-sm font-medium hover:bg-permukaan active:bg-garis sm:min-h-9"
        >
            {gelap ? <Moon size={16} aria-hidden="true" /> : <Sun size={16} aria-hidden="true" />}
        </button>
    );
}
