import { useCallback, useState } from 'react';

import { Connect, Disconnect, Reconnect } from '../../wailsjs/go/api/App';
import type { api } from '../../wailsjs/go/models';

export function useConnections() {
  const [connections, setConnections] = useState<api.Connection[]>([]);
  const [activeId, setActiveId] = useState<string>();
  // gens counts reconnects: the workspace starts its views afresh on a new one.
  const [gens, setGens] = useState<Record<string, number>>({});

  const connect = useCallback(async (profileId: string, password: string) => {
    const conn = await Connect(profileId, password);
    setConnections((list) => [...list, conn]);
    setActiveId(conn.id);
  }, []);

  const disconnect = useCallback(async (connId: string) => {
    await Disconnect(connId);
    setConnections((list) => list.filter((c) => c.id !== connId));
  }, []);

  const reconnect = useCallback(async (connId: string, password: string) => {
    const conn = await Reconnect(connId, password);
    setConnections((list) => list.map((c) => (c.id === connId ? conn : c)));
    setGens((g) => ({ ...g, [connId]: (g[connId] ?? 0) + 1 }));
  }, []);

  // Closing the active tab falls back to the newest connection.
  const active = connections.find((c) => c.id === activeId) ?? connections.at(-1);

  return { connections, active, setActiveId, connect, disconnect, reconnect, gens };
}
