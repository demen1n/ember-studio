import { useCallback, useState } from 'react';

import { Fetch, Rollback, SaveRows } from '../../wailsjs/go/api/App';
import { api, query } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { type Conflict, conflictsOf, resolve } from './conflicts';
import { buildEdits, type DataRow, rowChanged } from './model';

const fetchSize = 200;

let seq = 0;
const newId = () => `n${String(++seq)}`;

export interface Status {
  ok: boolean;
  text: string;
}

// useDataEditor keeps the rows of a result read so far and the edits made
// to them. Edits stay here until save; save runs them all or none in the
// transaction of the tab (commit for the data tab of a table).
export function useDataEditor(
  connId: string,
  docId: string,
  commit: boolean,
  onTx?: (tx: query.TxState) => void,
) {
  const [src, setSrc] = useState<api.DataSource>();
  const [rows, setRows] = useState<DataRow[]>([]);
  const [more, setMore] = useState(false);
  const [status, setStatus] = useState<Status>();
  const [failed, setFailed] = useState<string>(); // id of the row that failed
  const [busy, setBusy] = useState(false);
  const [conflicts, setConflicts] = useState<Conflict[]>([]);

  // reset takes a fresh result: its first page and the source.
  const reset = useCallback((source: api.DataSource, first: unknown[][], hasMore: boolean) => {
    setSrc(source);
    setRows(first.map((r, i) => ({ id: `r${String(i)}`, orig: r, cur: [...r], deleted: false })));
    setMore(hasMore);
    setFailed(undefined);
    setConflicts([]);
  }, []);

  const fetchMore = useCallback(() => {
    setBusy(true);
    Fetch(connId, docId, fetchSize)
      .then(
        (p) => {
          setRows((list) => [
            ...list,
            ...p.rows.map((r: unknown[], i) => ({
              id: `r${String(list.length + i)}`,
              orig: r,
              cur: [...r],
              deleted: false,
            })),
          ]);
          setMore(p.more);
        },
        (e: unknown) => {
          setStatus({ ok: false, text: errorText(e) });
        },
      )
      .finally(() => {
        setBusy(false);
      });
  }, [connId, docId]);

  // closeCursor keeps the rows read and the edits: the transaction is gone.
  const closeCursor = useCallback((why: string) => {
    setMore(false);
    setStatus({
      ok: false,
      text: `${why}: остались прочитанные строки, остальные — после обновления`,
    });
  }, []);

  const setCell = useCallback((id: string, col: number, v: unknown) => {
    setRows((list) =>
      list.map((r) => (r.id === id ? { ...r, cur: r.cur.map((x, i) => (i === col ? v : x)) } : r)),
    );
  }, []);

  const addRow = useCallback(() => {
    const width = src?.columns.length ?? 0;
    const row: DataRow = {
      id: newId(),
      orig: null,
      cur: new Array<unknown>(width).fill(undefined),
      deleted: false,
    };
    setRows((list) => [...list, row]);
    return row.id;
  }, [src]);

  // toggleDelete marks rows deleted; a new row just goes away.
  const toggleDelete = useCallback((ids: string[]) => {
    setRows((list) =>
      list
        .filter((r) => !(ids.includes(r.id) && r.orig === null))
        .map((r) => (ids.includes(r.id) ? { ...r, deleted: !r.deleted } : r)),
    );
  }, []);

  const revert = useCallback(() => {
    setRows((list) =>
      list
        .filter((r) => r.orig !== null)
        .map((r) => ({ ...r, cur: [...(r.orig ?? [])], deleted: false })),
    );
    setFailed(undefined);
    setStatus(undefined);
  }, []);

  // endTx ends the transaction the rows were read in. Edits not saved stay;
  // reading further needs a new result.
  const endTx = useCallback(() => {
    setBusy(true);
    Rollback(connId, docId)
      .then(
        (tx) => {
          onTx?.(tx);
        },
        (e: unknown) => {
          onTx?.(query.TxState.createFrom({})); // the core drops it on a failure too
          setStatus({ ok: false, text: errorText(e) });
        },
      )
      .finally(() => {
        setBusy(false);
      });
  }, [connId, docId, onTx]);

  const pending = rows.filter(rowChanged).length;

  // save applies the edits; onSaved re-reads the data.
  const save = useCallback(
    (onSaved: () => void) => {
      if (!src) return;
      const { edits, index } = buildEdits(rows, src);
      if (edits.length === 0) return;
      setBusy(true);
      setFailed(undefined);
      SaveRows(
        connId,
        docId,
        src.table,
        edits.map((e) => api.RowEdit.createFrom(e)),
        commit,
      )
        .then(
          (res) => {
            onTx?.(res.tx);
            if (res.tx.broken) {
              setStatus({
                ok: false,
                text: `не сохранено, но часть правок осталась в транзакции: сделайте Rollback. ${res.error?.message ?? ''}`,
              });
              return;
            }
            if (res.unknown) {
              setStatus({ ok: false, text: res.error?.message ?? '' });
              return;
            }
            const found = conflictsOf(res.conflicts, index, rows, src);
            if (res.error || found.length > 0) setFailed(rows[index[res.failed] ?? -1]?.id);
            if (found.length > 0) {
              setConflicts(found);
              setStatus({
                ok: false,
                text: `не сохранено: строк, изменённых другими, — ${String(found.length)}`,
              });
              return;
            }
            if (res.error) {
              setStatus({ ok: false, text: `не сохранено: ${res.error.message}` });
              return;
            }
            setStatus({
              ok: true,
              text: commit
                ? `сохранено изменений: ${String(res.applied)}`
                : `изменений: ${String(res.applied)} — в транзакции вкладки, не закоммичено`,
            });
            onSaved();
          },
          (e: unknown) => {
            setStatus({ ok: false, text: errorText(e) });
          },
        )
        .finally(() => {
          setBusy(false);
        });
    },
    [commit, connId, docId, onTx, rows, src],
  );

  // settle resolves a conflict in the rows; the user saves again.
  const settle = useCallback((c: Conflict, mine: boolean) => {
    setRows((list) => list.map((r) => (r.id === c.rowId ? resolve(r, c, mine) : r)));
    setConflicts((list) => list.filter((x) => x.rowId !== c.rowId));
  }, []);
  const closeConflicts = useCallback(() => {
    setConflicts([]);
  }, []);

  return {
    conflicts,
    settle,
    closeConflicts,
    src,
    rows,
    more,
    status,
    setStatus,
    failed,
    busy,
    pending,
    reset,
    fetchMore,
    closeCursor,
    setCell,
    addRow,
    toggleDelete,
    revert,
    save,
    endTx,
  };
}
