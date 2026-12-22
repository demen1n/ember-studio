import { useEffect, useRef } from 'react';

import { EventsOn } from '../wailsjs/runtime/runtime';

interface TxLost {
  connId: string;
  docId: string;
  dirty: boolean;
}

// useTxLost calls onLost when the transaction of an editor ended because its
// connection was lost; dirty tells that it had changes.
export function useTxLost(connId: string, docId: string, onLost: (dirty: boolean) => void) {
  const handler = useRef(onLost);
  useEffect(() => {
    handler.current = onLost;
  });
  useEffect(
    () =>
      EventsOn('tx:lost', (l: TxLost) => {
        if (l.connId === connId && l.docId === docId) handler.current(l.dirty);
      }),
    [connId, docId],
  );
}
