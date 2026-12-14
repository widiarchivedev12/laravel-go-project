import type { Rincian, Status } from './konten';

export function DaftarRincian({ butir }: { butir: Rincian[] }) {
    return (
        <dl className="mt-4 grid gap-y-4 sm:grid-cols-[13rem_minmax(0,1fr)] sm:gap-x-6">
            {butir.map((b) => (
                <div key={b.nama} className="contents">
                    <dt className="font-mono text-[0.875rem] font-medium wrap-break-word">{b.nama}</dt>
                    <dd className="-mt-3 sm:mt-0">
                        <span className="block text-sm text-redam">{b.tipe}</span>
                        <span className="block">{b.keterangan}</span>
                    </dd>
                </div>
            ))}
        </dl>
    );
}

export function DaftarStatus({ butir }: { butir: Status[] }) {
    return (
        <dl className="mt-4 grid gap-y-3 sm:grid-cols-[5rem_minmax(0,1fr)] sm:gap-x-6">
            {butir.map((b) => (
                <div key={b.kode} className="contents">
                    <dt className="font-mono text-[0.875rem] font-medium">{b.kode}</dt>
                    <dd className="-mt-2 sm:mt-0">{b.arti}</dd>
                </div>
            ))}
        </dl>
    );
}
