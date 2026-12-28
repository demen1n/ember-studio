// Row edits of a result that maps onto one table (api.DataSource).
import type { api } from '../../wailsjs/go/models';
import { isBlobRef, isFileRef } from '../results/blob';
import { hasDate } from '../results/dates';
import { isNumericType } from '../results/numbers';

// DataRow is a row as read (orig, null for a new row) and as edited.
// An undefined cell of a new row is left to the column default.
export interface DataRow {
  id: string;
  orig: unknown[] | null;
  cur: unknown[];
  deleted: boolean;
}

export interface ColumnValue {
  column: string;
  value: string | null;
}

export interface RowEdit {
  op: 'update' | 'insert' | 'delete';
  key: ColumnValue[];
  values: ColumnValue[];
  // was: cells as read; the edit is refused when they are different by now.
  was: { column: string; value: unknown }[];
  files?: { column: string; token: string }[]; // for binary BLOBs
}

// appendRows adds rows read from the server. Their IDs number them as the
// server does, so new rows among them do not count.
export function appendRows(list: DataRow[], read: unknown[][]): DataRow[] {
  const from = list.filter((r) => r.orig !== null).length;
  return [
    ...list,
    ...read.map((r, i) => ({
      id: `r${String(from + i)}`,
      orig: r,
      cur: [...r],
      deleted: false,
    })),
  ];
}

// hasLines tells a text that a one-line input would spoil.
export const hasLines = (v: unknown) => typeof v === 'string' && /[\r\n]/.test(v);

// typed is what the grid took for a cell: nothing (the Delete key) is NULL,
// and so is an empty number or date. A number may have a comma.
export function typed(v: unknown, type: string): unknown {
  if (v === null || v === undefined) return null;
  if (typeof v !== 'string') return v;
  const number = isNumericType(type);
  if (v.trim() === '' && (number || hasDate(type) || type.startsWith('TIME'))) return null;
  if (!number) return v;
  const n = v.replace(/\s/g, '').replace(',', '.');
  return /^[-+]?\d*\.?\d*$/.test(n) ? n : v;
}

// withLinesOf gives an edited text the ends of lines the text had before:
// a textarea makes them all LF.
export const withLinesOf = (before: string, text: string) =>
  before.includes('\r\n') ? text.replace(/\r?\n/g, '\r\n') : text;

export const cellChanged = (r: DataRow, i: number) =>
  r.orig === null ? r.cur[i] !== undefined : r.orig[i] !== r.cur[i];

export const rowChanged = (r: DataRow) =>
  r.deleted || r.orig === null || r.cur.some((_, i) => cellChanged(r, i));

// param is a cell value as Go takes it: text, or null for NULL.
export function param(v: unknown): string | null {
  if (v === null || v === undefined) return null;
  if (typeof v === 'string') return v;
  if (typeof v === 'number' || typeof v === 'boolean' || typeof v === 'bigint') return String(v);
  return JSON.stringify(v);
}

// buildEdits turns the edited rows into the edits SaveRows takes, in the
// order deletes, updates, inserts; rows[k] of the edit list is index[k].
export function buildEdits(
  rows: DataRow[],
  src: api.DataSource,
): { edits: RowEdit[]; index: number[] } {
  const keyOf = (orig: unknown[]) =>
    src.columns.flatMap((c, i) => (c.key ? [{ column: c.field, value: param(orig[i]) }] : []));
  const changed = (r: DataRow) =>
    src.columns.flatMap((c, i) => {
      const v = r.cur[i];
      return c.field && (c.editable || c.binary) && cellChanged(r, i) && !isBlobRef(v)
        ? [{ column: c.field, value: v }]
        : [];
    });
  const parts = (r: DataRow): Pick<RowEdit, 'values' | 'files'> => {
    const all = changed(r);
    const files = all.flatMap(({ column, value }) =>
      isFileRef(value) ? [{ column, token: value.file }] : [],
    );
    const values = all.flatMap(({ column, value }) =>
      isFileRef(value) ? [] : [{ column, value: param(value) }],
    );
    return files.length > 0 ? { values, files } : { values };
  };
  // An update watches the columns it changes, a delete the whole row.
  const was = (orig: unknown[], watched: (i: number) => boolean) =>
    src.columns.flatMap((c, i) =>
      c.field && c.editable && watched(i) ? [{ column: c.field, value: orig[i] }] : [],
    );
  const out: { edits: RowEdit[]; index: number[] } = { edits: [], index: [] };
  const add = (e: RowEdit, i: number) => {
    out.edits.push(e);
    out.index.push(i);
  };
  rows.forEach((r, i) => {
    if (r.deleted && r.orig) {
      add({ op: 'delete', key: keyOf(r.orig), values: [], was: was(r.orig, () => true) }, i);
    }
  });
  rows.forEach((r, i) => {
    if (r.deleted || !r.orig) return;
    if (changed(r).length === 0) return;
    const watched = (k: number) => cellChanged(r, k) && !isBlobRef(r.cur[k]);
    add({ op: 'update', key: keyOf(r.orig), ...parts(r), was: was(r.orig, watched) }, i);
  });
  rows.forEach((r, i) => {
    if (!r.deleted && !r.orig) add({ op: 'insert', key: [], ...parts(r), was: [] }, i);
  });
  return out;
}

// SortKey is an order by a column of the result.
export interface SortKey {
  column: string;
  desc: boolean;
}

// copyOf is a new row like r. A key of one column is left to the server, as
// are the columns it fills in itself; BLOBs are read by the caller.
export function copyOf(r: DataRow, src: api.DataSource): unknown[] {
  const single = src.key.length === 1;
  return r.cur.map((v, i) => {
    const c = src.columns[i];
    if (isFileRef(v)) return v;
    return c?.editable && !(single && c.key) ? v : undefined;
  });
}

// rowIndex is the place of a row in the result on the server, -1 for a new one.
export const rowIndex = (r: DataRow) => (r.orig ? Number(r.id.slice(1)) : -1);
