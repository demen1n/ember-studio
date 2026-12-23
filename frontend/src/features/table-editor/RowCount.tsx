import { useEffect, useState } from 'react';

import { errorText } from '../../shared/errors';
import { Cancel, CloseDoc, CountRows } from '../../wailsjs/go/api/App';
import { rowsText } from '../results/numbers';
import type { Counted } from './useTableTotals';

interface RowCountProps {
  connId: string;
  docId: string; // of the count: it has a transaction of its own
  table: string;
  of: Counted | undefined; // the rows shown; the count of others is dropped
}

interface State {
  of: Counted;
  text?: string; // undefined while counting
  error?: string;
}

// RowCount counts the rows of a table with the conditions of the data tab.
// On a big table that takes long, so only when asked, and it can be stopped.
export function RowCount({ connId, docId, table, of }: RowCountProps) {
  const [state, setState] = useState<State>();
  const now = state?.of === of ? state : undefined;
  const busy = now !== undefined && now.text === undefined && now.error === undefined;

  // Leaving the tab or reading other rows ends the count.
  useEffect(() => {
    if (!busy) return;
    return () => {
      void Cancel(connId, docId);
    };
  }, [busy, connId, docId]);
  useEffect(
    () => () => {
      void CloseDoc(connId, docId, false);
    },
    [connId, docId],
  );

  if (!of) return null;
  const count = () => {
    // The answer to a count that was given up must not replace a later one.
    const mine: State = { of };
    const done = (s: Partial<State>) => {
      setState((cur) => (cur === mine ? { of, ...s } : cur));
    };
    setState(mine);
    CountRows(connId, docId, table, of.where, of.conds).then(
      (r) => {
        done(r.error ? { error: r.error.message } : { text: rowsText(Number(r.rows)) });
      },
      (e: unknown) => {
        done({ error: errorText(e) });
      },
    );
  };
  if (busy) {
    return (
      <>
        <span>COUNT…</span>
        <button
          type="button"
          onClick={() => {
            setState(undefined);
          }}
        >
          Прервать
        </button>
      </>
    );
  }
  return (
    <>
      <button type="button" title="Сосчитать все строки с этим отбором на сервере" onClick={count}>
        COUNT
      </button>
      {now?.text !== undefined && <span role="status">всего: {now.text}</span>}
      {now?.error !== undefined && <span className="status-error">{now.error}</span>}
    </>
  );
}
