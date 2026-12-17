import { useEffect, useMemo, useState } from 'react';

import type { query } from '../../wailsjs/go/models';
import type { Row } from './blob';
import { type Condition, filterRows, type Ready, ready } from './filter';

export interface Filtered {
  rows: Row[];
  index: number[]; // of the rows in the whole result
}

const delay = 300; // while a value is typed

// useFilter applies the conditions to the rows read so far, once reading
// ends. used are the conditions that are filled in; none filter nothing.
export function useFilter(
  columns: query.Column[],
  rows: Row[],
  on: boolean,
  conds: Condition[],
  reading: boolean,
): { used: Ready[]; filtered?: Filtered } {
  const [settled, setSettled] = useState(conds);
  useEffect(() => {
    const t = setTimeout(() => {
      setSettled(conds);
    }, delay);
    return () => {
      clearTimeout(t);
    };
  }, [conds]);

  const used = useMemo(
    () =>
      on
        ? ready(
            settled,
            columns.map((c) => c.type),
          )
        : [],
    [columns, on, settled],
  );

  const filtered = useMemo<Filtered | undefined>(() => {
    if (used.length === 0 || reading) return undefined;
    const index = filterRows(rows, used);
    return { index, rows: index.map((i) => rows[i] ?? []) };
  }, [reading, rows, used]);

  return { used, filtered };
}
