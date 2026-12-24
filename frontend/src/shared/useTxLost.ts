import { useEffect, useRef } from 'react';

import { EventsOn } from '../wailsjs/runtime/runtime';

// TxEnd is why a transaction ended by itself: the connection was lost, with
// changes or without, or during its COMMIT (the changes may be saved), or
// nobody used it (a setting).
export type TxEnd = 'changes' | 'clean' | 'unknown' | 'idle';

interface TxEvent {
  connId: string;
  docId: string;
  dirty?: boolean; // of tx:lost
  unknown?: boolean; // of tx:lost
}

// useTxLost calls onEnd when the transaction of an editor ended without a
// call of the user.
export function useTxLost(connId: string, docId: string, onEnd: (why: TxEnd) => void) {
  const handler = useRef(onEnd);
  useEffect(() => {
    handler.current = onEnd;
  });
  useEffect(() => {
    const own = (e: TxEvent) => e.connId === connId && e.docId === docId;
    const offLost = EventsOn('tx:lost', (e: TxEvent) => {
      if (own(e)) handler.current(e.unknown ? 'unknown' : e.dirty ? 'changes' : 'clean');
    });
    const offIdle = EventsOn('tx:idle', (e: TxEvent) => {
      if (own(e)) handler.current('idle');
    });
    return () => {
      offLost();
      offIdle();
    };
  }, [connId, docId]);
}

// useTxChanged calls onChanged when a query of an editor changed data, as a
// procedure can while its rows are read or exported.
export function useTxChanged(connId: string, docId: string, onChanged: () => void) {
  const handler = useRef(onChanged);
  useEffect(() => {
    handler.current = onChanged;
  });
  useEffect(
    () =>
      EventsOn('tx:changed', (e: TxEvent) => {
        if (e.connId === connId && e.docId === docId) handler.current();
      }),
    [connId, docId],
  );
}
