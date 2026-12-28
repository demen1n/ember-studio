import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { flushSync } from 'react-dom';

import { Fetch, Rollback, SaveRows } from '../../wailsjs/go/api/App';
import { api, query } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { type Conflict, conflictsOf, resolve } from './conflicts';
import { appendRows, buildEdits, type DataRow, rowChanged } from './model';

const fetchSize = 200;
const allChunk = 10_000;
// More rows with their edits take too much memory: a filter is the way.
const maxRows = 500_000;

let seq = 0;
const newId = () => `n${String(++seq)}`;

export interface CellEdit {
  id: string; // of the row
  col: number;
  value: unknown;
}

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

  const [reading, setReading] = useState(false); // all the rows
  const stopped = useRef(false);
  const latest = useRef(rows);
  useLayoutEffect(() => {
    latest.current = rows;
  }, [rows]);
  useEffect(() => {
    stopped.current = false;
    return () => {
      stopped.current = true;
    };
  }, []);

  // reset takes a fresh result: its first page and the source.
  const reset = useCallback((source: api.DataSource, first: unknown[][], hasMore: boolean) => {
    setSrc(source);
    stopped.current = true; // a read of the rows before
    setRows(appendRows([], first));
    setMore(hasMore);
    setFailed(undefined);
    setConflicts([]);
  }, []);

  const fetchMore = useCallback(() => {
    setBusy(true);
    Fetch(connId, docId, fetchSize)
      .then(
        (p) => {
          setRows((list) => appendRows(list, p.rows));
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

  // readAll reads the rest and returns every row as edited; undefined when
  // the reading ended before the result did.
  const readAll = useCallback(async () => {
    const all = () => latest.current.map((r) => r.cur);
    if (!more) return all();
    if (busy) return undefined;
    stopped.current = false;
    // A function: stop() changes it while a chunk is read.
    const isStopped = () => stopped.current;
    setBusy(true);
    setReading(true);
    try {
      for (;;) {
        const p = await Fetch(connId, docId, allChunk);
        if (isStopped() && !p.more && p.rows.length === 0) return undefined;
        // The rows are in latest once this returns.
        flushSync(() => {
          setRows((list) => appendRows(list, p.rows));
          setMore(p.more);
        });
        if (!p.more) return all();
        if (isStopped()) return undefined;
        if (latest.current.length >= maxRows) {
          setStatus({
            ok: false,
            text: `прочитано строк: ${String(latest.current.length)}, это не всё: сузьте отбор или выгрузите в файл`,
          });
          return undefined;
        }
      }
    } catch (e) {
      setStatus({ ok: false, text: errorText(e) });
      return undefined;
    } finally {
      setBusy(false);
      setReading(false);
    }
  }, [busy, connId, docId, more]);

  const stopReading = useCallback(() => {
    stopped.current = true;
  }, []);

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

  // change sets cells and adds rows with the given ones; it returns the ID
  // of the last row added.
  const change = useCallback((cells: CellEdit[], added: unknown[][]) => {
    const byRow = new Map<string, CellEdit[]>();
    for (const c of cells) byRow.set(c.id, [...(byRow.get(c.id) ?? []), c]);
    const fresh = added.map((cur) => ({ id: newId(), orig: null, cur, deleted: false }));
    setRows((list) => [
      ...list.map((r) => {
        const edits = byRow.get(r.id);
        if (!edits) return r;
        const cur = [...r.cur];
        for (const e of edits) cur[e.col] = e.value;
        return { ...r, cur };
      }),
      ...fresh,
    ]);
    return fresh.at(-1)?.id;
  }, []);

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
    readAll,
    stopReading,
    reading,
    closeCursor,
    setCell,
    change,
    toggleDelete,
    revert,
    save,
    endTx,
  };
}
