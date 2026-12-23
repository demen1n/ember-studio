// Comparison of two results: columns are matched by name, rows by a key.
import type { query } from '../../wailsjs/go/models';
import { isBlobRef, type Row } from './blob';
import { isNumericType } from './numbers';

export interface ResultData {
  columns: query.Column[];
  rows: Row[];
}

// SharedColumn is a column that both results have.
export interface SharedColumn {
  name: string;
  type: string;
  a: number; // its index in the first result
  b: number;
  numeric: boolean; // in both
}

export interface SharedColumns {
  shared: SharedColumn[];
  onlyA: string[];
  onlyB: string[];
}

// sharedColumns matches columns by name; of columns with the same name the
// first goes with the first, and so on.
export function sharedColumns(a: query.Column[], b: query.Column[]): SharedColumns {
  const free = b.map((c, i) => ({ name: c.name, type: c.type, i }));
  const shared: SharedColumn[] = [];
  const onlyA: string[] = [];
  a.forEach((c, i) => {
    const at = free.findIndex((x) => x.name === c.name);
    const [found] = at < 0 ? [] : free.splice(at, 1);
    if (!found) {
      onlyA.push(c.name);
      return;
    }
    const numeric = isNumericType(c.type) && isNumericType(found.type);
    shared.push({ name: c.name, type: c.type, a: i, b: found.i, numeric });
  });
  return { shared, onlyA, onlyB: free.map((c) => c.name) };
}

// norm is a value to compare by: 1, "1" and "1.00" are one number. Of a
// binary BLOB only the size is known here.
function norm(v: unknown, numeric: boolean): string | null {
  if (v === null || v === undefined) return null;
  if (isBlobRef(v)) return JSON.stringify([v.blob, v.size, v.hash ?? v.preview ?? '']);
  const s = typeof v === 'string' ? v : JSON.stringify(v);
  return numeric && /^-?\d+\.\d+$/.test(s) ? s.replace(/\.?0+$/, '') : s;
}

const keyText = (row: Row, cols: SharedColumn[], side: 'a' | 'b') =>
  JSON.stringify(cols.map((c) => norm(row[c[side]], c.numeric)));

// guessKey is the first column that tells the rows of both results apart;
// without one the key is empty: whole rows are compared.
export function guessKey(a: ResultData, b: ResultData, shared: SharedColumn[]): number[] {
  const unique = (rows: Row[], c: SharedColumn, side: 'a' | 'b') => {
    const seen = new Set<string>();
    for (const r of rows) {
      const v = norm(r[c[side]], c.numeric);
      if (v === null || seen.has(v)) return false;
      seen.add(v);
    }
    return true;
  };
  const at = shared.findIndex((c) => unique(a.rows, c, 'a') && unique(b.rows, c, 'b'));
  return at < 0 ? [] : [at];
}

export type RowStatus = 'added' | 'removed' | 'changed';

export interface DiffRow {
  status: RowStatus;
  a?: Row; // absent for an added row
  b?: Row; // absent for a removed one
  changed: number[]; // indexes of shared columns
}

export interface ResultDiff {
  rows: DiffRow[];
  same: number;
  // ambiguous counts the rows whose key others of the same result have too.
  // They are paired in their order, which may be wrong.
  ambiguous: number;
}

// diffResults compares two results by the key, indexes of shared columns.
// An empty key compares whole rows: nothing is changed then, only added and
// removed.
export function diffResults(
  a: ResultData,
  b: ResultData,
  shared: SharedColumn[],
  key: number[],
): ResultDiff {
  const by = key.length > 0 ? key.flatMap((i) => shared[i] ?? []) : shared;
  const left = new Map<string, Row[]>();
  for (const r of a.rows) {
    const k = keyText(r, by, 'a');
    const list = left.get(k);
    if (list) list.push(r);
    else left.set(k, [r]);
  }

  let ambiguous = 0;
  if (key.length > 0)
    for (const list of left.values()) if (list.length > 1) ambiguous += list.length;
  const taken = new Map<string, number>();
  const pairs = new Map<Row, DiffRow>(); // by the row of a
  const added: DiffRow[] = [];
  let same = 0;
  for (const r of b.rows) {
    const k = keyText(r, by, 'b');
    const n = taken.get(k) ?? 0;
    taken.set(k, n + 1);
    const was = left.get(k)?.[n];
    if (!was) {
      added.push({ status: 'added', b: r, changed: [] });
      continue;
    }
    const changed = shared.flatMap((c, i) =>
      norm(was[c.a], c.numeric) === norm(r[c.b], c.numeric) ? [] : [i],
    );
    if (changed.length === 0) same++;
    pairs.set(was, { status: 'changed', a: was, b: r, changed });
  }
  if (key.length > 0) for (const n of taken.values()) if (n > 1) ambiguous += n;

  const rows = a.rows.flatMap((r): DiffRow[] => {
    const pair = pairs.get(r);
    if (!pair) return [{ status: 'removed', a: r, changed: [] }];
    return pair.changed.length > 0 ? [pair] : [];
  });
  return { rows: [...rows, ...added], same, ambiguous };
}
