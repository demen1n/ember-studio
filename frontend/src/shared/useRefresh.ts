import { useCallback, useEffect, useState } from 'react';

import { EventsOn } from '../wailsjs/runtime/runtime';

// useRefresh tells when to read from a connection again: the round it
// returns grows on retry and, after a failure, when the server answers again
// or the metadata are reloaded. With follow every metadata reload counts.
export function useRefresh(connId: string, failed: boolean, follow = false) {
  const [round, setRound] = useState(0);
  const retry = useCallback(() => {
    setRound((n) => n + 1);
  }, []);

  useEffect(() => {
    if (!failed && !follow) return undefined;
    return EventsOn('meta:changed', (id: string) => {
      if (id === connId) retry();
    });
  }, [connId, failed, follow, retry]);
  useEffect(() => {
    if (!failed) return undefined;
    return EventsOn('conn:state', (s: { connId: string; online: boolean }) => {
      if (s.connId === connId && s.online) retry();
    });
  }, [connId, failed, retry]);

  return { round, retry };
}
