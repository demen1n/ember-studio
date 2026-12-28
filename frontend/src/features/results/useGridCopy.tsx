import type { CellClassParams, GridApi } from 'ag-grid-community';
import {
  type KeyboardEvent,
  type MouseEvent,
  type ReactNode,
  type RefObject,
  useCallback,
  useEffect,
  useRef,
  useState,
} from 'react';

import { getSettings } from '../../app/settings';
import { ContextMenu, type MenuItem } from '../../shared/ContextMenu';
import { errorText } from '../../shared/errors';
import { ClipboardSetText } from '../../wailsjs/runtime/runtime';
import type { query } from '../../wailsjs/go/models';
import { isBlobRef, type Row } from './blob';
import { type ClipColumn, toClip } from './clip';
import { hasDate, showDate } from './dates';
import { rowsText } from './numbers';
import { type Box, boxOf, type CellPos, type CellRange, inBox, step } from './range';
import { writeClipboard } from './writeClipboard';

// rowNumbers is the ID of the column with the numbers of rows. The others
// have their index in the result for an ID.
export const rowNumbers = '#';

interface GridCopyOptions<T> {
  gridRef: RefObject<GridApi<T> | undefined>;
  columns: query.Column[];
  shown: Row[]; // as on the screen, read so far
  complete: boolean; // shown is the whole result
  // all reads the rest first; undefined when it could not.
  all: () => Promise<Row[] | undefined>;
  more?: MenuItem[]; // of the menu of a cell
  // Ctrl+V over the chosen cells; order has the columns as on the screen.
  onPaste?: (box: Box, order: number[]) => void;
}

interface Menu {
  x: number;
  y: number;
  items: MenuItem[];
}

const noticeMs = 6000;
const moves = /^(Arrow|Page|Home|End|Tab)/;

const elementOf = (t: EventTarget) => (t instanceof Element ? t : undefined);
const isInput = (el: Element) => !!el.closest('input, select, textarea');

