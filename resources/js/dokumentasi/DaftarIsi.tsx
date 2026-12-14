import { bagian } from './konten';

interface Props {
    aktif: string;
    onPilih: () => void;
}

export function DaftarIsi({ aktif, onPilih }: Props) {
    return (
        <nav aria-label="Daftar isi">
            <ul className="flex flex-col">
                {bagian.map((b) => {
                    const sedangDibaca = aktif === b.id;
                    const bersarang = b.tingkat === 3;

                    return (
                        <li key={b.id}>
                            <a
                                href={`#${b.id}`}
                                onClick={onPilih}
                                aria-current={sedangDibaca ? 'location' : undefined}
                                className={`flex min-h-11 items-center border-l-2 text-[0.9375rem] hover:bg-permukaan lg:min-h-9 ${
                                    bersarang ? 'pl-6' : 'pl-3 font-medium'
                                } ${
                                    sedangDibaca
                                        ? 'border-aksen font-semibold text-tinta'
                                        : `border-garis hover:text-tinta ${bersarang ? 'text-redam' : 'text-tinta'}`
                                }`}
                            >
                                {b.judul}
                            </a>
                        </li>
                    );
                })}
            </ul>
        </nav>
    );
}
