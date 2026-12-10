import { useCallback, useState } from 'react';

import { CloseDoc } from '../../wailsjs/go/api/App';
import { errorText } from '../../shared/errors';
import type { TxView } from '../sql-editor/useSqlRunner';
import type { Doc } from './useDocs';

// useDocClose ends the transaction of a closed tab, asking first when it
// has uncommitted changes.
export function useDocClose(connId: string, docs: Doc[], close: (id: string) => void) {
  const [tx, setTx] = useState<Record<string, TxView>>({});
  const [asking, setAsking] = useState<string>();
  const [error, setError] = useState('');

  const onTx = useCallback((id: string, t: TxView) => {
    setTx((m) => ({ ...m, [id]: t }));
  }, []);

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

  const request = useCallback(
    (id: string) => {
      const doc = docs.find((d) => d.id === id);
      if (doc?.type !== 'sql') {
        close(id);
        return;
      }
      if (tx[id]?.dirty) {
        setAsking(id);
        return;
      }
      finish(id, false);
    },
    [docs, tx, close, finish],
  );

  const dirty = useCallback((id: string) => tx[id]?.dirty ?? false, [tx]);

  return {
    onTx,
    request,
    dirty,
    asking,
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
