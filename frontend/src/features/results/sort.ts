// Order of a result by its columns, made on the client: the query stays as
// the user wrote it.
import type { Row } from './blob';
import { compareDecimal } from './decimal';
import { kindOf } from './filter';

export interface SortBy {
  col: number;
  desc: boolean;
}

// canSort: BLOBs stay on the Go side, only their beginning is here.
export const canSort = (type: string) => type !== 'BLOB';

const texts = new Intl.Collator('ru');

function comparator(type: string): (a: unknown, b: unknown) => number {
  const kind = kindOf(type);
  if (kind === 'number')
    return (a, b) => compareDecimal(a as string | number, b as string | number);
  if (kind === 'text') return (a, b) => texts.compare(String(a), String(b));
  return (a, b) => {
    const x = String(a);
    const y = String(b);
    return x < y ? -1 : x > y ? 1 : 0;
  };
}

const isNull = (v: unknown) => v === null || v === undefined;

// sortRows orders the indexes of rows. NULLs come first, and last in the
// reverse order, as in Firebird; equal rows keep their order.
export function sortRows(rows: Row[], index: number[], by: SortBy[], types: string[]): number[] {
  const tests = by.map(({ col, desc }) => {
    const compare = comparator(types[col] ?? '');
    const sign = desc ? -1 : 1;
    return (a: Row, b: Row) => {
      const x = a[col];
      const y = b[col];
      if (isNull(x) || isNull(y)) return sign * (Number(isNull(y)) - Number(isNull(x)));
      return sign * compare(x, y);
    };
  });
  return [...index].sort((i, j) => {
    const a = rows[i] ?? [];
    const b = rows[j] ?? [];
    for (const t of tests) {
      const c = t(a, b);
      if (c !== 0) return c;
    }
    return i - j;
  });
}
