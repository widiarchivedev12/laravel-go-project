import type { ReactNode } from 'react';

import type { TingkatJudul } from './tingkat';

interface Props {
    tingkat: TingkatJudul;
    id?: string;
    className?: string;
    children: ReactNode;
}

export function Judul({ tingkat, id, className, children }: Props) {
    const Tag = `h${tingkat}` as 'h2' | 'h3' | 'h4' | 'h5';

    return (
        <Tag id={id} className={className}>
            {children}
        </Tag>
    );
}
