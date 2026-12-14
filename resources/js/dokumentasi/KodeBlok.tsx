import type { ReactNode } from 'react';

const POLA = /("(?:\\.|[^"\\])*")(\s*:)?|\b(?:true|false|null)\b/g;

function sorotJson(teks: string): ReactNode[] {
    const hasil: ReactNode[] = [];
    let akhir = 0;

    for (const cocok of teks.matchAll(POLA)) {
        if (cocok.index > akhir) {
            hasil.push(teks.slice(akhir, cocok.index));
        }

        if (cocok[1] !== undefined && cocok[2] !== undefined) {
            hasil.push(
                <span key={cocok.index} className="text-kode-kunci">
                    {cocok[1]}
                </span>,
                cocok[2],
            );
        } else if (cocok[1] !== undefined) {
            hasil.push(cocok[1]);
        } else {
            hasil.push(
                <span key={cocok.index} className="text-kode-redam">
                    {cocok[0]}
                </span>,
            );
        }

        akhir = cocok.index + cocok[0].length;
    }

    hasil.push(teks.slice(akhir));

    return hasil;
}

interface Props {
    isi: string;
    label: string;
    json?: boolean;
    tinggiMaks?: boolean;
}

export function KodeBlok({ isi, label, json = false, tinggiMaks = false }: Props) {
    return (
        <pre
            tabIndex={0}
            aria-label={label}
            className={`kode-blok max-w-full overflow-x-auto rounded-md bg-kode-latar p-4 font-mono text-[0.8125rem] leading-6 text-kode-teks ${
                tinggiMaks ? 'max-h-[28rem] overflow-y-auto' : ''
            }`}
        >
            <code>{json ? sorotJson(isi) : isi}</code>
        </pre>
    );
}
