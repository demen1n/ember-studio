import { useCallback, useEffect, useRef, useState } from 'react';

import type { api, query } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { DataGrid } from './DataGrid';
import { readUpTo } from './readRows';
import { useDataEditor } from './useDataEditor';

interface EditableResultProps {
  connId: string;
  docId: string;
  prod: boolean;
  src: api.DataSource;
  execute: () => Promise<api.ExecResult>; // runs the query again
  onTx: (tx: query.TxState) => void;
  onClose: () => void;
}

// EditableResult edits the rows of a SQL tab result over one table. The
// edits go into the transaction of the tab and are not committed: the tab
// commits or rolls back as it does for any statement.
export function EditableResult(props: EditableResultProps) {
  const { connId, docId, prod, src, execute, onTx, onClose } = props;
  const ed = useDataEditor(connId, docId, false, onTx);
  const { reset, setStatus } = ed;
  const [columns, setColumns] = useState<query.Column[]>([]);

  const count = useRef(0); // rows on the screen: a save keeps the place
  useEffect(() => {
    count.current = ed.rows.length;
  }, [ed.rows]);

  const reload = useCallback(() => {
    execute()
      .then(async (res) => {
        onTx(res.result.tx);
        if (res.error) {
          setStatus({ ok: false, text: res.error.message });
          return;
        }
        const page = await readUpTo(connId, docId, res.result, count.current);
        setColumns(res.result.columns);
        reset(src, page.rows, page.more);
      })
      .catch((e: unknown) => {
        setStatus({ ok: false, text: errorText(e) });
      });
  }, [connId, docId, execute, onTx, reset, setStatus, src]);

  useEffect(() => {
    reload();
  }, [reload]);

  return (
    <div className="editable-result">
      <div className="toolbar data-toolbar">
        <strong>Правка {src.table}</strong>
        <span className="muted">Изменения попадут в транзакцию вкладки</span>
        <span className="grow" />
        <button type="button" disabled={ed.pending > 0} onClick={onClose}>
          Закончить правку
        </button>
      </div>
      {ed.src && (
        <DataGrid
          connId={connId}
          docId={docId}
          columns={columns}
          ed={ed}
          prod={prod}
          onReload={reload}
        />
      )}
    </div>
  );
}
