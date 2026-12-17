// Choosing a value of a foreign key from the referenced table.
import type { api } from '../../wailsjs/go/models';
import { isBlobRef } from '../results/blob';
import { type ColumnValue, param } from './model';

// lookupsOf are the foreign keys a result column is a part of.
export const lookupsOf = (src: api.DataSource | undefined, col: number): api.Lookup[] =>
  src?.lookups.filter((l) => l.columns.some((c) => c.index === col)) ?? [];

// lookupDoc names the list for the core. Without the slash of a query tab:
// the list has a transaction of its own, not the one of the editor.
export const lookupDoc = (docId: string) => `${docId.replaceAll('/', ':')}-lookup`;

// lookupKey is the key a row refers to now, by the referenced columns.
export const lookupKey = (l: api.Lookup, cells: unknown[]): ColumnValue[] =>
  l.columns.map((c) => {
    const v = cells[c.index];
    return { column: c.ref, value: isBlobRef(v) ? null : param(v) };
  });

// picked are the cells a chosen row of the referenced table gives: the
// result column and its value, for every column of the key.
export function picked(l: api.Lookup, names: string[], row: unknown[]): [number, unknown][] {
  return l.columns.flatMap((c): [number, unknown][] => {
    const i = names.indexOf(c.ref);
    return i < 0 ? [] : [[c.index, row[i]]];
  });
}
