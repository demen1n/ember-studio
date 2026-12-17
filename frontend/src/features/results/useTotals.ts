import { useEffect, useMemo, useRef, useState } from 'react';

import type { query } from '../../wailsjs/go/models';
import type { Row } from './blob';
import { type ColumnTotal, Totals } from './totals';

// useTotals counts the totals while on: of the filtered rows, or of all
// those read. The latter are added as they come; the totals are given once
// reading ends.
export function useTotals(
  columns: query.Column[],
  rows: Row[],
  on: boolean,
  reading: boolean,
  filtered?: Row[],
): ColumnTotal[] | undefined {
  const acc = useRef<Totals>(undefined);
  const [all, setAll] = useState<ColumnTotal[]>();
  useEffect(() => {
    if (!on) return;
    acc.current ??= new Totals(columns);
    acc.current.take(rows);
    if (!reading) setAll(acc.current.result());
  }, [columns, on, reading, rows]);

  const ofFiltered = useMemo(() => {
    if (!on || !filtered) return undefined;
    const t = new Totals(columns);
    t.take(filtered);
    return t.result();
  }, [columns, filtered, on]);

  if (!on || reading) return undefined;
  return ofFiltered ?? all;
}
