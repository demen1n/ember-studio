// Edits refused because somebody changed the rows after they were read.
import type { api } from '../../wailsjs/go/models';
import type { DataRow } from './model';

export interface ConflictCell {
  col: number;
  name: string;
  was: unknown; // as read
  now: unknown; // in the database
  mine: unknown;
}

export interface Conflict {
  rowId: string;
  title: string; // the key of the row
  deleted: boolean; // the edit deletes the row
  cells: ConflictCell[];
}

// conflictsOf puts the conflicts of a save next to the rows; index[k] is the
// row of edit k.
export function conflictsOf(
  found: { edit: number; now: { column: string; value?: unknown }[] }[],
  index: number[],
  rows: DataRow[],
  src: api.DataSource,
): Conflict[] {
  return found.flatMap(({ edit, now }) => {
    const row = rows[index[edit] ?? -1];
    if (!row?.orig) return [];
    const orig = row.orig;
    return [
      {
        rowId: row.id,
        title: src.columns
          .flatMap((c, i) => (c.key ? [`${c.field} = ${String(orig[i])}`] : []))
          .join(', '),
        deleted: row.deleted,
        cells: now.map((n) => {
          const col = src.columns.findIndex((c) => c.field === n.column);
          return {
            col,
            name: n.column,
            was: orig[col],
            now: n.value ?? null,
            mine: row.cur[col],
          };
        }),
      },
    ];
  });
}

// resolve takes the values of the database as read. The edits of the user
// stay with mine, else the cells in conflict, or the row to delete, go back
// to what the database has. Nothing is saved yet.
export function resolve(row: DataRow, c: Conflict, mine: boolean): DataRow {
  if (!row.orig) return row;
  const orig = [...row.orig];
  const cur = [...row.cur];
  for (const { col, now } of c.cells) {
    orig[col] = now;
    if (!mine || c.deleted) cur[col] = now;
  }
  return { ...row, orig, cur, deleted: mine && row.deleted };
}
