import { useCallback, useEffect, useRef, useState } from 'react';

import {
  NewTable,
  OpenTable,
  PlanDropTable,
  PlanRestore,
  PlanTable,
  PlanTableAction,
  TableEditorInfo,
} from '../../wailsjs/go/api/App';
import type { api, ddl } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { useRefresh } from '../../shared/useRefresh';
import { useScriptRun } from '../script-runner/useScriptRun';
import type { ScriptDone, ScriptEvent } from '../script-runner/events';
import { type TableAction, titles } from './actions';
import { fromGo, sameTable, type Table, toGo } from './model';

export interface TableEvents {
  onRenamed: (name: string) => void; // a new table got its name on the server
  onDropped: () => void;
}

// Review is a plan waiting for the person to accept it.
export interface Review {
  plan: api.TablePlan;
  action: 'alter' | 'drop' | 'restore' | TableAction;
}

// Halfway is a change run step by step that failed: some constraints may have
// been dropped and not created again.
interface Halfway {
  orig: Table;
  edited: Table;
  restore?: api.TableRestore; // unset when the server did not tell
}

interface Status {
  ok: boolean;
  text: string;
}

// after tells what a failed run has left in the table.
function after(steps: boolean, done: ScriptDone): string {
  if (steps) return ' — выполненные до неё операции остались';
  return done.unknown > 0 ? '' : ' — таблица осталась прежней';
}

