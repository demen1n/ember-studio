import type { ColDef, GridApi, IDatasource } from 'ag-grid-community';
import { AgGridReact } from 'ag-grid-react';
import { type ReactNode, useCallback, useEffect, useMemo, useRef, useState } from 'react';

import { gridLocale, useGridTheme } from '../../app/grid';
import { useDateFormat } from '../../app/settings';
import type { query } from '../../wailsjs/go/models';
import type { BlobRef, FileRef, Row } from './blob';
import { CellView } from './CellView';
import { CompareButtons } from './CompareButtons';
import { dateColumn } from './dates';
import { type Condition, newCondition } from './filter';
import { FilterPanel } from './FilterPanel';
import { GridFontControl } from './GridFontControl';
import { isNumericType, rowsText } from './numbers';
import { sortKeys } from './sortKeys';
import { canSort, type SortBy, sortRows } from './sort';
import { ReadState } from './ReadState';
import { type ChosenFns, totalColumn, totalsCells } from './totalsRow';
import { useFilter } from './useFilter';
import { useTotals } from './useTotals';
import { rowNumbers, useGridCopy } from './useGridCopy';
import { useResultBuffer, type Page } from './useResultBuffer';
import { fitOnFirstData } from './fitColumns';

// Constants: a new object on a render makes the grid build its columns again.
const defaultColDef = { resizable: true, sortable: false, minWidth: 60 };

interface QueryGridProps {
  columns: query.Column[];
  first: Page;
  fetch: (n: number) => Promise<Page>;
  onBlob: (row: number, col: number, ref: BlobRef | FileRef) => void;
  onError: (message: string) => void;
  source: string; // the connection and the query, for a comparison
  status?: ReactNode; // of the statement, at the left of the footer
}

const blockSize = 200;