// useGridCopy chooses cells with the mouse and Shift+arrows and copies them:
// Ctrl+C, Ctrl+Shift+C with names of columns, Ctrl+A for all, and a menu.
// The handlers go on an element around the grid, before those of the grid.
export function useGridCopy<T>(o: GridCopyOptions<T>) {
  const { gridRef, columns, shown, complete, all, more, onPaste } = o;
  const range = useRef<CellRange>(undefined);
  const focusBefore = useRef<CellPos>(undefined); // of a press of the mouse
  const dragFrom = useRef<CellRange>(undefined);
  const [menu, setMenu] = useState<Menu>();
  const [notice, setNotice] = useState<{ ok: boolean; text: string }>();
  const closeMenu = useCallback(() => {
    setMenu(undefined);
  }, []);

  useEffect(() => {
    if (!notice?.ok) return;
    const t = setTimeout(() => {
      setNotice(undefined);
    }, noticeMs);
    return () => {
      clearTimeout(t);
    };
  }, [notice]);

  // Columns in the order on the screen: they can be dragged.
  const order = useCallback(
    () =>
      (gridRef.current?.getAllDisplayedColumns() ?? [])
        .map((c) => c.getColId())
        .filter((id) => id !== rowNumbers),
    [gridRef],
  );

  const choose = useCallback(
    (r: CellRange | undefined) => {
      if (!r && !range.current) return;
      range.current = r;
      gridRef.current?.refreshCells({ force: true, suppressFlash: true });
    },
    [gridRef],
  );
  const clear = useCallback(() => {
    choose(undefined);
  }, [choose]);

  const isChosen = useCallback(
    (p: CellClassParams<T>) => {
      if (!range.current || p.node.rowPinned) return false;
      const col = order().indexOf(p.column.getColId());
      return col >= 0 && inBox(boxOf(range.current), { row: p.rowIndex, col });
    },
    [order],
  );

  // cellAt finds the cell of an event; col is -1 for the number of a row.
  const cellAt = (el: Element | undefined): CellPos | undefined => {
    const id = el?.closest('.ag-cell')?.getAttribute('col-id');
    const row = Number(el?.closest('[row-index]')?.getAttribute('row-index') ?? NaN);
    if (!id || Number.isNaN(row)) return undefined; // the totals are at "b-0"
    return { row, col: order().indexOf(id) };
  };

  const focused = (): CellPos | undefined => {
    const f = gridRef.current?.getFocusedCell();
    if (!f || f.rowPinned) return undefined;
    const col = order().indexOf(f.column.getColId());
    return col < 0 ? undefined : { row: f.rowIndex, col };
  };

  const focus = ({ row, col }: CellPos) => {
    const id = order()[col];
    if (id !== undefined) gridRef.current?.setFocusedCell(row, id);
  };

  const chosenBox = (): Box | undefined => {
    if (range.current) return boxOf(range.current);
    const f = focused();
    return f && boxOf({ from: f, to: f });
  };

  const wholeRows = (from: number, to: number): CellRange => ({
    from: { row: from, col: 0 },
    to: { row: to, col: order().length - 1 },
  });

  const fail = (text: string) => {
    setNotice({ ok: false, text });
  };

  // copyCell copies the value as it is: a point in numbers, no quotes. It
  // goes into a query more often than into a spreadsheet.
  const copyCell = async (v: unknown, type: string) => {
    if (isBlobRef(v)) {
      fail('BLOB не скопирован: откройте его и скопируйте текст');
      return;
    }
    const s =
      typeof v === 'string' || typeof v === 'number' || typeof v === 'boolean' ? String(v) : '';
    await writeClipboard(hasDate(type) ? showDate(s, getSettings().dateFormat) : s);
    setNotice(undefined);
  };

  const copyBox = async (box: Box, header: boolean) => {
    const ids = order().slice(box.left, box.right + 1);
    const cols = ids.map((id): ClipColumn => {
      const index = Number(id);
      return { index, name: columns[index]?.name ?? '', type: columns[index]?.type ?? '' };
    });
    const toEnd = box.bottom === Infinity;
    const [first] = cols;
    if (!first) return;
    if (!header && cols.length === 1 && box.top === box.bottom) {
      await copyCell(shown[box.top]?.[first.index], first.type);
      return;
    }
    const rows = toEnd ? await all() : shown;
    if (!rows) {
      fail('Не скопировано: результат прочитан не до конца');
      return;
    }
    const part = rows.slice(box.top, box.bottom + 1);
    const { dateFormat: dates, decimalMark: decimal } = getSettings();
    const clip = toClip(cols, part, { header, dates, decimal });
    await writeClipboard(clip.text, clip.html);
    const blobs = clip.blobs > 0 ? ` · BLOB без содержимого: ${rowsText(clip.blobs)}` : '';
    setNotice({
      ok: true,
      text: `Скопировано строк: ${rowsText(part.length)}, столбцов: ${rowsText(cols.length)}${blobs}`,
    });
  };

  const copy = (box: Box | undefined, header: boolean) => {
    if (!box) return;
    copyBox(box, header).catch((e: unknown) => {
      fail(`Не скопировано: ${errorText(e)}`);
    });
  };
  const everything = (): Box => boxOf(wholeRows(0, Infinity));

  const pasteHere = () => {
    const box = chosenBox();
    if (box) onPaste?.(box, order().map(Number));
  };

  // The grid moves the focus on this event, before the mouse is down.
  const onPointerDownCapture = () => {
    focusBefore.current = focused();
  };

  const onMouseDownCapture = (e: MouseEvent) => {
    dragFrom.current = undefined;
    const el = elementOf(e.target);
    if (e.button !== 0 || !el || isInput(el)) return;
    const at = cellAt(el);
    if (!at) return;
    const row = at.col < 0;
    if (e.shiftKey) {
      const from = range.current?.from ?? focusBefore.current ?? at;
      choose(row ? wholeRows(from.row, at.row) : { from, to: at });
      return;
    }
    dragFrom.current = row ? wholeRows(at.row, at.row) : { from: at, to: at };
    choose(row ? dragFrom.current : undefined);
  };

  const onMouseOver = (e: MouseEvent) => {
    const start = dragFrom.current;
    if (!start) return;
    if ((e.buttons & 1) === 0) {
      dragFrom.current = undefined;
      return;
    }
    const at = cellAt(elementOf(e.target));
    if (!at) return;
    const { from, to } = start;
    if (from.col !== to.col || order().length === 1) {
      choose(wholeRows(from.row, at.row));
      return;
    }
    if (at.col < 0) return;
    const now = range.current?.to ?? from;
    if (now.row !== at.row || now.col !== at.col) choose({ from, to: at });
  };

  const onKeyDownCapture = (e: KeyboardEvent) => {
    const el = elementOf(e.target);
    if (!el?.closest('.ag-cell') || isInput(el)) return;
    const take = () => {
      e.preventDefault();
      e.stopPropagation();
    };
    const ctrl = (e.ctrlKey || e.metaKey) && !e.altKey;
    if (ctrl && (e.code === 'KeyC' || e.code === 'Insert')) {
      take();
      copy(chosenBox(), e.shiftKey);
      return;
    }
    const paste = ctrl ? e.code === 'KeyV' && !e.shiftKey : e.shiftKey && e.code === 'Insert';
    if (onPaste && paste) {
      take();
      pasteHere();
      return;
    }
    if (ctrl && e.code === 'KeyA') {
      take();
      choose(wholeRows(0, Infinity));
      return;
    }
    const at = range.current?.to ?? focused();
    if (e.shiftKey && !e.altKey && at) {
      const last = { ...at, row: Math.min(at.row, shown.length - 1) };
      const to = step(last, e.key, shown.length, order().length, ctrl);
      if (to) {
        take();
        choose({ from: range.current?.from ?? at, to });
        gridRef.current?.ensureIndexVisible(to.row);
        const id = order()[to.col];
        if (id !== undefined) gridRef.current?.ensureColumnVisible(id);
        return;
      }
    }
    if (e.key === 'Escape' || moves.test(e.key)) clear();
  };

  // The menu took the focus: give it back, for the keys that follow.
  const act = (f: () => void) => () => {
    const at = focused();
    if (at) focus(at);
    f();
  };

  const cellMenu = (): MenuItem[] => {
    const rows = (header: boolean) => () => {
      const box = chosenBox();
      if (box) copy({ ...box, left: 0, right: order().length - 1 }, header);
    };
    const items: MenuItem[] = [
      {
        label: 'Копировать',
        hint: 'Ctrl+C',
        onClick: () => {
          copy(chosenBox(), false);
        },
      },
      {
        label: 'Копировать с заголовками',
        hint: 'Ctrl+Shift+C',
        onClick: () => {
          copy(chosenBox(), true);
        },
      },
      { label: 'Копировать строки целиком', onClick: rows(false) },
      {
        label: 'Копировать всё',
        divider: true,
        onClick: () => {
          copy(everything(), false);
        },
      },
      {
        label: 'Копировать всё с заголовками',
        onClick: () => {
          copy(everything(), true);
        },
      },
    ];
    if (!complete) {
      items.push({
        label: `Копировать прочитанное с заголовками (${rowsText(shown.length)})`,
        onClick: () => {
          copy(boxOf(wholeRows(0, shown.length - 1)), true);
        },
      });
    }
    items.push({
      label: 'Выделить всё',
      hint: 'Ctrl+A',
      onClick: () => {
        choose(wholeRows(0, Infinity));
      },
    });
    if (onPaste) items.push({ label: 'Вставить', hint: 'Ctrl+V', onClick: pasteHere });
    (more ?? []).forEach((it, i) => items.push({ ...it, divider: i === 0 || it.divider }));
    return items.map((it) => ({ ...it, onClick: act(it.onClick) }));
  };

  const headerMenu = (column: number): MenuItem[] => {
    const col = order().indexOf(String(column));
    const box = { top: 0, bottom: Infinity, left: col, right: col };
    return [
      {
        label: 'Копировать имя столбца',
        onClick: () => {
          void ClipboardSetText(columns[column]?.name ?? '');
        },
      },
      {
        label: 'Копировать столбец',
        onClick: () => {
          copy(box, false);
        },
      },
      {
        label: 'Копировать столбец с заголовком',
        onClick: () => {
          copy(box, true);
        },
      },
    ];
  };

  const onContextMenu = (e: MouseEvent) => {
    const el = elementOf(e.target);
    if (!el || isInput(el)) return;
    e.preventDefault();
    const place = { x: e.clientX, y: e.clientY };
    const header = el.closest('.ag-header-cell')?.getAttribute('col-id');
    if (header && header !== rowNumbers) {
      setMenu({ ...place, items: headerMenu(Number(header)) });
      return;
    }
    const at = cellAt(el);
    if (!at) return;
    const cell = { ...at, col: Math.max(0, at.col) };
    if (!range.current || !inBox(boxOf(range.current), cell)) {
      choose(at.col < 0 ? wholeRows(at.row, at.row) : undefined);
      focus(cell);
      // What the menu does to rows is for this one.
      const node = gridRef.current?.getDisplayedRowAtIndex(at.row);
      if (gridRef.current?.getGridOption('rowSelection') && node && !node.isSelected())
        node.setSelected(true, true);
    }
    setMenu({ ...place, items: cellMenu() });
  };

  // chosenRows are the rows of a choice over several rows, as [first, last].
  const chosenRows = (): [number, number] | undefined => {
    const box = range.current && boxOf(range.current);
    return box && box.bottom > box.top ? [box.top, box.bottom] : undefined;
  };

  const overlay: ReactNode = menu && (
    <ContextMenu
      key={`${String(menu.x)}:${String(menu.y)}`}
      x={menu.x}
      y={menu.y}
      items={menu.items}
      onClose={closeMenu}
    />
  );
  const status: ReactNode = notice && (
    <span role="status" className={notice.ok ? 'status-ok' : 'status-error'}>
      {notice.text}
    </span>
  );

  return {
    handlers: {
      onPointerDownCapture,
      onMouseDownCapture,
      onMouseOver,
      onKeyDownCapture,
      onContextMenu,
    },
    isChosen,
    clear,
    chosenRows,
    overlay,
    status,
  };
}
