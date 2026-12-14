import type { CellKeyDownEvent } from 'ag-grid-community';

import { ClipboardSetText } from '../../wailsjs/runtime/runtime';
import { isBlobRef } from './blob';

// copyCell puts the raw value of the focused cell on the clipboard on Ctrl+C
// (AG Grid Community has no clipboard): no thousands separators, NULL as an
// empty string. BLOB references are not copied.
export function copyCell(e: CellKeyDownEvent) {
  const k = e.event;
  if (!(k instanceof KeyboardEvent) || !(k.ctrlKey || k.metaKey) || k.code !== 'KeyC') return;
  if (e.api.getEditingCells().length > 0) return;
  const v: unknown = e.value;
  if (isBlobRef(v)) return;
  const text =
    typeof v === 'string' || typeof v === 'number' || typeof v === 'boolean' ? String(v) : '';
  void ClipboardSetText(text);
}
