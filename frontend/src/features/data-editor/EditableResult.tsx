import { useCallback, useEffect, useState } from 'react';

import type { api, query } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { DataGrid } from './DataGrid';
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

  const reload = useCallback(() => {
    execute().then(
      (res) => {
        onTx(res.result.tx);
        if (res.error) {
          setStatus({ ok: false, text: res.error.message });
          return;
        }
        setColumns(res.result.columns);
        reset(src, res.result.rows, res.result.more);
      },
      (e: unknown) => {
        setStatus({ ok: false, text: errorText(e) });
      },
    );
  }, [execute, onTx, reset, setStatus, src]);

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
