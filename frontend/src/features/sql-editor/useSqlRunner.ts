import { useCallback, useRef, useState } from 'react';

import {
  Cancel,
  Commit,
  Execute,
  Export,
  Fetch,
  ParamHints,
  PlanDebug,
  PlanRun,
  Rollback,
} from '../../wailsjs/go/api/App';
import { api, type fb, type query } from '../../wailsjs/go/models';
import { EventsOn } from '../../wailsjs/runtime/runtime';
import { getSettings } from '../../app/settings';
import { errorText } from '../../shared/errors';
import { type ExportProgress, exported, exporting } from './exportText';
import { clearMarkers, markError, selectionOffsets } from './markers';
import type { CodeEditor } from './SqlEditor';

export type ParamValues = Record<string, string | null>;
export type AskParams = (
  names: string[],
  last: ParamValues,
  hints: api.ParamHint[],
) => Promise<ParamValues | null>;

// ConfirmEnd asks before the transaction is committed or rolled back.
export type ConfirmEnd = (commit: boolean) => Promise<boolean>;

export interface ShownResult {
  key: number; // new grid per result
  columns: query.Column[];
  rows: unknown[][];
  more: boolean;
  affected: number;
  elapsedMs: number;
  verb: string;
  stats?: fb.Stats; // work on the server, when reported
}

// RunError is why a statement gave no result.
export interface RunError {
  message: string;
  codes?: string; // of the server
  at?: number; // UTF-16 offset in the text of the editor
}

export interface TxView {
  active: boolean;
  dirty: boolean;
  // keepRows: it ended with the connection and had no changes, so the rows
  // read in it are as good as before.
  keepRows?: boolean;
}

export const noTx: TxView = { active: false, dirty: false };

const errorCodes = (e: api.SQLError) =>
  `SQLCODE ${String(e.sqlCode)} · GDSCODE ${String(e.gdsCode)} · SQLSTATE ${e.sqlState}`;

