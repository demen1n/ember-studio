import type { ColDef, GridApi, RowClassRules } from 'ag-grid-community';
import { AgGridReact } from 'ag-grid-react';
import { type ReactNode, useEffect, useMemo, useRef, useState } from 'react';

import { gridLocale, useGridTheme } from '../../app/grid';
import { useDateFormat } from '../../app/settings';
import type { query } from '../../wailsjs/go/models';

import { isBlobRef } from '../results/blob';
import { CellView } from '../results/CellView';
import { dateColumn } from '../results/dates';
import { isNumericType } from '../results/numbers';
import { rowNumbers, useGridCopy } from '../results/useGridCopy';
import { type ChosenFns, totalColumn, totalsCells } from '../results/totalsRow';
import { DataFooter, type TotalsView } from './DataFooter';
import { ConflictDialog } from './ConflictDialog';
import { lookupsOf } from './lookup';
import { LookupCell } from './LookupCell';
import { LookupDialog, type LookupTarget } from './LookupDialog';
import { cellChanged, type DataRow, hasLines, type SortKey, typed } from './model';
import { ReadTx } from './ReadTx';
import { SaveProdDialog } from './SaveProdDialog';
import { TextDialog, type TextTarget } from './TextDialog';
import type { useDataEditor } from './useDataEditor';
import { useTableTxKeys } from './useTableTxKeys';
import { Icon } from '../../shared/Icon';
import { fitOnFirstData } from '../results/fitColumns';

export type DataEditor = ReturnType<typeof useDataEditor>;

interface DataGridProps {
  connId: string;
  docId: string;
  columns: query.Column[];
  ed: DataEditor;
  prod: boolean;
  onSort?: (keys: SortKey[]) => void; // server-side order; none without it
  onReload: () => void;
  totals?: TotalsView;
  count?: ReactNode; // beside the number of rows read
  txOpen?: boolean; // the data tab of a table shows and ends its transaction
}

const rowIndex = (r: DataRow) => (r.orig ? Number(r.id.slice(1)) : -1);

