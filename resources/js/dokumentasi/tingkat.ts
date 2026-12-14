import { createContext } from 'react';

export type TingkatJudul = 2 | 3 | 4 | 5;

export const Tingkat = createContext<TingkatJudul>(2);
