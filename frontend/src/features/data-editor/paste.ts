// Cells pasted into an editable result from a spreadsheet or another grid.
import { normalize, kindOf } from '../results/filter';
import type { DataRow } from './model';
import { typed } from './model';

// parseClip reads the text of a spreadsheet: tabs between cells, quotes
// around those with tabs, quotes and ends of lines.
export function parseClip(text: string): string[][] {
  const rows: string[][] = [];
  let row: string[] = [];
  let at = 0;
  const s = text.replace(/\r\n/g, '\n');
  while (at < s.length) {
    let cell: string;
    const quoted = s[at] === '"' ? /"((?:[^"]|"")*)"(?=[\t\n]|$)/y : undefined;
    if (quoted) quoted.lastIndex = at;
    const m = quoted?.exec(s);
    if (m) {
      cell = (m[1] ?? '').replace(/""/g, '"');
      at += m[0].length;
    } else {
      const end = s.slice(at).search(/[\t\n]/);
      cell = end < 0 ? s.slice(at) : s.slice(at, at + end);
      at += cell.length;
    }
    row.push(cell);
    if (s[at] === '\t' && at === s.length - 1) row.push('');
    if (s[at] !== '\t') {
      rows.push(row);
      row = [];
    }
    at++;
  }
  if (row.length > 0) rows.push(row);
  return rows;
}

// pasted is the value of a cell for a column. An empty one is NULL: that is
// how the grids copy it.
export function pasted(text: string, type: string): unknown {
  if (text === '') return null;
  if (type === 'BOOLEAN') {
    if (/^(true|истина|1)$/i.test(text.trim())) return true;
    if (/^(false|ложь|0)$/i.test(text.trim())) return false;
  }
  const kind = kindOf(type);
  if (kind === 'date' || kind === 'timestamp' || kind === 'time')
    return normalize(kind, text) ?? text;
  return typed(text, type);
}

export interface PasteTarget {
  rows: DataRow[];
  types: string[]; // of the columns
  order: number[]; // columns as they stand on the screen
  top: number;
  left: number; // in order
  bottom: number; // of the chosen cells
  right: number;
  grow: boolean; // rows past the last one become new rows
  editable: (row: DataRow | undefined, col: number) => boolean; // undefined: a new row
}

export interface PastePlan {
  cells: { id: string; col: number; value: unknown }[];
  added: unknown[][]; // new rows
  skipped: number; // cells that cannot be changed
  lost: number; // rows that had no place
}

// planPaste lays the cells from the corner of the chosen ones; a single
// value fills all of them.
export function planPaste(clip: string[][], t: PasteTarget): PastePlan {
  const plan: PastePlan = { cells: [], added: [], skipped: 0, lost: 0 };
  const single = clip.length === 1 && clip[0]?.length === 1;
  const height = single ? Math.min(t.bottom, t.rows.length - 1) - t.top + 1 : clip.length;
  for (let r = 0; r < height; r++) {
    const row = t.rows[t.top + r];
    if (!row && !t.grow) {
      plan.lost++;
      continue;
    }
    const line = clip[single ? 0 : r] ?? [];
    const width = single ? t.right - t.left + 1 : line.length;
    const fresh = new Array<unknown>(t.types.length).fill(undefined);
    for (let c = 0; c < width; c++) {
      const col = t.order[t.left + c];
      if (col === undefined || !t.editable(row, col)) {
        plan.skipped++;
        continue;
      }
      const value = pasted(line[single ? 0 : c] ?? '', t.types[col] ?? '');
      if (row) plan.cells.push({ id: row.id, col, value });
      else fresh[col] = value;
    }
    if (!row) plan.added.push(fresh);
  }
  return plan;
}

// pasteText tells what a paste could not do; '' when it did all.
export function pasteText({ skipped, lost }: PastePlan): string {
  return [
    skipped > 0 ? `не вставлено ячеек, которые нельзя менять: ${String(skipped)}` : '',
    lost > 0
      ? `не вставлено строк: ${String(lost)}, сначала загрузите остальные строки таблицы`
      : '',
  ]
    .filter(Boolean)
    .join('; ');
}
