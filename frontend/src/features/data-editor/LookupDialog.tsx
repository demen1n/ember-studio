import type { ColDef, GridApi } from 'ag-grid-community';
import { AgGridReact } from 'ag-grid-react';
import { useEffect, useMemo, useRef, useState } from 'react';

import { gridLocale, useGridTheme } from '../../app/grid';
import { useDateFormat } from '../../app/settings';
import { errorText } from '../../shared/errors';
import { Cancel, CloseDoc, LookupRows } from '../../wailsjs/go/api/App';
import { api } from '../../wailsjs/go/models';
import type { Row } from '../results/blob';
import { CellView } from '../results/CellView';
import { dateColumn } from '../results/dates';
import { isNumericType } from '../results/numbers';
import { lookupDoc, lookupKey, picked } from './lookup';
import { fitOnFirstData } from '../results/fitColumns';

export interface LookupTarget {
  rowId: string;
  cells: unknown[]; // of the row, as edited
  lookups: api.Lookup[]; // foreign keys of the cell, at least one
  readOnly: (l: api.Lookup) => boolean;
}

interface LookupDialogProps {
  connId: string;
  docId: string;
  target: LookupTarget;
  onPick: (cells: [number, unknown][]) => void;
  onClose: () => void;
}

const searchDelay = 300;

// LookupDialog shows the rows of the table a cell refers to, with the
// current one on top, and puts the key of the chosen row into the cell.
export function LookupDialog({ connId, docId, target, onPick, onClose }: LookupDialogProps) {
  const listDoc = lookupDoc(docId);
  const gridTheme = useGridTheme();
  const dateFormat = useDateFormat();
  const grid = useRef<GridApi<Row>>(undefined);
  const [lookup, setLookup] = useState(target.lookups[0]);
  const [text, setText] = useState('');
  const [search, setSearch] = useState('');
  const [res, setRes] = useState<api.LookupResult>();
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);
  const [selected, setSelected] = useState<Row>();
  const readOnly = !lookup || target.readOnly(lookup);

  useEffect(() => {
    const t = setTimeout(() => {
      setSearch(text.trim());
    }, searchDelay);
    return () => {
      clearTimeout(t);
    };
  }, [text]);

  // A new search or closing stops the one that runs.
  useEffect(() => {
    if (!lookup) return;
    let stale = false;
    const key = lookupKey(lookup, target.cells).map((k) => api.ColumnValue.createFrom(k));
    LookupRows(connId, listDoc, lookup.table, key, search)
      .then(
        (r) => {
          if (stale) return;
          setError(r.error?.message ?? '');
          setSelected(undefined);
          if (!r.error) setRes(r);
        },
        (e: unknown) => {
          if (!stale) setError(errorText(e));
        },
      )
      .finally(() => {
        if (!stale) setLoading(false);
      });
    return () => {
      stale = true;
      setLoading(true);
      void Cancel(connId, listDoc);
    };
  }, [connId, listDoc, lookup, search, target.cells]);

  useEffect(
    () => () => {
      void CloseDoc(connId, listDoc, false);
    },
    [connId, listDoc],
  );

  const columnDefs = useMemo<ColDef<Row>[]>(
    () =>
      (res?.columns ?? []).map((c, i) => ({
        headerName: c.name,
        headerTooltip: c.type,
        colId: String(i),
        valueGetter: (p) => p.data?.[i],
        cellRenderer: CellView,
        cellRendererParams: { col: i, numeric: isNumericType(c.type) },
        type: isNumericType(c.type) ? 'rightAligned' : undefined,
        ...dateColumn<Row>(c.type, dateFormat),
      })),
    [res?.columns, dateFormat],
  );

  const pick = (row: Row | undefined) => {
    if (!row || !res || !lookup || readOnly || loading) return;
    onPick(
      picked(
        lookup,
        res.columns.map((c) => c.name),
        row,
      ),
    );
  };

  return (
    <div
      className="modal-backdrop"
      onKeyDown={(e) => {
        if (e.key !== 'Escape') return;
        e.stopPropagation();
        onClose();
      }}
    >
      <div className="modal modal-wide lookup">
        <h2>{lookup?.table}</h2>
        <div className="lookup-line">
          {target.lookups.length > 1 && (
            <select
              value={target.lookups.findIndex((l) => l === lookup)}
              onChange={(e) => {
                setRes(undefined);
                setLookup(target.lookups[Number(e.target.value)]);
              }}
            >
              {target.lookups.map((l, i) => (
                <option key={i} value={i}>
                  {l.table} ({l.columns.map((c) => c.ref).join(', ')})
                </option>
              ))}
            </select>
          )}
          <input
            className="grow"
            type="search"
            autoFocus
            placeholder="Поиск: часть текста или начало ключа"
            value={text}
            onChange={(e) => {
              setText(e.target.value);
            }}
            onKeyDown={(e) => {
              if (e.key !== 'ArrowDown') return;
              e.preventDefault();
              grid.current?.setFocusedCell(0, '0');
            }}
          />
        </div>
        {error && <div className="tree-error">{error}</div>}
        <div className="lookup-rows">
          <AgGridReact<Row>
            localeText={gridLocale}
            theme={gridTheme}
            columnDefs={columnDefs}
            rowData={res?.rows ?? []}
            pinnedTopRowData={res?.current ? [res.current] : []}
            rowClassRules={{ 'lookup-current': (p) => p.node.rowPinned === 'top' }}
            defaultColDef={{ resizable: true, sortable: false, minWidth: 60 }}
            rowSelection={{ mode: 'singleRow', checkboxes: false, enableClickSelection: true }}
            loading={loading && !res}
            overlayNoRowsTemplate="ничего не найдено"
            onFirstDataRendered={fitOnFirstData}
            onGridReady={(e) => {
              grid.current = e.api;
            }}
            onCellFocused={(e) => {
              if (e.rowIndex === null || e.rowPinned) return;
              e.api.getDisplayedRowAtIndex(e.rowIndex)?.setSelected(true);
            }}
            onSelectionChanged={(e) => {
              setSelected(e.api.getSelectedRows()[0]);
            }}
            onRowDoubleClicked={(e) => {
              pick(e.data);
            }}
            onCellKeyDown={(e) => {
              if (e.event instanceof KeyboardEvent && e.event.key === 'Enter') pick(e.data);
            }}
          />
        </div>
        <div className="actions">
          <span className="muted">
            {loading && 'чтение…'}
            {!loading && res && `Строк: ${String(res.rows.length)}`}
            {!loading && res?.more && ' · показаны первые, уточните поиск'}
            {readOnly && ' · только просмотр'}
          </span>
          <span className="grow" />
          {!readOnly && (
            <button
              type="button"
              className="primary"
              disabled={!selected || loading}
              onClick={() => {
                pick(selected);
              }}
            >
              Выбрать
            </button>
          )}
          <button type="button" onClick={onClose}>
            {readOnly ? 'Закрыть' : 'Отмена'}
          </button>
        </div>
      </div>
    </div>
  );
}
