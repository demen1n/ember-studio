import type { ColDef, GridApi, RowClassRules } from 'ag-grid-community';
import { AgGridReact } from 'ag-grid-react';
import { type ReactNode, useEffect, useMemo, useRef, useState } from 'react';

import { gridLocale, useGridTheme } from '../../app/grid';
import { useDateFormat } from '../../app/settings';
import type { query } from '../../wailsjs/go/models';

import { isBlobRef } from '../results/blob';
import { CellDialog, type CellTarget } from '../results/CellDialog';
import { sortKeys } from '../results/sortKeys';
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
import { cellChanged, type DataRow, hasLines, rowIndex, type SortKey, typed } from './model';
import { DataToolbar } from './DataToolbar';
import { SaveProdDialog } from './SaveProdDialog';
import type { DataExport } from './useDataExport';
import { useRowActions } from './useRowActions';
import type { useDataEditor } from './useDataEditor';
import { useTableTxKeys } from './useTableTxKeys';
import { fitOnFirstData } from '../results/fitColumns';

// Constants: a new object on a render makes the grid build its columns again.
const defaultColDef = { resizable: true, minWidth: 60 };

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
  exporter?: DataExport;
  txOpen?: boolean; // the data tab of a table shows and ends its transaction
}

const nearEnd = 40; // rows left below when the next ones are read

// DataGrid shows a result and edits it: cells, new rows, deleted rows,
// NULL and long text. Changes are marked until they are saved.
export function DataGrid(props: DataGridProps) {
  const { connId, docId, columns, ed, prod, onSort, onReload, txOpen, totals, count, exporter } =
    props;
  const gridTheme = useGridTheme();
  const gridApi = useRef<GridApi<DataRow>>(undefined);
  const root = useRef<HTMLDivElement>(null);
  const [cell, setCell] = useState<CellTarget & { rowId: string }>();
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
    setCell({
      rowId: r.id,
      row: rowIndex(r),
      col: i,
      title: `${columns[i]?.name ?? ''}, ${r.orig ? `строка ${String(rowIndex(r) + 1)}` : 'новая строка'}`,
      value: r.cur[i],
    });
  };

  const editOf = (at: { rowId: string; col: number }) => {
    const r = ed.rows.find((x) => x.id === at.rowId);
    if (readOnly || !r || r.deleted) return undefined;
    if (src.columns[at.col]?.binary) return 'file';
    return src.columns[at.col]?.editable ? 'text' : undefined;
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
    if (f && (editable(f[0], f[1]) || editOf({ rowId: f[0].id, col: f[1] })))
      ed.setCell(f[0].id, f[1], null);
  };
  const openFocused = () => {
    const f = focused();
    if (f) openText(f[0], f[1]);
  };
  const deleteRows = () => {
    ed.toggleDelete(selectedIds());
  };

  const showRow = (id: string) => {
    requestAnimationFrame(() => {
      const node = gridApi.current?.getRowNode(id);
      if (node?.rowIndex != null) gridApi.current?.ensureIndexVisible(node.rowIndex);
    });
  };
  const actions = useRowActions({ connId, docId, columns, ed, readOnly, onAdded: showRow });

  // The next rows are read as the last ones come into view. New rows stand
  // at the end: until they are saved, only the button reads on.
  const onScroll = () => {
    const last = gridApi.current?.getLastDisplayedRowIndex() ?? 0;
    if (last < ed.rows.length - nearEnd || ed.rows.at(-1)?.orig === null) return;
    if (ed.more && !ed.busy && txOpen !== false) ed.fetchMore();
  };

  const shown = useMemo(() => ed.rows.map((r) => r.cur), [ed.rows]);
  const copying = useGridCopy({
    gridRef: gridApi,
    columns,
    shown,
    complete: !ed.more,
    all: ed.readAll,
    onPaste: readOnly ? undefined : actions.paste,
    more: [
      { label: 'Открыть…', onClick: openFocused },
      ...(readOnly
        ? []
        : [
            { label: 'Записать NULL', onClick: setNull },
            {
              label: 'Дублировать строку',
              onClick: () => {
                actions.duplicate(selectedIds());
              },
            },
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
      <DataToolbar
        ed={ed}
        readOnly={readOnly}
        txOpen={txOpen}
        onAdd={() => {
          const id = ed.change([], [new Array<unknown>(columns.length).fill(undefined)]);
          if (id !== undefined) showRow(id);
        }}
        onDelete={deleteRows}
        onNull={setNull}
        onOpen={openFocused}
        onSave={() => {
          if (prod) setConfirm(true);
          else save();
        }}
        onReload={onReload}
      />
      <div className="query-grid-body" {...copying.handlers}>
        <AgGridReact<DataRow>
          localeText={gridLocale}
          theme={gridTheme}
          columnDefs={columnDefs}
          rowData={ed.rows}
          getRowId={(p) => p.data.id}
          defaultColDef={defaultColDef}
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
          onViewportChanged={onScroll}
          onFirstDataRendered={fitOnFirstData}
          onGridReady={(e) => {
            gridApi.current = e.api;
          }}
          onSortChanged={(e) => {
            if (!onSort) return;
            onSort(
              sortKeys(e.api).map((k) => ({
                column: columns[Number(k.colId)]?.name ?? '',
                desc: k.desc,
              })),
            );
          }}
        />
      </div>
      <DataFooter
        ed={ed}
        txOpen={txOpen}
        totals={totals}
        count={count}
        copied={copying.status}
        exporter={exporter}
      />
      {cell && (
        <CellDialog
          connId={connId}
          docId={docId}
          target={cell}
          edit={editOf(cell)}
          onApply={(v) => {
            ed.setCell(cell.rowId, cell.col, v);
            setCell(undefined);
          }}
          onClose={() => {
            setCell(undefined);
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
