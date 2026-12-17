import { useCallback, useEffect, useRef, useState } from 'react';

import { CloseDoc, Execute, TableData } from '../../wailsjs/go/api/App';
import { api, type query } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { DataGrid, type SortKey } from '../data-editor/DataGrid';
import { useDataEditor } from '../data-editor/useDataEditor';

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
  const [where, setWhere] = useState('');
  const [columns, setColumns] = useState<query.Column[]>([]);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  // What the rows are read by; a new value reads them again.
  const [filter, setFilter] = useState<{ where: string; order: SortKey[] }>({
    where: '',
    order: [],
  });
  const seq = useRef(0); // of the last load; a later one drops it
  const closed = useRef(false);

  const load = useCallback(() => {
    const id = ++seq.current;
    const stale = () => closed.current || id !== seq.current;
    const keys = filter.order.map((k) => api.SortKey.createFrom(k));
    setLoading(true);
    TableData(connId, table, filter.where, keys)
      .then(async (src) => {
        if (stale()) return;
        const res = await Execute(connId, dataDoc, src.sql, {});
        if (closed.current) void CloseDoc(connId, dataDoc, false); // it began a transaction anew
        if (stale()) return;
        onTx(res.result.tx);
        setError(res.error?.message ?? '');
        if (res.error) return;
        setColumns(res.result.columns);
        reset(src, res.result.rows, res.result.more);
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

  const requery = (patch: Partial<typeof filter>) => {
    if (ed.pending > 0) {
      setStatus({ ok: false, text: 'сначала сохраните или отмените правки' });
      return;
    }
    setFilter({ ...filter, ...patch });
  };

  return (
    <div className="te-data">
      <div className="te-line">
        <span className="muted">WHERE</span>
        <input
          className="grow mono"
          placeholder="условие отбора, например id > 100"
          value={where}
          onChange={(e) => {
            setWhere(e.target.value);
          }}
          onKeyDown={(e) => {
            if (e.key === 'Enter') requery({ where });
          }}
        />
        <button
          type="button"
          onClick={() => {
            requery({ where });
          }}
        >
          Отобрать
        </button>
      </div>
      {error && <div className="tree-error">{error}</div>}
      {ed.src && (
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
          />
        </div>
      )}
    </div>
  );
}
