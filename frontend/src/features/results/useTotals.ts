import { type RefObject, useEffect, useRef, useState } from 'react';

import type { query } from '../../wailsjs/go/models';
import type { Row } from './blob';
import { type ColumnTotal, Totals } from './totals';

// useTotals counts the totals of the rows in buf while on. Rows are added
// as they come; the totals are given once reading ends.
export function useTotals(
  columns: query.Column[],
  buf: RefObject<{ rows: Row[] }>,
  count: number,
  on: boolean,
  reading: boolean,
): ColumnTotal[] | undefined {
  const acc = useRef<Totals>(undefined);
  const [totals, setTotals] = useState<ColumnTotal[]>();
  useEffect(() => {
    if (!on) return;
    acc.current ??= new Totals(columns);
    acc.current.take(buf.current.rows);
    if (!reading) setTotals(acc.current.result());
  }, [buf, columns, count, on, reading]);
  return on && !reading ? totals : undefined;
}
