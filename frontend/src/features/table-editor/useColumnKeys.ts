import { type FocusEvent, type KeyboardEvent, useRef } from 'react';

import type { RowHandlers } from './ColumnRow';
import { type Column, stepIn } from './model';

interface Place {
  row: number; // among the shown rows
  cell: number;
  field?: string; // of a cell whose place depends on the shown columns
}

interface ColumnKeysProps {
  cols: Column[];
  shown: number[]; // indexes of the shown columns, in order
  sel: number;
  sortable: boolean; // no search: the order can change
  h: RowHandlers;
  add: () => void;
  search: () => void;
}

const rowSelector = 'tbody tr[data-column]';

// useColumnKeys are the keys of the columns grid. Up and Down, or Enter, go
// along the column of cells; F2 selects the text; Esc takes back what was
// typed; Alt+Up and Alt+Down move the column; Insert adds one after it,
// Ctrl+Delete drops it, Ctrl+F searches.
export function useColumnKeys(p: ColumnKeysProps) {
  const before = useRef<{ i: number; column: Column }>(undefined);

  const onFocus = (e: FocusEvent) => {
    const place = placeOf(e.target);
    const i = place && p.shown[place.row];
    if (i === undefined) return;
    const column = p.cols[i];
    before.current = column && { i, column };
    p.h.select(i);
  };

  const onKeyDown = (e: KeyboardEvent<HTMLElement>) => {
    if (onCommand(e) || onCell(e)) e.preventDefault();
  };

  const onCommand = (e: KeyboardEvent<HTMLElement>): boolean => {
    const grid = e.currentTarget;
    const place = placeOf(e.target as Element);
    if (e.key === 'Insert' && !e.ctrlKey && !e.shiftKey && !e.altKey) {
      p.add(); // ends the search: the row is the index
      focusLater(grid, { row: Math.min(p.sel, p.cols.length - 1) + 1, cell: cells.name });
    } else if (e.key === 'Delete' && e.ctrlKey && p.cols[p.sel]) {
      // In a field too: Ctrl+Delete there would delete a word.
      const row = p.shown.indexOf(p.sel);
      p.h.remove(p.sel);
      const last = p.shown.length - 2; // without the dropped one
      if (row >= 0) focusLater(grid, { row: Math.min(row, last), cell: place?.cell ?? cells.name });
    } else if (e.key.toLowerCase() === 'f' && e.ctrlKey) p.search();
    else return false;
    return true;
  };

  const onCell = (e: KeyboardEvent<HTMLElement>): boolean => {
    if (e.ctrlKey || e.metaKey || e.shiftKey || e.nativeEvent.isComposing) return false;
    const place = placeOf(e.target as Element);
    // The arrows choose in a list.
    if (!place || e.target instanceof HTMLSelectElement) return false;
    const grid = e.currentTarget;
    const step = e.key === 'ArrowUp' ? -1 : e.key === 'ArrowDown' || e.key === 'Enter' ? 1 : 0;
    if (step !== 0) {
      const row = stepIn(place.row, step, p.shown.length);
      if (row === undefined) return true;
      if (e.altKey) {
        const from = p.shown[place.row];
        const to = p.shown[row];
        if (e.key === 'Enter' || !p.sortable || from === undefined || to === undefined) return true;
        p.h.move(from, to);
      }
      focusLater(grid, { ...place, row });
      return true;
    }
    if (e.altKey) return false;
    if (e.key === 'F2' && e.target instanceof HTMLInputElement) {
      e.target.select();
      return true;
    }
    if (e.key === 'Escape') return revert(place);
    return false;
  };

  // revert puts back the value the cell had when it got the focus.
  const revert = (place: Place): boolean => {
    const b = before.current;
    if (!b || p.shown[place.row] !== b.i) return false;
    const { name, notNull, default: def, description } = b.column;
    if (place.cell === cells.name) p.h.rename(b.i, name);
    else if (place.cell === cells.notNull) p.h.patch(b.i, { notNull });
    else if (place.cell === cells.default) p.h.patch(b.i, { default: def });
    else if (place.field === 'description') p.h.patch(b.i, { description });
    else return false;
    return true;
  };

  return { onFocus, onKeyDown };
}

// cells are the places of the editable cells in ColumnRow.
const cells = { name: 3, notNull: 6, default: 7 };

function placeOf(el: Element): Place | undefined {
  const td = el.closest('td');
  const tr = td?.closest<HTMLTableRowElement>('tr[data-column]');
  if (!td || !tr) return undefined;
  return { row: tr.sectionRowIndex, cell: td.cellIndex, field: td.dataset.field };
}

// focusLater goes to a cell once the changed rows are drawn.
function focusLater(grid: HTMLElement, to: Place) {
  requestAnimationFrame(() => {
    focusCell(grid, to);
  });
}

function focusCell(grid: HTMLElement, to: Place) {
  const td = grid.querySelectorAll<HTMLTableRowElement>(rowSelector)[to.row]?.cells[to.cell];
  const input = td?.querySelector('input');
  input?.focus();
  if (input && input.type !== 'checkbox') input.select();
  td?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
}