// DataGrid shows a result and edits it: cells, new rows, deleted rows,
// NULL and long text. Changes are marked until they are saved.
export function DataGrid(props: DataGridProps) {
  const { connId, docId, columns, ed, prod, onSort, onReload, txOpen, totals, count } = props;
  const gridTheme = useGridTheme();
  const gridApi = useRef<GridApi<DataRow>>(undefined);
  const root = useRef<HTMLDivElement>(null);
  const [text, setText] = useState<TextTarget>();
  const [lookup, setLookup] = useState<LookupTarget>();
  const [confirm, setConfirm] = useState(false);
  const [fns, setFns] = useState<ChosenFns>({});
  const dateFormat = useDateFormat();
  const counted = totals?.columns;
  const totalsRow = useMemo<DataRow[]>(() => {
    if (!counted) return [];
    const cells = totalsCells(columns, counted, fns);
    return [{ id: 'totals', orig: cells, cur: cells, deleted: false }];
  }, [columns, counted, fns]);
  const src = ed.src;
  const readOnly = !src || src.readOnly !== '';

  const editable = (r: DataRow | undefined, i: number) =>
    !readOnly && !!r && !r.deleted && !!src.columns[i]?.editable && !isBlobRef(r.cur[i]);

  const openText = (r: DataRow, i: number) => {
    setText({
      rowId: r.id,
      row: rowIndex(r),
      col: i,
      title: `${columns[i]?.name ?? ''}, ${r.orig ? `строка ${String(rowIndex(r) + 1)}` : 'новая строка'}`,
      value: r.cur[i],
    });
  };

  const openLookup = (r: DataRow, i: number) => {
    const list = lookupsOf(src, i);
    if (list.length === 0) return;
    setLookup({
      rowId: r.id,
      cells: r.cur,
      lookups: list,
      readOnly: (l) => !l.columns.every((c) => editable(r, c.index)),
    });
  };

  const setNull = () => {
    const f = focused();
    if (f && editable(f[0], f[1])) ed.setCell(f[0].id, f[1], null);
  };
  const openFocused = () => {
    const f = focused();
    if (f) openText(f[0], f[1]);
  };
  const deleteRows = () => {
    ed.toggleDelete(selectedIds());
  };

  const shown = useMemo(() => ed.rows.map((r) => r.cur), [ed.rows]);
  const copying = useGridCopy({
    gridRef: gridApi,
    columns,
    shown,
    complete: !ed.more,
    all: ed.readAll,
    more: [
      { label: 'Открыть как текст…', onClick: openFocused },
      ...(readOnly
        ? []
        : [
            { label: 'Записать NULL', onClick: setNull },
            { label: 'Удалить строки (повторно — вернуть)', danger: true, onClick: deleteRows },
          ]),
    ],
  });
  const { isChosen, clear } = copying;
  useEffect(clear, [clear, src]);

  const columnDefs = useMemo<ColDef<DataRow>[]>(
    () => [
      {
        headerName: '#',
        colId: rowNumbers,
        width: 56,
        pinned: 'left',
        type: 'rightAligned',
        sortable: false,
        editable: false,
        valueGetter: (p) => {
          if (p.node?.rowPinned) return 'Σ';
          return p.data?.orig ? rowIndex(p.data) + 1 : '+';
        },
        cellClass: 'cell-rownum',
      },
      ...columns.map((c, i): ColDef<DataRow> => ({
        headerName: c.name,
        headerTooltip: `${c.type}${src?.columns[i]?.key ? ', ключ' : ''}${src?.columns[i]?.editable === false ? ', не изменяется' : ''}${lookupsOf(
          src,
          i,
        )
          .map((l) => `, → ${l.table}`)
          .join('')}`,
        colId: String(i),
        valueGetter: (p) => p.data?.cur[i],
        valueSetter: (p) => {
          ed.setCell(p.data.id, i, typed(p.newValue, c.type));
          return false;
        },
        // A line of input would join the lines of a text.
        editable: (p) => !p.node.rowPinned && editable(p.data, i) && !hasLines(p.data?.cur[i]),
        cellRenderer: lookupsOf(src, i).length > 0 ? LookupCell : CellView,
        ...totalColumn<DataRow>(c, i, fns, (col, fn) => {
          setFns((m) => ({ ...m, [col]: fn }));
        }),
        type: isNumericType(c.type) ? 'rightAligned' : undefined,
        ...dateColumn<DataRow>(c.type, dateFormat),
        cellRendererParams: {
          col: i,
          numeric: isNumericType(c.type),
          onBlob: (row: number, col: number) => {
            const data = gridApi.current?.getDisplayedRowAtIndex(row)?.data;
            if (data) openText(data, col);
          },
          onLookup: (row: number, col: number) => {
            const data = gridApi.current?.getDisplayedRowAtIndex(row)?.data;
            if (data) openLookup(data, col);
          },
        },
        cellClassRules: {
          'cell-changed': (p) => !!p.data && cellChanged(p.data, i),
          'cell-chosen': isChosen,
        },
        sortable: !!onSort && !isBlobType(c.type),
        comparator: () => 0, // the server sorts
      })),
    ],
    // eslint-disable-next-line react-hooks/exhaustive-deps -- handlers read the latest state through refs of the grid
    [columns, src, readOnly, onSort, fns, dateFormat, isChosen],
  );

  const rowClassRules = useMemo<RowClassRules<DataRow>>(
    () => ({
      'row-deleted': (p) => !!p.data?.deleted,
      'row-new': (p) => p.data?.orig === null,
      'row-failed': (p) => p.data?.id === ed.failed,
    }),
    [ed.failed],
  );

  const focused = (): [DataRow, number] | undefined => {
    const f = gridApi.current?.getFocusedCell();
    if (!f || f.rowPinned) return undefined; // the totals row is no data
    const node = gridApi.current?.getDisplayedRowAtIndex(f.rowIndex);
    const col = Number(f.column.getColId());
    return node?.data && !Number.isNaN(col) ? [node.data, col] : undefined;
  };

  const selectedIds = () => {
    const chosen = copying.chosenRows();
    if (chosen) return ed.rows.slice(chosen[0], chosen[1] + 1).map((r) => r.id);
    const sel = gridApi.current?.getSelectedRows().map((r) => r.id) ?? [];
    const f = focused();
    return sel.length > 0 ? sel : f ? [f[0].id] : [];
  };

  const save = () => {
    setConfirm(false);
    ed.save(onReload);
  };

  // On PROD the save asks first, as from the button.
  useTableTxKeys(root, ed, txOpen, () => {
    if (readOnly) return;
    if (prod) setConfirm(true);
    else save();
  });

  return (
    <div ref={root} className="query-grid data-grid">
      <div className="toolbar data-toolbar">
        {readOnly ? (
          <span className="muted">{src?.readOnly ? `только чтение: ${src.readOnly}` : ''}</span>
        ) : (
          <>
            <button
              type="button"
              onClick={() => {
                const id = ed.addRow();
                requestAnimationFrame(() => {
                  const node = gridApi.current?.getRowNode(id);
                  if (node?.rowIndex != null) gridApi.current?.ensureIndexVisible(node.rowIndex);
                });
              }}
            >
              <Icon name="plus" />
              Строка
            </button>
            <button
              type="button"
              title="Пометить выбранные строки на удаление (повторно — снять)"
              onClick={deleteRows}
            >
              Удалить
            </button>
            <button type="button" title="Записать NULL в текущую ячейку" onClick={setNull}>
              NULL
            </button>
          </>
        )}
        <button
          type="button"
          title="Открыть текущую ячейку в текстовом редакторе"
          onClick={openFocused}
        >
          Текст…
        </button>
        {!readOnly && (
          <>
            <button
              type="button"
              className="primary"
              disabled={ed.pending === 0 || ed.busy}
              title={txOpen !== undefined ? 'Ctrl+Alt+C' : undefined}
              onClick={() => {
                if (prod) setConfirm(true);
                else save();
              }}
            >
              Сохранить{ed.pending > 0 ? ` (${String(ed.pending)})` : ''}
            </button>
            <button
              type="button"
              disabled={ed.pending === 0 || ed.busy}
              title={
                txOpen !== undefined
                  ? 'Ctrl+Alt+R: отменить правки и завершить транзакцию'
                  : undefined
              }
              onClick={ed.revert}
            >
              Отменить правки
            </button>
          </>
        )}
        <button
          type="button"
          disabled={ed.busy || ed.pending > 0}
          onClick={onReload}
          title="Перечитать"
          aria-label="Перечитать"
        >
          <Icon name="refresh" />
        </button>
        {txOpen !== undefined && <ReadTx open={txOpen} busy={ed.busy} onEnd={ed.endTx} />}
        {ed.status && (
          <span className={ed.status.ok ? 'status-ok' : 'status-error'} title={ed.status.text}>
            {ed.status.text}
          </span>
        )}
      </div>
      <div className="query-grid-body" {...copying.handlers}>
        <AgGridReact<DataRow>
          localeText={gridLocale}
          theme={gridTheme}
          columnDefs={columnDefs}
          rowData={ed.rows}
          getRowId={(p) => p.data.id}
          defaultColDef={{ resizable: true, minWidth: 60 }}
          rowClassRules={rowClassRules}
          pinnedBottomRowData={totalsRow}
          rowSelection={{
            mode: 'multiRow',
            checkboxes: false,
            headerCheckbox: false,
            enableClickSelection: true,
          }}
          singleClickEdit={false}
          stopEditingWhenCellsLoseFocus
          onCellKeyDown={(e) => {
            if (!('column' in e)) return; // a full-width row, there are none
            const col = Number(e.column.getColId());
            if (!(e.event instanceof KeyboardEvent)) return;
            if (!e.data || e.rowPinned || Number.isNaN(col)) return;
            if (/^(Enter|F2)$/.test(e.event.key) && hasLines(e.data.cur[col])) {
              e.event.preventDefault();
              openText(e.data, col);
              return;
            }
            if (e.event.key !== 'F4') return;
            e.event.preventDefault();
            e.api.stopEditing(true);
            openLookup(e.data, col);
          }}
          onCellDoubleClicked={(e) => {
            const col = Number(e.column.getColId());
            if (e.data && !e.rowPinned && hasLines(e.data.cur[col])) openText(e.data, col);
          }}
          onColumnMoved={clear}
          onFirstDataRendered={fitOnFirstData}
          onGridReady={(e) => {
            gridApi.current = e.api;
          }}
          onSortChanged={(e) => {
            if (!onSort) return;
            const keys = e.api
              .getColumnState()
              .filter((c) => c.sort)
              .sort((a, b) => (a.sortIndex ?? 0) - (b.sortIndex ?? 0))
              .map((c) => ({
                column: columns[Number(c.colId)]?.name ?? '',
                desc: c.sort === 'desc',
              }));
            onSort(keys);
          }}
        />
      </div>
      <DataFooter ed={ed} txOpen={txOpen} totals={totals} count={count} copied={copying.status} />
      {text && (
        <TextDialog
          connId={connId}
          docId={docId}
          target={text}
          readOnly={
            !editable(
              ed.rows.find((r) => r.id === text.rowId),
              text.col,
            ) && !isBlobRef(text.value)
              ? true
              : readOnly || !src.columns[text.col]?.editable
          }
          onApply={(v) => {
            ed.setCell(text.rowId, text.col, v);
            setText(undefined);
          }}
          onClose={() => {
            setText(undefined);
          }}
        />
      )}
      {lookup && (
        <LookupDialog
          connId={connId}
          docId={docId}
          target={lookup}
          onPick={(cells) => {
            for (const [col, v] of cells) ed.setCell(lookup.rowId, col, v);
            setLookup(undefined);
          }}
          onClose={() => {
            setLookup(undefined);
          }}
        />
      )}
      {copying.overlay}
      <ConflictDialog conflicts={ed.conflicts} onResolve={ed.settle} onClose={ed.closeConflicts} />
      {confirm && (
        <SaveProdDialog
          rows={ed.pending}
          onSave={save}
          onCancel={() => {
            setConfirm(false);
          }}
        />
      )}
    </div>
  );
}

function isBlobType(t: string) {
  return t === 'BLOB';
}
