// Row edits of a result that maps onto one table (api.DataSource).
import type { api } from '../../wailsjs/go/models';
import { isBlobRef } from '../results/blob';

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
}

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
      return c.field && c.editable && cellChanged(r, i) && !isBlobRef(v)
        ? [{ column: c.field, value: param(v) }]
        : [];
    });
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
    const values = changed(r);
    if (values.length === 0) return;
    const watched = (k: number) => cellChanged(r, k) && !isBlobRef(r.cur[k]);
    add({ op: 'update', key: keyOf(r.orig), values, was: was(r.orig, watched) }, i);
  });
  rows.forEach((r, i) => {
    if (!r.deleted && !r.orig) add({ op: 'insert', key: [], values: changed(r), was: [] }, i);
  });
  return out;
}

// SortKey is an order by a column of the result.
export interface SortKey {
  column: string;
  desc: boolean;
}
