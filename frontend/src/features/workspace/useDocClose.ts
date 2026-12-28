import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from 'react';

import { AbortDoc, CloseDoc, DebugEnd } from '../../wailsjs/go/api/App';
import { errorText } from '../../shared/errors';
import { runsIn } from '../script-runner/runs';
import { scriptRuns } from '../script-runner/scriptRuns';
import type { TxView } from '../sql-editor/useSqlRunner';
import { lossesOf } from './tabState';
import type { Doc } from './useDocs';

// useDocClose ends the transaction of a closed tab, asking first when it
// has uncommitted changes. Object editors with edits not compiled ask too.
export function useDocClose(connId: string, docs: Doc[], close: (id: string) => void) {
  const [tx, setTx] = useState<Record<string, TxView>>({});
  const [edited, setEdited] = useState<Record<string, boolean>>({});
  const [asking, setAsking] = useState<string>();
  const [busy, setBusy] = useState<Record<string, boolean>>({}); // run a statement
  const [stopping, setStopping] = useState<string>(); // asks to stop its script or statement
  const [error, setError] = useState('');
  const [failed, setFailed] = useState<string>(); // the tab error is about
  const running = useSyncExternalStore(scriptRuns.subscribe, scriptRuns.running);

  const onTx = useCallback((id: string, t: TxView) => {
    setTx((m) => ({ ...m, [id]: t }));
  }, []);

  const onEdited = useCallback((id: string, dirty: boolean) => {
    setEdited((m) => (m[id] === dirty ? m : { ...m, [id]: dirty }));
  }, []);

  const onBusy = useCallback((id: string, b: boolean) => {
    setBusy((m) => ((m[id] ?? false) === b ? m : { ...m, [id]: b }));
  }, []);

  // queue has the tabs to close one after another, each with its question.
  const queue = useRef<string[]>([]);
  const request = useRef<(id: string) => void>(undefined);
  const next = useCallback((closed: string) => {
    if (queue.current[0] !== closed) return;
    queue.current = queue.current.slice(1);
    const [id] = queue.current;
    if (id !== undefined) request.current?.(id);
  }, []);

  const drop = useCallback(
    (id: string) => {
      setAsking(undefined);
      setEdited((m) => Object.fromEntries(Object.entries(m).filter(([k]) => k !== id)));
      close(id);
      next(id);
    },
    [close, next],
  );

  const finish = useCallback(
    (id: string, commit: boolean) => {
      // A rollback stops the running statement; when it cannot, the tab stays.
      const end = () => {
        if (docs.find((d) => d.id === id)?.type === 'debug') return DebugEnd(connId, id, false);
        return commit ? CloseDoc(connId, id, true) : AbortDoc(connId, id);
      };
      end().then(
        () => {
          setAsking(undefined);
          setError('');
          setTx((m) => Object.fromEntries(Object.entries(m).filter(([k]) => k !== id)));
          setBusy((m) => Object.fromEntries(Object.entries(m).filter(([k]) => k !== id)));
          close(id);
          next(id);
        },
        (e: unknown) => {
          queue.current = [];
          setError(errorText(e));
          setFailed(id);
        },
      );
    },
    [connId, docs, close, next],
  );

  // proceed closes a tab whose script, if any, may be stopped. No statement
  // runs in it.
  const proceed = useCallback(
    (id: string) => {
      const doc = docs.find((d) => d.id === id);
      if (doc?.type === 'debug') {
        finish(id, false); // a rollback is what the debugger ends with
        return;
      }
      if (doc?.type !== 'sql') {
        if (edited[id]) setAsking(id);
        else drop(id);
        return;
      }
      if (tx[id]?.dirty) {
        setAsking(id);
        return;
      }
      finish(id, false);
    },
    [docs, tx, edited, drop, finish],
  );

  const ask = useCallback(
    (id: string) => {
      if (busy[id] || runsIn(scriptRuns.running(), id)) setStopping(id);
      else proceed(id);
    },
    [busy, proceed],
  );

  useEffect(() => {
    request.current = ask;
  }, [ask]);

  const losses = (d: Doc) =>
    lossesOf(d.type, {
      running: Boolean(busy[d.id]) || runsIn(running, d.id),
      tx: tx[d.id]?.dirty ?? false,
      edited: edited[d.id] ?? false,
    });

  // closeMany closes the tabs with nothing to lose, then asks about the rest.
  const closeMany = (list: Doc[]) => {
    const lossy = list.filter((d) => losses(d).length > 0);
    queue.current = lossy.map((d) => d.id);
    for (const d of list) if (!lossy.includes(d)) proceed(d.id);
    const [first] = lossy;
    if (first) ask(first.id);
  };

  // reset forgets the state of tabs whose views start afresh.
  const reset = useCallback(() => {
    queue.current = [];
    setTx({});
    setEdited({});
    setBusy({});
    setAsking(undefined);
    setStopping(undefined);
    setError('');
  }, []);

  // restarted keeps what still holds for a tab whose view crashed: the
  // transaction lives in the core, unsaved edits were in the view.
  const restarted = useCallback(
    (id: string) => {
      onEdited(id, false);
    },
    [onEdited],
  );

  return {
    reset,
    restarted,
    txOf: (id: string): TxView | undefined => tx[id],
    onTx,
    onEdited,
    onBusy,
    discard: () => {
      if (asking) drop(asking);
    },
    request: (id: string) => {
      queue.current = [];
      ask(id);
    },
    closeMany,
    losses,
    asking,
    stopping,
    stoppingQuery: stopping !== undefined && Boolean(busy[stopping]),
    // The script stops when the tab closes: another question may follow.
    acceptStop: () => {
      setStopping(undefined);
      if (!stopping) return;
      // Its transaction ends with the statement: nothing is left to commit.
      if (busy[stopping]) finish(stopping, false);
      else proceed(stopping);
    },
    cancelStop: () => {
      queue.current = [];
      setStopping(undefined);
    },
    error,
    failed,
    clearError: () => {
      setError('');
    },
    commit: () => {
      if (asking) finish(asking, true);
    },
    rollback: () => {
      if (asking) finish(asking, false);
    },
    cancel: () => {
      queue.current = [];
      setAsking(undefined);
      setError('');
    },
  };
}
