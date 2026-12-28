import type { query } from '../../wailsjs/go/models';
import { BlobText } from '../../wailsjs/go/api/App';
import { ClipboardGetText } from '../../wailsjs/runtime/runtime';
import { errorText } from '../../shared/errors';
import { isBlobRef } from '../results/blob';
import type { Box } from '../results/range';
import type { DataEditor } from './DataGrid';
import { copyOf, type DataRow, rowIndex } from './model';
import { parseClip, pasteText, planPaste } from './paste';

interface RowActionsOptions {
  connId: string;
  docId: string;
  columns: query.Column[];
  ed: DataEditor;
  readOnly: boolean;
  onAdded: (id: string) => void; // the last new row
}

// useRowActions pastes cells and copies rows of an editable result.
export function useRowActions(o: RowActionsOptions) {
  const { connId, docId, columns, ed, readOnly, onAdded } = o;
  const src = ed.src;

  const writable = (r: DataRow | undefined, col: number) =>
    !readOnly && !r?.deleted && !!src?.columns[col]?.editable;

  const change = (...args: Parameters<typeof ed.change>) => {
    const id = ed.change(...args);
    if (id !== undefined) onAdded(id);
  };
  const run = (action: () => Promise<void>) => {
    action().catch((e: unknown) => {
      ed.setStatus({ ok: false, text: errorText(e) });
    });
  };

  const paste = (box: Box, order: number[]) => {
    run(async () => {
      const clip = parseClip(await ClipboardGetText());
      if (clip.length === 0) return;
      const plan = planPaste(clip, {
        ...box,
        rows: ed.rows,
        types: columns.map((c) => c.type),
        order,
        grow: !ed.more,
        editable: writable,
      });
      change(plan.cells, plan.added);
      const text = pasteText(plan);
      ed.setStatus(text ? { ok: false, text } : undefined);
    });
  };

  // A copy has the whole texts of BLOBs. Binary ones are not copied.
  const copy = async (r: DataRow): Promise<{ cells: unknown[]; lost: number }> => {
    if (!src) return { cells: [], lost: 0 };
    const cells = copyOf(r, src);
    for (const [i, v] of cells.entries())
      if (isBlobRef(v)) cells[i] = await BlobText(connId, docId, rowIndex(r), i);
    return { cells, lost: r.cur.filter((v) => isBlobRef(v) && v.blob === 'binary').length };
  };
  const duplicate = (ids: string[]) => {
    run(async () => {
      const copies = [];
      for (const r of ed.rows) if (ids.includes(r.id)) copies.push(await copy(r));
      change(
        [],
        copies.map((c) => c.cells),
      );
      const lost = copies.reduce((n, c) => n + c.lost, 0);
      const text = `двоичные BLOB не скопированы: ${String(lost)}`;
      ed.setStatus(lost > 0 ? { ok: false, text } : undefined);
    });
  };

  return { writable, paste, duplicate };
}
