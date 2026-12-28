import { useCallback, useEffect, useMemo, useRef, useState } from 'react';

import { CloseDoc, Execute, TableData } from '../../wailsjs/go/api/App';
import { api, type query } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { type Condition, newCondition, ready } from '../results/filter';
import { filterConds } from '../results/filterConds';
import { FilterPanel } from '../results/FilterPanel';
import { DataGrid } from '../data-editor/DataGrid';
import type { SortKey } from '../data-editor/model';
import { readUpTo } from '../data-editor/readRows';
import { useDataExport } from '../data-editor/useDataExport';
import { useDataEditor } from '../data-editor/useDataEditor';
import { useTxLost } from '../../shared/useTxLost';
import { RowCount } from './RowCount';
import { type Counted, useTableTotals } from './useTableTotals';

const maxKept = 50_000; // rows read again after a save

interface Query {
  where: string; // as typed
  conds: api.FilterCond[];
  order: SortKey[];
}

interface DataTabProps {
  connId: string;
  docId: string; // the table tab; the data has a transaction of its own
  table: string;
  prod: boolean;
  active: boolean; // shown, and no script changes the table
  onDirty: (dirty: boolean) => void;
}

// DataTab shows and edits the rows of a table: a filter, an order by the
// column headers, and edits saved and committed together. Its transaction
// is open only while the tab is active: left open, it would make DROP TABLE
// wait forever.
export function DataTab({ connId, docId, table, prod, active, onDirty }: DataTabProps) {
  const dataDoc = `${docId}-data`;
  const [txOpen, setTxOpen] = useState(false);
  const onTx = useCallback((tx: query.TxState) => {
    setTxOpen(tx.active);
  }, []);
  const ed = useDataEditor(connId, dataDoc, true, onTx);
  const { reset, setStatus, endTx } = ed;
  useTxLost(connId, dataDoc, (why) => {
    setTxOpen(false);
    ed.closeCursor(
      why === 'idle' ? 'транзакция завершена после простоя' : 'связь с сервером прерывалась',
    );
  });
  const [where, setWhere] = useState('');
  const [columns, setColumns] = useState<query.Column[]>([]);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  // What the rows are read by; a new value reads them again.
  const [filter, setFilter] = useState<Query>({ where: '', conds: [], order: [] });
  const [withFilter, setWithFilter] = useState(false);
  const [conds, setConds] = useState<Condition[]>([]);
  const used = useMemo(
    () =>
      ready(
        conds,
        columns.map((c) => c.type),
      ),
    [columns, conds],
  );
  const [withTotals, setWithTotals] = useState(false);
  const [shown, setShown] = useState<Counted>(); // what the rows on the screen are
  const totals = useTableTotals(
    connId,
    `${dataDoc}-totals`,
    table,
    withTotals && active && !loading ? shown : undefined,
  );
  const seq = useRef(0); // of the last load; a later one drops it
  const closed = useRef(false);

  const loadedBy = useRef<Query>(undefined); // the query of the rows shown
  const count = useRef(0);
  useEffect(() => {
    count.current = ed.rows.length;
  }, [ed.rows]);
  const exporter = useDataExport(connId, `${dataDoc}-export`, ed.src?.sql);

  const load = useCallback(() => {
    const id = ++seq.current;
    const stale = () => closed.current || id !== seq.current;
    const keys = filter.order.map((k) => api.SortKey.createFrom(k));
    setLoading(true);
    TableData(connId, table, filter.where, filter.conds, keys)
      .then(async (src) => {
        if (stale()) return;
        const res = await Execute(connId, dataDoc, src.sql, {});
        // The same rows once more: the grid stays where it was.
        const keep = loadedBy.current === filter ? Math.min(count.current, maxKept) : 0;
        if (closed.current) void CloseDoc(connId, dataDoc, false); // it began a transaction anew
        if (stale()) return;
        onTx(res.result.tx);
        setError(res.error?.message ?? '');
        if (res.error) return;
        const page = await readUpTo(connId, dataDoc, res.result, keep);
        if (stale()) return;
        loadedBy.current = filter;
        setColumns(res.result.columns);
        setShown({ columns: res.result.columns, where: filter.where, conds: filter.conds });
        reset(src, page.rows, page.more);
      })
      .catch((e: unknown) => {
        if (!stale()) setError(errorText(e));
      })
      .finally(() => {
        if (!stale()) setLoading(false);
      });
  }, [connId, dataDoc, filter, onTx, reset, table]);

  useEffect(() => {
    closed.current = false;
    return () => {
      closed.current = true;
      void CloseDoc(connId, dataDoc, false);
    };
  }, [connId, dataDoc]);

  // Read on opening, on every return to the tab and on a new filter or
  // order, unless there are edits.
  const pending = useRef(0);
  useEffect(() => {
    pending.current = ed.pending;
  }, [ed.pending]);
  useEffect(() => {
    if (active && pending.current === 0) load();
  }, [active, load]);

  // A save or a read in progress finishes first: ending the transaction
  // between the statements of a save would keep a part of the edits.
  const idle = !ed.busy && !loading;
  useEffect(() => {
    if (!active && txOpen && idle) endTx();
  }, [active, txOpen, idle, endTx]);

  useEffect(() => {
    onDirty(ed.pending > 0);
  }, [ed.pending, onDirty]);

  const requery = (patch: Partial<Query>) => {
    if (ed.pending > 0) {
      setStatus({ ok: false, text: 'сначала сохраните или отмените правки' });
      return false;
    }
    setFilter({ ...filter, ...patch });
    return true;
  };
  const apply = () => requery({ where, conds: withFilter ? filterConds(columns, used) : [] });

  // Hiding the panel drops its conditions from the query, not what is typed.
  const toggleFilter = () => {
    if (withFilter) {
      if (filter.conds.length > 0 && !requery({ conds: [] })) return;
    } else if (conds.length === 0) {
      setConds([
        newCondition(
          columns.map((c) => c.type),
          [],
        ),
      ]);
    }
    setWithFilter(!withFilter);
  };

  return (
    <div className="te-data">
      <div className="toolbar te-line">
        <span className="muted">WHERE</span>
        <input
          className="grow mono"
          placeholder="Условие отбора, например id > 100"
          value={where}
          onChange={(e) => {
            setWhere(e.target.value);
          }}
          onKeyDown={(e) => {
            if (e.key === 'Enter') apply();
          }}
        />
        <button
          type="button"
          onClick={() => {
            apply();
          }}
        >
          Отобрать
        </button>
        <button
          type="button"
          className={withFilter ? 'active' : ''}
          disabled={columns.length === 0}
          title="Условия по столбцам, вместе с WHERE"
          onClick={toggleFilter}
        >
          Фильтр
        </button>
      </div>
      {error && <div className="tree-error">{error}</div>}
      {ed.src && (
        <div className="te-data-main">
          <div className="te-data-rows" inert={loading}>
            <DataGrid
              connId={connId}
              docId={dataDoc}
              columns={columns}
              ed={ed}
              prod={prod}
              txOpen={txOpen}
              onSort={(order) => {
                requery({ order });
              }}
              onReload={load}
              exporter={exporter}
              count={
                <RowCount
                  connId={connId}
                  docId={`${dataDoc}-count`}
                  table={table}
                  of={active && !loading ? shown : undefined}
                />
              }
              totals={{
                ...totals,
                on: withTotals,
                onToggle: () => {
                  setWithTotals(!withTotals);
                },
              }}
            />
          </div>
          {withFilter && (
            <FilterPanel
              columns={columns}
              conds={conds}
              used={used}
              onChange={setConds}
              onApply={apply}
            />
          )}
        </div>
      )}
    </div>
  );
}