// useSqlRunner runs statements of one query tab in the editor transaction.
// docId is `<editor>/<tab>`; onTx reports the transaction to the editor.
export function useSqlRunner(connId: string, docId: string, onTx: (tx: TxView) => void) {
  const [running, setRunning] = useState(false);
  const [result, setResult] = useState<ShownResult>();
  const [error, setError] = useState<RunError>();
  const [cancelling, setCancelling] = useState(false);
  // The work of the last statement, failed ones too; it grows with the
  // fetched pages, as more tells whether there are some left.
  const [analysis, setAnalysis] = useState<query.Analysis>();
  const [more, setMore] = useState(false);
  const [note, setNote] = useState({ text: '', failed: false });
  const setMessage = useCallback((text: string) => {
    setNote({ text, failed: false });
  }, []);
  const setFailure = useCallback((text: string) => {
    setNote({ text, failed: true });
  }, []);
  const [lastSql, setLastSql] = useState('');
  const last = useRef<{ sql: string; params: ParamValues }>(undefined);
  const paramValues = useRef<ParamValues>({});
  const seq = useRef(0);
  const executing = useRef(false);
  const started = useRef(false); // a run, from its key to its result

  const setTx = useCallback(
    (t: TxView) => {
      onTx({ active: t.active, dirty: t.dirty });
    },
    [onTx],
  );

  const runOnce = useCallback(
    async (editor: CodeEditor, ask: AskParams, confirmEnd: ConfirmEnd) => {
      const sel = selectionOffsets(editor);
      const plan = await PlanRun(sel.text, sel.cursor, sel.start, sel.end);
      if (plan.error) {
        setError({ message: plan.error });
        return;
      }
      if (plan.endsTx && !(await confirmEnd(plan.endsTx === 'commit'))) return;
      let params: ParamValues = {};
      if (plan.params.length > 0) {
        // Types are a help: without them the values are asked for all the same.
        const hints = await ParamHints(connId, plan.sql).catch(() => []);
        const values = await ask(plan.params, paramValues.current, hints);
        if (!values) {
          return;
        }
        params = values;
        paramValues.current = { ...paramValues.current, ...values };
      }

      clearMarkers(editor);
      setRunning(true);
      executing.current = true;
      setError(undefined);
      setMessage('');
      try {
        const res = await Execute(connId, docId, plan.sql, params);
        setTx(res.result.tx);
        setAnalysis(res.result.analysis ?? undefined);
        setMore(!res.error && res.result.more);
        if (res.error) {
          const { message, offset } = res.error;
          const at = offset >= 0 ? plan.start + offset : undefined;
          setError({ message, codes: errorCodes(res.error), at });
          if (at !== undefined) markError(editor, at, message);
          return;
        }
        last.current = { sql: plan.sql, params };
        setLastSql(plan.sql);
        const r = res.result;
        setResult({
          key: ++seq.current,
          columns: r.columns,
          rows: r.rows,
          more: r.more,
          affected: r.affected,
          elapsedMs: r.elapsedMs,
          verb: r.verb,
          stats: r.stats ?? undefined,
        });
      } catch (e) {
        setError({ message: errorText(e) });
      } finally {
        executing.current = false;
        setCancelling(false);
        setRunning(false);
      }
    },
    [connId, docId, setTx, setMessage],
  );

  // A second F9 may come before the first shows as running: it must not run
  // an UPDATE twice.
  const run = useCallback(
    async (editor: CodeEditor, ask: AskParams, confirmEnd: ConfirmEnd) => {
      if (started.current) return;
      started.current = true;
      try {
        setMessage('');
        await runOnce(editor, ask, confirmEnd);
      } catch (e) {
        setError({ message: errorText(e) });
      } finally {
        started.current = false;
      }
    },
    [runOnce, setMessage],
  );

  // planDebug returns the EXECUTE BLOCK at the cursor or selected, if it can
  // be debugged; else the message says why.
  const planDebug = useCallback(async (editor: CodeEditor) => {
    const sel = selectionOffsets(editor);
    clearMarkers(editor);
    try {
      const plan = await PlanDebug(sel.text, sel.cursor, sel.start, sel.end);
      if (!plan.error) {
        setError(undefined);
        return plan.sql;
      }
      setError({ message: plan.error, at: plan.sql ? plan.start : undefined });
      if (plan.sql) markError(editor, plan.start, plan.error);
    } catch (e) {
      setError({ message: errorText(e) });
    }
    return undefined;
  }, []);

  const endTx = useCallback(
    async (commit: boolean) => {
      try {
        setTx(await (commit ? Commit(connId, docId) : Rollback(connId, docId)));
        setMessage(commit ? 'Транзакция подтверждена' : 'Транзакция откачена');
      } catch (e) {
        setFailure(errorText(e));
      }
    },
    [connId, docId, setTx, setMessage, setFailure],
  );

  // clearData drops a result with rows when the editor transaction ends, as
  // IBExpert does: its cursor is closed and the rows may be rolled back
  // (#70). A summary of affected rows stays.
  const clearData = useCallback(() => {
    seq.current++; // pages being read are of the dropped result
    setResult((r) => (r && r.columns.length > 0 ? undefined : r));
    setMore(false);
  }, []);

  // closeCursor keeps the rows read; there is nowhere to read more from.
  const closeCursor = useCallback(() => {
    setMore(false);
  }, []);

  const fetch = useCallback(
    async (n: number) => {
      // The read would wait for the statement and take rows of its result.
      if (executing.current) throw new Error('выполняется другой запрос');
      const key = seq.current;
      const page = await Fetch(connId, docId, n);
      if (key === seq.current) {
        // else a later statement has its own
        if (page.analysis) setAnalysis(page.analysis);
        setMore(page.more);
      }
      return page;
    },
    [connId, docId],
  );

  // again runs the last statement once more, for the editable result.
  const again = useCallback(() => {
    const l = last.current;
    return l ? Execute(connId, docId, l.sql, l.params) : Promise.reject(new Error('нет запроса'));
  }, [connId, docId]);

  const cancel = useCallback(() => {
    setCancelling(true);
    Cancel(connId, docId).catch((e: unknown) => {
      setCancelling(false);
      setFailure(errorText(e));
    });
  }, [connId, docId, setFailure]);

  const exportAs = useCallback(
    async (format: 'csv' | 'xlsx') => {
      if (!last.current) {
        return;
      }
      setMessage(exporting(0));
      setRunning(true);
      const off = EventsOn('export:progress', (p: ExportProgress) => {
        if (p.connId === connId && p.docId === docId) setMessage(exporting(p.rows));
      });
      try {
        const l = last.current;
        const { dateFormat, decimalMark } = getSettings();
        const opt = new api.ExportOptions({ format, dateFormat, decimalMark });
        const out = await Export(connId, docId, l.sql, l.params, opt);
        setTx(out.tx);
        setMessage(exported(out));
      } catch (e) {
        setFailure(errorText(e));
      } finally {
        off();
        setCancelling(false);
        setRunning(false);
      }
    },
    [connId, docId, setTx, setMessage, setFailure],
  );

  return {
    running,
    result,
    analysis,
    more,
    error,
    note,
    cancelling,
    setTx,
    lastSql,
    run,
    planDebug,
    endTx,
    clearData,
    closeCursor,
    fetch,
    again,
    cancel,
    exportAs,
  };
}
