import type { ColDef, GridApi, IDatasource } from 'ag-grid-community';
import { AgGridReact } from 'ag-grid-react';
import { type ReactNode, useMemo, useRef, useState } from 'react';

import { useGridTheme } from '../../app/grid';
import type { query } from '../../wailsjs/go/models';
import type { BlobRef, Row } from './blob';
import { CellView } from './CellView';
import { copyCell } from './copy';
import { GridFontControl } from './GridFontControl';
import { isNumericType } from './numbers';
import { useResultBuffer, type Page } from './useResultBuffer';

interface QueryGridProps {
  columns: query.Column[];
  first: Page;
  fetch: (n: number) => Promise<Page>;
  onBlob: (row: number, col: number, ref: BlobRef) => void;
  onError: (message: string) => void;
  status?: ReactNode; // of the statement, at the left of the footer
}

const blockSize = 200;

// QueryGrid shows a result with virtual scrolling; rows are read from the
// cursor only as the user scrolls.
export function QueryGrid({ columns, first, fetch, onBlob, onError, status }: QueryGridProps) {
  const gridTheme = useGridTheme();
  const { buf, ensure, loadAll, count, done } = useResultBuffer(first, fetch);
  const gridApi = useRef<GridApi<Row>>(undefined);
  const [confirmAll, setConfirmAll] = useState(false);
  const [loadingAll, setLoadingAll] = useState(false);

  const columnDefs = useMemo<ColDef<Row>[]>(
    () => [
      {
        headerName: '#',
        width: 56,
        pinned: 'left',
        type: 'rightAligned',
        valueGetter: (p) => (p.node?.rowIndex ?? 0) + 1,
        cellClass: 'cell-rownum',
      },
      ...columns.map((c, i): ColDef<Row> => ({
        headerName: c.name,
        headerTooltip: c.type,
        colId: String(i),
        valueGetter: (p) => p.data?.[i],
        cellRenderer: CellView,
        cellRendererParams: { col: i, onBlob, numeric: isNumericType(c.type) },
        type: isNumericType(c.type) ? 'rightAligned' : undefined,
      })),
    ],
    [columns, onBlob],
  );

  const datasource = useMemo<IDatasource>(
    () => ({
      getRows: (p) => {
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
    [buf, ensure, onError],
  );

  const doLoadAll = () => {
    setConfirmAll(false);
    setLoadingAll(true);
    loadAll()
      .then(
        () => {
          gridApi.current?.setRowCount(buf.current.rows.length, true);
          gridApi.current?.refreshInfiniteCache();
        },
        (e: unknown) => {
          onError(String(e));
        },
      )
      .finally(() => {
        setLoadingAll(false);
      });
  };

  return (
    <div className="query-grid">
      <div className="query-grid-body">
        <AgGridReact<Row>
          theme={gridTheme}
          columnDefs={columnDefs}
          defaultColDef={{ resizable: true, sortable: false, minWidth: 60 }}
          rowModelType="infinite"
          datasource={datasource}
          cacheBlockSize={blockSize}
          infiniteInitialRowCount={first.rows.length}
          onCellKeyDown={copyCell}
          onGridReady={(e) => {
            gridApi.current = e.api;
          }}
        />
      </div>
      <div className="query-grid-footer">
        {status}
        <span className="query-grid-count">
          Прочитано строк: {count}
          {done ? '' : ' · есть ещё'}
        </span>
        {!done && !confirmAll && (
          <button
            type="button"
            disabled={loadingAll}
            onClick={() => {
              setConfirmAll(true);
            }}
          >
            {loadingAll ? 'Загрузка…' : 'Загрузить все'}
          </button>
        )}
        {confirmAll && (
          <span className="confirm">
            Все строки будут прочитаны в память — это может быть долго.
            <button type="button" className="primary" onClick={doLoadAll}>
              Загрузить
            </button>
            <button
              type="button"
              onClick={() => {
                setConfirmAll(false);
              }}
            >
              Отмена
            </button>
          </span>
        )}
        <span className="grow" />
        <GridFontControl />
      </div>
    </div>
  );
}
