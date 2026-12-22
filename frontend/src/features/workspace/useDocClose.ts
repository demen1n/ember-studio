import { useCallback, useState, useSyncExternalStore } from 'react';

import { CloseDoc } from '../../wailsjs/go/api/App';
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
  const [stopping, setStopping] = useState<string>(); // asks to stop its script
  const [error, setError] = useState('');
  const running = useSyncExternalStore(scriptRuns.subscribe, scriptRuns.running);

  const onTx = useCallback((id: string, t: TxView) => {
    setTx((m) => ({ ...m, [id]: t }));
  }, []);

  const onEdited = useCallback((id: string, dirty: boolean) => {
    setEdited((m) => (m[id] === dirty ? m : { ...m, [id]: dirty }));
  }, []);

  const drop = useCallback(
    (id: string) => {
      setAsking(undefined);
      setEdited((m) => Object.fromEntries(Object.entries(m).filter(([k]) => k !== id)));
      close(id);
    },
    [close],
  );

  const finish = useCallback(
    (id: string, commit: boolean) => {
      CloseDoc(connId, id, commit).then(
        () => {
          setAsking(undefined);
          setError('');
          setTx((m) => Object.fromEntries(Object.entries(m).filter(([k]) => k !== id)));
          close(id);
        },
        (e: unknown) => {
          setError(errorText(e));
        },
      );
    },
    [connId, close],
  );

  // proceed closes a tab whose script, if any, may be stopped.
  const proceed = useCallback(
    (id: string) => {
      const doc = docs.find((d) => d.id === id);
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

  const request = useCallback(
    (id: string) => {
      if (runsIn(scriptRuns.running(), id)) setStopping(id);
      else proceed(id);
    },
    [proceed],
  );

  const losses = (d: Doc) =>
    lossesOf(d.type, {
      running: runsIn(running, d.id),
      tx: tx[d.id]?.dirty ?? false,
      edited: edited[d.id] ?? false,
    });

  const dirty = useCallback(
    (id: string) => (tx[id]?.dirty ?? false) || (edited[id] ?? false) || runsIn(running, id),
    [tx, edited, running],
  );

  // reset forgets the state of tabs whose views start afresh.
  const reset = useCallback(() => {
    setTx({});
    setEdited({});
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
    discard: () => {
      if (asking) drop(asking);
    },
    request,
    dirty,
    losses,
    asking,
    stopping,
    // The script stops when the tab closes: another question may follow.
    acceptStop: () => {
      setStopping(undefined);
      if (stopping) proceed(stopping);
    },
    cancelStop: () => {
      setStopping(undefined);
    },
    error,
    commit: () => {
      if (asking) finish(asking, true);
    },
    rollback: () => {
      if (asking) finish(asking, false);
    },
    cancel: () => {
      setAsking(undefined);
      setError('');
    },
  };
}
