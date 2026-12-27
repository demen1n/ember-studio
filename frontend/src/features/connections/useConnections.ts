import { useCallback, useEffect, useState } from 'react';

import { Connect, Disconnect, Reconnect } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';
import { EventsOn } from '../../wailsjs/runtime/runtime';

export function useConnections() {
  const [connections, setConnections] = useState<api.Connection[]>([]);
  const [activeId, setActiveId] = useState<string>();
  // gens counts reconnects: the workspace starts its views afresh on a new one.
  const [gens, setGens] = useState<Record<string, number>>({});

  // offline has the connections that the server does not answer now.
  const [offline, setOffline] = useState<Record<string, boolean>>({});
  useEffect(
    () =>
      EventsOn('conn:state', (s: { connId: string; online: boolean }) => {
        setOffline((m) => ({ ...m, [s.connId]: !s.online }));
      }),
    [],
  );

  const connect = useCallback(async (profileId: string, password: string) => {
    const conn = await Connect(profileId, password);
    setConnections((list) => [...list, conn]);
    setActiveId(conn.id);
  }, []);

  const disconnect = useCallback(async (connId: string) => {
    try {
      await Disconnect(connId);
    } finally {
      // The core has forgotten it even when the closing failed.
      setConnections((list) => list.filter((c) => c.id !== connId));
    }
  }, []);

  const reconnect = useCallback(async (connId: string, password: string) => {
    const conn = await Reconnect(connId, password);
    setConnections((list) => list.map((c) => (c.id === connId ? conn : c)));
    setOffline((m) => ({ ...m, [connId]: false })); // the new one has just answered
    setGens((g) => ({ ...g, [connId]: (g[connId] ?? 0) + 1 }));
  }, []);

  // Closing the active tab falls back to the newest connection.
  const active = connections.find((c) => c.id === activeId) ?? connections.at(-1);

  return { connections, active, setActiveId, connect, disconnect, reconnect, gens, offline };
}
