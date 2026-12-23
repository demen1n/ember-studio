import { useCallback, useEffect, useRef, useState } from 'react';

import { Cancel, CloseDoc, CountOrphans } from '../../wailsjs/go/api/App';
import { errorText } from '../../shared/errors';

export interface OrphansQuery {
  table: string;
  columns: string[]; // as the server has them
  refTable: string;
  refColumns: string[];
}

interface State {
  id: number; // of the count; 0 when there is none
  key: string; // of the query it is about
  busy: boolean;
  count?: number;
  error: string;
}

const none: State = { id: 0, key: '', busy: false, error: '' };

const keyOf = (q: OrphansQuery | undefined) => JSON.stringify(q ?? null);

// useOrphans counts on demand the rows that keep a foreign key from being
// created. Another query stops the count and hides its result.
export function useOrphans(connId: string, docId: string, query: OrphansQuery | undefined) {
  const key = keyOf(query);
  const [state, setState] = useState<State>(none);
  const last = useRef(0);
  const stopped = useRef(0); // the last count that was given up

  const run = () => {
    if (!query) return;
    const id = ++last.current;
    const done = (r: { count?: number; error: string }) => {
      const now = id <= stopped.current ? none : { id, key, busy: false, ...r };
      setState((s) => (s.id === id ? now : s));
    };
    setState({ id, key, busy: true, error: '' });
    const { table, columns, refTable, refColumns } = query;
    CountOrphans(connId, docId, table, columns, refTable, refColumns).then(
      (r) => {
        done(r.error ? { error: r.error.message } : { count: r.count, error: '' });
      },
      (e: unknown) => {
        done({ error: errorText(e) });
      },
    );
  };

  const stop = useCallback(() => {
    if (last.current === stopped.current) return;
    stopped.current = last.current;
    void Cancel(connId, docId);
  }, [connId, docId]);

  useEffect(() => stop, [key, stop]);
  useEffect(
    () => () => {
      void CloseDoc(connId, docId, false);
    },
    [connId, docId],
  );

  return { ...(state.key === key ? state : none), run, stop };
}
