import type { CellKeyDownEvent } from 'ag-grid-community';

import { ClipboardSetText } from '../../wailsjs/runtime/runtime';
import { isBlobRef } from './blob';

// copyCell puts the raw value of the focused cell on the clipboard on Ctrl+C
// (AG Grid Community has no clipboard): no thousands separators, dates as
// the grid shows them, NULL as an empty string. BLOB references are not
// copied. Ctrl+Alt+C is another key: it saves or commits.
export function copyCell(e: CellKeyDownEvent) {
  const k = e.event;
  if (!(k instanceof KeyboardEvent) || !(k.ctrlKey || k.metaKey)) return;
  if (k.altKey || k.code !== 'KeyC') return;
  if (e.api.getEditingCells().length > 0) return;
  const v: unknown =
    e.colDef.valueFormatter && e.value !== null && e.value !== undefined
      ? e.api.getCellValue({ rowNode: e.node, colKey: e.column, useFormatter: true })
      : e.value;
  if (isBlobRef(v)) return;
  const text =
    typeof v === 'string' || typeof v === 'number' || typeof v === 'boolean' ? String(v) : '';
  void ClipboardSetText(text);
}
