import type { ColDef, GridApi, IDatasource } from 'ag-grid-community';
import { AgGridReact } from 'ag-grid-react';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

import { useGridTheme } from '../../app/grid';
import type { query } from '../../wailsjs/go/models';
import type { BlobRef, Row } from './blob';
import { CellView } from './CellView';
import { copyCell } from './copy';
import { type Condition, newCondition } from './filter';
import { FilterPanel } from './FilterPanel';
import { GridFontControl } from './GridFontControl';
import { isNumericType, rowsText } from './numbers';
import { ReadState } from './ReadState';
import { TotalCell, type TotalCellParams } from './TotalCell';
import { type TotalFn, totalFns } from './totals';
import { useFilter } from './useFilter';
import { useTotals } from './useTotals';
import { useResultBuffer, type Page } from './useResultBuffer';

interface QueryGridProps {
  columns: query.Column[];
  first: Page;
  fetch: (n: number) => Promise<Page>;
  onBlob: (row: number, col: number, ref: BlobRef) => void;
  onError: (message: string) => void;
}

const blockSize = 200;

// fnOf is the total shown for a column: the chosen one or the default.
const fnOf = (chosen: Partial<Record<number, TotalFn>>, i: number, type: string): TotalFn =>
  chosen[i] ?? totalFns(type)[0] ?? 'count';

// QueryGrid shows a result with virtual scrolling; rows are read from the
// cursor only as the user scrolls.
export function QueryGrid({ columns, first, fetch, onBlob, onError }: QueryGridProps) {
  const gridTheme = useGridTheme();
  const { buf, ensure, readAll, stop, rows, done, reading, paused, failed } = useResultBuffer(
    first,
    fetch,
  );
  const gridApi = useRef<GridApi<Row>>(undefined);
  const [withTotals, setWithTotals] = useState(false);
  const [fns, setFns] = useState<Partial<Record<number, TotalFn>>>({});
  const [withFilter, setWithFilter] = useState(false);
  const [conds, setConds] = useState<Condition[]>([]);
  const busy = reading || paused;
  const { used, filtered } = useFilter(columns, rows, withFilter, conds, busy);
  const totals = useTotals(columns, rows, withTotals, busy, filtered?.rows);

  // The first condition reads the rest of the result: a filter of a part
  // would look like one of all.
  const filtering = used.length > 0;
  useEffect(() => {
    if (filtering) void readAll();
  }, [filtering, readAll]);

  const index = filtered?.index;
  const rowOf = useCallback((shown: number) => index?.[shown] ?? shown, [index]);

  const columnDefs = useMemo<ColDef<Row>[]>(
    () => [
      {
        headerName: '#',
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
        cellRenderer: CellView,
        cellRendererParams: {
          col: i,
          numeric: isNumericType(c.type),
          onBlob: (row: number, col: number, ref: BlobRef) => {
            onBlob(rowOf(row), col, ref);
          },
        },
        cellRendererSelector: (p) =>
          p.node.rowPinned
            ? {
                component: TotalCell,
                params: {
                  fns: totalFns(c.type),
                  fn: fnOf(fns, i, c.type),
                  numeric: isNumericType(c.type),
                  onFn: (fn) => {
                    setFns((m) => ({ ...m, [i]: fn }));
                  },
                } satisfies TotalCellParams,
              }
            : undefined,
        // The list of totals takes its own keys.
        suppressKeyboardEvent: (p) =>
          !!p.node.rowPinned && p.event.target instanceof HTMLSelectElement,
        type: isNumericType(c.type) ? 'rightAligned' : undefined,
      })),
    ],
    [columns, fns, onBlob, rowOf],
  );

  const datasource = useMemo<IDatasource>(
    () => ({
      getRows: (p) => {
        if (filtered) {
          p.successCallback(filtered.rows.slice(p.startRow, p.endRow), filtered.rows.length);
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
    [buf, ensure, filtered, onError],
  );

  // The grid learns the number of rows once they are read.
  const wasReading = useRef(false);
  useEffect(() => {
    if (wasReading.current && !reading && !filtering) {
      gridApi.current?.setRowCount(buf.current.rows.length, buf.current.done);
      gridApi.current?.refreshInfiniteCache();
    }
    wasReading.current = reading;
  }, [buf, filtering, reading]);

  // Totals of a part of the rows would pass for totals of all.
  const toggleTotals = () => {
    if (!withTotals) void readAll();
    setWithTotals(!withTotals);
  };
  const totalsRow = useMemo<Row[]>(
    () => (totals ? [columns.map((c, i) => totals[i]?.[fnOf(fns, i, c.type)])] : []),
    [columns, fns, totals],
  );

  return (
    <div className="query-grid">
      <div className="query-grid-main">
        <div className="query-grid-body">
          <AgGridReact<Row>
            theme={gridTheme}
            columnDefs={columnDefs}
            defaultColDef={{ resizable: true, sortable: false, minWidth: 60 }}
            rowModelType="infinite"
            datasource={datasource}
            pinnedBottomRowData={totalsRow}
            cacheBlockSize={blockSize}
            infiniteInitialRowCount={first.rows.length}
            onCellKeyDown={copyCell}
            onGridReady={(e) => {
              gridApi.current = e.api;
            }}
          />
        </div>
        {withFilter && (
          <FilterPanel columns={columns} conds={conds} used={used} onChange={setConds} />
        )}
      </div>
      <div className="query-grid-footer">
        <ReadState
          count={rows.length}
          done={done}
          reading={reading}
          paused={paused}
          failed={failed}
          partial={filtering ? 'Отбор неполный' : withTotals ? 'Итоги неполные' : ''}
          onReadAll={() => void readAll()}
          onStop={stop}
        />
        {filtered && (
          <span className="filter-count">Отобрано: {rowsText(filtered.rows.length)}</span>
        )}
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
        <GridFontControl />
      </div>
    </div>
  );
}
