import type { ColDef } from 'ag-grid-community';

import type { query } from '../../wailsjs/go/models';
import { isNumericType } from './numbers';
import { TotalCell, type TotalCellParams } from './TotalCell';
import { type ColumnTotal, type TotalFn, totalFns } from './totals';

// ChosenFns are the totals chosen for columns, by index.
export type ChosenFns = Partial<Record<number, TotalFn>>;

const fnOf = (chosen: ChosenFns, i: number, type: string): TotalFn =>
  chosen[i] ?? totalFns(type)[0] ?? 'count';

// totalsCells are the cells of the totals row, pinned to the bottom.
export const totalsCells = (columns: query.Column[], totals: ColumnTotal[], fns: ChosenFns) =>
  columns.map((c, i) => totals[i]?.[fnOf(fns, i, c.type)]);

// totalColumn makes a column show TotalCell in the totals row.
export function totalColumn<T>(
  c: query.Column,
  i: number,
  fns: ChosenFns,
  onFn: (col: number, fn: TotalFn) => void,
): Pick<ColDef<T>, 'cellRendererSelector' | 'suppressKeyboardEvent'> {
  const params: TotalCellParams = {
    fns: totalFns(c.type),
    fn: fnOf(fns, i, c.type),
    numeric: isNumericType(c.type),
    onFn: (fn) => {
      onFn(i, fn);
    },
  };
  return {
    cellRendererSelector: (p) => (p.node.rowPinned ? { component: TotalCell, params } : undefined),
    // The list of totals takes its own keys.
    suppressKeyboardEvent: (p) => !!p.node.rowPinned && p.event.target instanceof HTMLSelectElement,
  };
}
