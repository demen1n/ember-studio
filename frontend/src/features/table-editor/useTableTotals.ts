import { useEffect, useState } from 'react';

import { Cancel, CloseDoc, TableTotals } from '../../wailsjs/go/api/App';
import type { api, query } from '../../wailsjs/go/models';
import { errorText } from '../../shared/errors';
import { type ColumnTotal, serverTotal } from '../results/totals';

// Counted is a page of data whose totals are wanted: a new one is counted
// again.
export interface Counted {
  columns: query.Column[];
  where: string;
  conds: api.FilterCond[];
}

interface State {
  of?: Counted;
  columns?: ColumnTotal[];
  error: string;
}

// useTableTotals counts the totals of the rows read last, on the server
// and in a transaction of their own. Without of, as when the tab is left,
// the count in progress stops.
export function useTableTotals(connId: string, docId: string, table: string, of?: Counted) {
  const [state, setState] = useState<State>({ error: '' });

  useEffect(() => {
    if (!of) return;
    let stale = false;
    TableTotals(connId, docId, table, of.where, of.conds).then(
      (r) => {
        if (stale) return;
        if (r.error) setState({ of, error: r.error.message });
        else {
          const columns = of.columns.map((c, i) => {
            const t = r.columns[i];
            return t ? serverTotal(c.type, t) : {};
          });
          setState({ of, columns, error: '' });
        }
      },
      (e: unknown) => {
        if (!stale) setState({ of, error: errorText(e) });
      },
    );
    return () => {
      stale = true;
      void Cancel(connId, docId);
    };
  }, [connId, docId, of, table]);

  useEffect(
    () => () => {
      void CloseDoc(connId, docId, false);
    },
    [connId, docId],
  );

  const ready = of !== undefined && state.of === of;
  return {
    busy: of !== undefined && !ready,
    columns: ready ? state.columns : undefined,
    error: ready ? state.error : '',
  };
}