// useTableEditor keeps the server version of a table and the edited one,
// builds the ALTER script between them and runs it: in one transaction where
// the server can, else each statement is committed at once.
export function useTableEditor(connId: string, docId: string, name: string, events: TableEvents) {
  const [info, setInfo] = useState<api.TableEditorInfo>();
  const [base, setBase] = useState<Table | null>(null); // null for a new table
  const [initial, setInitial] = useState<Table>();
  const [table, setTable] = useState<Table>();
  const [loadError, setLoadError] = useState('');
  const { round, retry } = useRefresh(connId, loadError !== ''); // only until it is open
  const [review, setReview] = useState<Review>();
  const [status, setStatus] = useState<Status>();
  const [busy, setBusy] = useState(false);
  const eventsRef = useRef(events);
  const [halfway, setHalfway] = useState<Halfway>();
  const running = useRef<{ action: Review['action']; steps: boolean; orig: Table | null }>({
    action: 'alter',
    steps: true,
    orig: null,
  });
  useEffect(() => {
    eventsRef.current = events;
  });

  // The name is read once: a new table renamed after its creation keeps
  // its edits.
  const openedAs = useRef(name);
  useEffect(() => {
    const open = openedAs.current
      ? OpenTable(connId, openedAs.current).then((t) => {
          setBase(fromGo(t));
          return t;
        })
      : NewTable();
    Promise.all([TableEditorInfo(connId), open]).then(
      ([i, t]) => {
        setLoadError('');
        setInfo(i);
        setInitial(fromGo(t));
        setTable(fromGo(t));
      },
      (e: unknown) => {
        setLoadError(errorText(e));
      },
    );
  }, [connId, round]);

  // reload takes the server version after a run: on success it replaces
  // the edits, after a failure the edits stay and the next plan is built
  // against what the server has now.
  const reload = useCallback(
    (tableName: string, ok: boolean) => {
      OpenTable(connId, tableName).then(
        (t) => {
          const server = fromGo(t);
          setBase(server);
          if (ok) {
            setInitial(server);
            setTable(server);
          }
          if (!openedAs.current) {
            openedAs.current = tableName;
            eventsRef.current.onRenamed(tableName);
          }
        },
        (e: unknown) => {
          if (!ok && !openedAs.current) return; // a new table that was not created
          const now = ok ? 'изменения применены, но таблица' : 'таблица';
          setStatus({ ok: false, text: `${now} не перечитана: ${errorText(e)}` });
        },
      );
    },
    [connId],
  );

  // checkLost asks the server what a change that failed half way has dropped.
  const checkLost = useCallback(
    async (h: Halfway) => {
      try {
        const restore = await PlanRestore(connId, toGo(h.orig), toGo(h.edited));
        setHalfway(restore.lost.length > 0 ? { ...h, restore } : undefined);
        return restore;
      } catch (e) {
        setHalfway(h);
        throw e;
      }
    },
    [connId],
  );

  const tableRef = useRef(table);
  useEffect(() => {
    tableRef.current = table;
  });
  const onDone = useCallback(
    (done: ScriptDone, firstError?: ScriptEvent) => {
      setBusy(false);
      const ok = done.failed === 0 && !done.canceled && !done.error;
      const { action, steps, orig } = running.current;
      if (action === 'drop') {
        if (ok) eventsRef.current.onDropped();
        else setStatus({ ok: false, text: firstError?.error?.message ?? done.error });
        return;
      }
      setStatus(
        ok
          ? { ok: true, text: titles[action].done }
          : {
              ok: false,
              text: `ошибка: ${firstError?.error?.message ?? (done.error || 'прервано')}${after(steps, done)}`,
            },
      );
      const t = tableRef.current;
      if (!t) return;
      // A restore leaves the edits: they are still to be applied.
      reload(t.name, ok && action !== 'restore');
      if (action === 'restore' && ok) setHalfway(undefined);
      if (action === 'alter') {
        if (ok || !steps || !orig) setHalfway(undefined);
        // An error leaves the button that asks again.
        else checkLost({ orig, edited: t }).catch(() => undefined);
      }
    },
    [reload, checkLost],
  );
  const runner = useScriptRun(connId, docId, false, { onDone });

  const plan = useCallback(() => {
    if (!table) return;
    setStatus(undefined);
    setBusy(true);
    PlanTable(connId, (base ? toGo(base) : null) as ddl.Table, toGo(table)).then(
      (p) => {
        setBusy(false);
        setReview({ plan: p, action: 'alter' });
      },
      (e: unknown) => {
        setBusy(false);
        setStatus({ ok: false, text: errorText(e) });
      },
    );
  }, [base, connId, table]);

  const planDrop = useCallback(() => {
    if (!base) return;
    PlanDropTable(connId, base.name).then(
      (p) => {
        setReview({ plan: p, action: 'drop' });
      },
      (e: unknown) => {
        setStatus({ ok: false, text: errorText(e) });
      },
    );
  }, [base, connId]);

  // planAction is for a table without edits: the run takes the server
  // version again.
  const planAction = useCallback(
    (action: TableAction) => {
      if (!base) return;
      setStatus(undefined);
      setBusy(true);
      PlanTableAction(connId, base.name, action)
        .then(
          (p) => {
            setReview({ plan: p, action });
          },
          (e: unknown) => {
            setStatus({ ok: false, text: errorText(e) });
          },
        )
        .finally(() => {
          setBusy(false);
        });
    },
    [base, connId],
  );

  const apply = useCallback(
    (script: string, steps: boolean) => {
      if (!review) return;
      running.current = { action: review.action, steps, orig: base };
      setReview(undefined);
      setBusy(true);
      runner.run(script, { continueOnError: false, autoDDL: steps });
    },
    [base, review, runner],
  );

  // takeServer drops the edits for the version somebody else made.
  const takeServer = useCallback((server: ddl.Table) => {
    const t = fromGo(server);
    setBase(t);
    setInitial(t);
    setTable(t);
    setReview(undefined);
  }, []);

  // planRestore opens the script that brings back what is lost, read anew.
  const planRestore = useCallback(() => {
    if (!halfway) return;
    setBusy(true);
    checkLost(halfway)
      .then(
        (r) => {
          if (r.lost.length > 0) setReview({ plan: r.plan, action: 'restore' });
        },
        (e: unknown) => {
          setStatus({ ok: false, text: errorText(e) });
        },
      )
      .finally(() => {
        setBusy(false);
      });
  }, [halfway, checkLost]);

  const revert = useCallback(() => {
    if (initial) setTable(initial);
  }, [initial]);

  const dirty = !!table && !!initial && !sameTable(table, initial);

  return {
    info,
    base,
    table,
    setTable,
    loadError,
    retry,
    review,
    status,
    busy: busy || runner.running,
    running: runner.running, // a script changes the table
    dirty,
    plan,
    planDrop,
    planAction,
    halfway,
    planRestore,
    apply,
    takeServer,
    revert,
    cancelReview: () => {
      setReview(undefined);
    },
  };
}
