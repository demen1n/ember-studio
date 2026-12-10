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
  onDirty: (dirty: boolean) => void;
}

// DataTab shows and edits the rows of a table: a filter, an order by the
// column headers, and edits saved and committed together.
export function DataTab({ connId, docId, table, prod, onDirty }: DataTabProps) {
  const dataDoc = `${docId}-data`;
  const ed = useDataEditor(connId, dataDoc, true);
  const { reset, setStatus } = ed;
  const [where, setWhere] = useState('');
  const [columns, setColumns] = useState<query.Column[]>([]);
  const [error, setError] = useState('');
  const query = useRef<{ where: string; order: SortKey[] }>({ where: '', order: [] });

  const load = useCallback(() => {
    const { where: w, order } = query.current;
    TableData(
      connId,
      table,
      w,
      order.map((k) => api.SortKey.createFrom(k)),
    )
      .then(async (src) => {
        const res = await Execute(connId, dataDoc, src.sql, {});
        setError(res.error?.message ?? '');
        if (res.error) return;
        setColumns(res.result.columns);
        reset(src, res.result.rows, res.result.more);
      })
      .catch((e: unknown) => {
        setError(errorText(e));
      });
  }, [connId, dataDoc, reset, table]);

  useEffect(() => {
    load();
    return () => {
      void CloseDoc(connId, dataDoc, false);
    };
  }, [connId, dataDoc, load]);

  useEffect(() => {
    onDirty(ed.pending > 0);
  }, [ed.pending, onDirty]);

  const requery = (patch: Partial<typeof query.current>) => {
    if (ed.pending > 0) {
      setStatus({ ok: false, text: 'сначала сохраните или отмените правки' });
      return;
    }
    query.current = { ...query.current, ...patch };
    load();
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
        <DataGrid
          connId={connId}
          docId={dataDoc}
          columns={columns}
          ed={ed}
          prod={prod}
          onSort={(order) => {
            requery({ order });
          }}
          onReload={load}
        />
      )}
    </div>
  );
}