// QueryGrid shows a result with virtual scrolling; rows are read from the
// cursor only as the user scrolls.
export function QueryGrid(props: QueryGridProps) {
  const { columns, first, fetch, onBlob, onError, source, status } = props;
  const gridTheme = useGridTheme();
  const { buf, ensure, readAll, allRows, stop, rows, done, reading, paused, failed } =
    useResultBuffer(first, fetch);
  const gridApi = useRef<GridApi<Row>>(undefined);
  const [withTotals, setWithTotals] = useState(false);
  const [fns, setFns] = useState<ChosenFns>({});
  const dateFormat = useDateFormat();
  const [withFilter, setWithFilter] = useState(false);
  const [conds, setConds] = useState<Condition[]>([]);
  const busy = reading || paused;
  const { used, filtered } = useFilter(columns, rows, withFilter, conds, busy);
  const totals = useTotals(columns, rows, withTotals, busy, filtered?.rows);

  const [by, setBy] = useState<SortBy[]>([]);
  const view = useMemo(() => {
    if (by.length === 0 || busy) return filtered;
    const types = columns.map((c) => c.type);
    const index = sortRows(rows, filtered?.index ?? rows.map((_, i) => i), by, types);
    return { index, rows: index.map((i) => rows[i] ?? []) };
  }, [busy, by, columns, filtered, rows]);

  // The first condition or order reads the rest of the result: that of a part
  // would look like one of all.
  const filtering = used.length > 0;
  const arranged = filtering || by.length > 0;
  useEffect(() => {
    if (arranged) void readAll();
  }, [arranged, readAll]);

  // A filter of a part of the rows is not the whole of it.
  const copying = useGridCopy({
    gridRef: gridApi,
    columns,
    shown: view?.rows ?? rows,
    complete: done,
    all: () => (arranged ? Promise.resolve(done ? view?.rows : undefined) : allRows()),
  });
  const { isChosen, clear } = copying;
  useEffect(clear, [clear, view]); // other rows are in their places

  const index = view?.index;
  const rowOf = useCallback((shown: number) => index?.[shown] ?? shown, [index]);

  const columnDefs = useMemo<ColDef<Row>[]>(
    () => [
      {
        headerName: '#',
        colId: rowNumbers,
        width: 56,
        pinned: 'left',
        type: 'rightAligned',
        valueGetter: (p) => (p.node?.rowPinned ? 'Σ' : rowOf(p.node?.rowIndex ?? 0) + 1),
        cellClass: 'cell-rownum',
      },
      ...columns.map((c, i): ColDef<Row> => ({
        headerName: c.name,
        headerTooltip: c.type,
        colId: String(i),
        valueGetter: (p) => p.data?.[i],
        cellClassRules: { 'cell-chosen': isChosen },
        cellRenderer: CellView,
        cellRendererParams: {
          col: i,
          numeric: isNumericType(c.type),
          onBlob: (row: number, col: number, ref: BlobRef | FileRef) => {
            onBlob(rowOf(row), col, ref);
          },
        },
        ...totalColumn<Row>(c, i, fns, (col, fn) => {
          setFns((m) => ({ ...m, [col]: fn }));
        }),
        type: isNumericType(c.type) ? 'rightAligned' : undefined,
        sortable: canSort(c.type),
        ...dateColumn<Row>(c.type, dateFormat),
      })),
    ],
    [columns, fns, onBlob, rowOf, dateFormat, isChosen],
  );

  const datasource = useMemo<IDatasource>(
    () => ({
      getRows: (p) => {
        if (view) {
          p.successCallback(view.rows.slice(p.startRow, p.endRow), view.rows.length);
          return;
        }
        ensure(p.endRow).then(
          () => {
            const b = buf.current;
            p.successCallback(b.rows.slice(p.startRow, p.endRow), b.done ? b.rows.length : -1);
          },
          (e: unknown) => {
            onError(String(e));
            p.failCallback();
          },
        );
      },
    }),
    [buf, ensure, view, onError],
  );

  // The grid learns the number of rows once they are read.
  const wasReading = useRef(false);
  useEffect(() => {
    if (wasReading.current && !reading && !arranged) {
      gridApi.current?.setRowCount(buf.current.rows.length, buf.current.done);
      gridApi.current?.refreshInfiniteCache();
    }
    wasReading.current = reading;
  }, [arranged, buf, reading]);

  // Totals of a part of the rows would pass for totals of all.
  const toggleTotals = () => {
    if (!withTotals) void readAll();
    setWithTotals(!withTotals);
  };
  const totalsRow = useMemo<Row[]>(
    () => (totals ? [totalsCells(columns, totals, fns)] : []),
    [columns, fns, totals],
  );

  return (
    <div className="query-grid">
      <div className="query-grid-main">
        <div className="query-grid-body" {...copying.handlers}>
          <AgGridReact<Row>
            localeText={gridLocale}
            theme={gridTheme}
            columnDefs={columnDefs}
            defaultColDef={defaultColDef}
            rowModelType="infinite"
            datasource={datasource}
            pinnedBottomRowData={totalsRow}
            cacheBlockSize={blockSize}
            infiniteInitialRowCount={first.rows.length}
            onColumnMoved={clear}
            onSortChanged={(e) => {
              setBy(sortKeys(e.api).map((k) => ({ col: Number(k.colId), desc: k.desc })));
            }}
            onFirstDataRendered={fitOnFirstData}
            onGridReady={(e) => {
              gridApi.current = e.api;
            }}
          />
        </div>
        {withFilter && (
          <FilterPanel columns={columns} conds={conds} used={used} onChange={setConds} />
        )}
      </div>
      <div className="flat query-grid-footer">
        {status}
        <ReadState
          count={rows.length}
          done={done}
          reading={reading}
          paused={paused}
          failed={failed}
          partial={
            filtering
              ? 'Отбор неполный'
              : arranged
                ? 'Порядок неполный'
                : withTotals
                  ? 'Итоги неполные'
                  : ''
          }
          onReadAll={() => void readAll()}
          onStop={stop}
        />
        {filtered && (
          <span className="filter-count">Отобрано: {rowsText(filtered.rows.length)}</span>
        )}
        {copying.status}
        <span className="grow" />
        <button
          type="button"
          className={withFilter ? 'active' : ''}
          title="Отбор строк по условиям. Результат дочитывается до конца"
          onClick={() => {
            if (!withFilter && conds.length === 0)
              setConds([
                newCondition(
                  columns.map((c) => c.type),
                  [],
                ),
              ]);
            setWithFilter(!withFilter);
          }}
        >
          Фильтр
        </button>
        <button
          type="button"
          className={withTotals ? 'active' : ''}
          title="Итоги по столбцам. Результат дочитывается до конца"
          onClick={toggleTotals}
        >
          Σ Итоги
        </button>
        <CompareButtons columns={columns} source={source} readAll={allRows} onError={onError} />
        <GridFontControl />
      </div>
      {copying.overlay}
    </div>
  );
}
